package endpoint_test

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"go.yaml.in/yaml/v3"

	"github.com/spiderb59/ringi/api"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
)

var (
	baseAdminConnStr string
	adminPool        *pgxpool.Pool
	dbSeq            atomic.Int64
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() || os.Getenv("TESTCONTAINERS_SKIP") != "" {
		os.Exit(m.Run())
	}

	ctx := context.Background()
	pgCtr, err := postgres.Run(
		ctx,
		"postgres:17-alpine",
		postgres.WithDatabase("postgres"),
		postgres.WithUsername("ringi"),
		postgres.WithPassword("ringi"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "start postgres testcontainer: %v\n", err)
		os.Exit(1)
	}

	connStr, err := pgCtr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = pgCtr.Terminate(ctx)
		_, _ = fmt.Fprintf(os.Stderr, "postgres connection string: %v\n", err)
		os.Exit(1)
	}
	baseAdminConnStr = connStr

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		_ = pgCtr.Terminate(ctx)
		_, _ = fmt.Fprintf(os.Stderr, "connect admin pool: %v\n", err)
		os.Exit(1)
	}
	adminPool = pool

	code := m.Run()
	adminPool.Close()
	_ = pgCtr.Terminate(ctx)
	os.Exit(code)
}

func openIsolatedTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() || adminPool == nil {
		t.Skip("skipping postgres integration test in -short mode")
	}

	ctx := t.Context()
	dbName := fmt.Sprintf("ringi_test_%d_%d", time.Now().UnixNano(), dbSeq.Add(1))
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize()); err != nil {
		t.Fatalf("create isolated db %s: %v", dbName, err)
	}

	u, err := url.Parse(baseAdminConnStr)
	if err != nil {
		t.Fatalf("parse base dsn: %v", err)
	}
	u.Path = "/" + dbName

	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatalf("connect isolated db %s: %v", dbName, err)
	}
	t.Cleanup(func() {
		pool.Close()
		cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = adminPool.Exec(cctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{dbName}.Sanitize()+" WITH (FORCE)")
	})

	if err := store.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("migrate up isolated db %s: %v", dbName, err)
	}
	return pool
}

func countOpenAPIOperations(doc openAPIDoc) int {
	total := 0
	for _, verbs := range doc.Paths {
		total += len(verbs)
	}
	return total
}

type openAPIDoc struct {
	Paths      map[string]map[string]any `yaml:"paths"`
	Components struct {
		Schemas map[string]struct {
			Required   []string `yaml:"required"`
			Properties map[string]struct {
				Type any      `yaml:"type"`
				Enum []string `yaml:"enum"`
			} `yaml:"properties"`
		} `yaml:"schemas"`
	} `yaml:"components"`
}

func loadOpenAPIDoc(t *testing.T) openAPIDoc {
	t.Helper()
	var doc openAPIDoc
	if err := yaml.Unmarshal(api.OpenAPIYAML, &doc); err != nil {
		t.Fatalf("parse embedded openapi.yaml: %v", err)
	}
	return doc
}

func assertMatchesOpenAPISchema(t *testing.T, doc openAPIDoc, schemaName string, rawBody []byte) map[string]any {
	t.Helper()
	schema, ok := doc.Components.Schemas[schemaName]
	if !ok {
		t.Fatalf("schema %q missing from openapi.yaml", schemaName)
	}
	var payload map[string]any
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		t.Fatalf("unmarshal response for schema %s: %v (body=%s)", schemaName, err, string(rawBody))
	}
	for _, reqField := range schema.Required {
		if _, exists := payload[reqField]; !exists {
			t.Fatalf("schema %s required field %q missing in payload %s", schemaName, reqField, string(rawBody))
		}
	}
	for fieldName, prop := range schema.Properties {
		val, exists := payload[fieldName]
		if !exists || val == nil {
			continue
		}
		if len(prop.Enum) > 0 {
			strVal, ok := val.(string)
			if !ok {
				t.Fatalf("schema %s.%s expected string enum, got %T", schemaName, fieldName, val)
			}
			matched := false
			for _, allowed := range prop.Enum {
				if strVal == allowed {
					matched = true
					break
				}
			}
			if !matched {
				t.Fatalf("schema %s.%s value %q not in enum %v", schemaName, fieldName, strVal, prop.Enum)
			}
		}
	}
	return payload
}

func TestOpenAPIEndpointChecklistAndQAWorkflow(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	spaFS := fstest.MapFS{"index.html": {Data: []byte("<html>Ringi</html>")}}

	// 1. Verify TESTDATA_ENABLED=off answers 404 on every dev-tools route against real Postgres.
	offSrv := httpapi.NewServer(stack.store, spaFS, httpapi.Config{
		Environment:     "development",
		Version:         "0.2.0-dev",
		TestdataEnabled: false,
		DevTools:        stack.coord,
		SessionVerifier: stack.authSvc,
	})
	for _, probe := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate"},
		{http.MethodGet, "/api/v1/admin/dev-tools/testdata/jobs/00000000-0000-4000-8000-000000000001"},
		{http.MethodGet, "/api/v1/admin/dev-tools/testdata/batches"},
		{http.MethodDelete, "/api/v1/admin/dev-tools/testdata/batches/00000000-0000-4000-8000-000000000001"},
	} {
		req := httptest.NewRequest(probe.method, probe.path, strings.NewReader(`{"pattern":"all"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		offSrv.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("TESTDATA_ENABLED=off %s %s status = %d, want 404", probe.method, probe.path, rec.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
	}

	// 2. Seed an admin account and sign in through the real two-stage 2FA HTTP flow for admin dev-tools routes.
	adminDept := stack.seedDepartment(t, "HQ-OPS", "システム管理部", "System Operations")
	adminUser := stack.seedUser(t, "admin.qa@example.com", "admin-qa-password-2026", "管理 太郎", "Taro Admin", adminDept.ID, org.TierDepartmentHead, "admin")
	adminCookies := []*http.Cookie{nil}
	var adminCSRF map[string]string
	{
		sessCk, csrf := stack.loginWithEmailOTP(t, doc, adminUser.Email, "admin-qa-password-2026")
		adminCookies[0] = sessCk
		adminCSRF = map[string]string{httpapi.CSRFHeaderName: csrf}
	}

	coveredOps := make(map[string]bool)
	markCovered := func(method, specPath string) {
		coveredOps[strings.ToLower(method)+" "+specPath] = true
	}

	// GET /healthz
	{
		rec := stack.doJSON(t, http.MethodGet, "/healthz", nil, nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /healthz = %d", rec.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "HealthResponse", rec.Body.Bytes())
		markCovered(http.MethodGet, "/healthz")
	}

	// GET /readyz
	{
		rec := stack.doJSON(t, http.MethodGet, "/readyz", nil, nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /readyz = %d, body=%s", rec.Code, rec.Body.String())
		}
		assertMatchesOpenAPISchema(t, doc, "HealthResponse", rec.Body.Bytes())
		markCovered(http.MethodGet, "/readyz")
	}

	// GET /api/openapi.yaml
	{
		rec := stack.doJSON(t, http.MethodGet, "/api/openapi.yaml", nil, nil, nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "openapi: 3.1.0") {
			t.Fatalf("GET /api/openapi.yaml = %d", rec.Code)
		}
		markCovered(http.MethodGet, "/api/openapi.yaml")
	}

	// GET /api/v1/meta (verifies PostgreSQL system_meta + environment="qa")
	{
		rec := stack.doJSON(t, http.MethodGet, "/api/v1/meta", nil, nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/v1/meta = %d", rec.Code)
		}
		metaMap := assertMatchesOpenAPISchema(t, doc, "MetaResponse", rec.Body.Bytes())
		if metaMap["product_name"] != "Ringi" || metaMap["environment"] != "qa" {
			t.Fatalf("unexpected meta payload: %+v", metaMap)
		}
		markCovered(http.MethodGet, "/api/v1/meta")
	}

	// POST /api/v1/admin/dev-tools/testdata/generate (0 registered patterns -> completes truthfully)
	var jobID, batchID string
	{
		rec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", map[string]any{
			"pattern": "all",
			"count":   1,
			"seed":    77,
		}, adminCookies, adminCSRF)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("POST generate = %d, body=%s", rec.Code, rec.Body.String())
		}
		genMap := assertMatchesOpenAPISchema(t, doc, "GenerateTestdataResponse", rec.Body.Bytes())
		jobID = genMap["job_id"].(string)
		batchID = genMap["batch_id"].(string)
		markCovered(http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate")
	}

	// GET /api/v1/admin/dev-tools/testdata/jobs/{jobId} (wait on condition for worker completion)
	{
		deadline := time.Now().Add(5 * time.Second)
		for {
			rec := stack.doJSON(t, http.MethodGet, "/api/v1/admin/dev-tools/testdata/jobs/"+jobID, nil, adminCookies, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET job = %d, body=%s", rec.Code, rec.Body.String())
			}
			jobMap := assertMatchesOpenAPISchema(t, doc, "TestdataJobResponse", rec.Body.Bytes())
			if jobMap["status"] == "completed" {
				prog, _ := jobMap["progress"].(map[string]any)
				if prog["registered_patterns"] != float64(0) || prog["generated_records"] != float64(0) {
					t.Fatalf("expected truthful 0-pattern completion, got progress=%+v", prog)
				}
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("job %s did not complete within deadline (last=%v)", jobID, jobMap["status"])
			}
			time.Sleep(15 * time.Millisecond)
		}
		markCovered(http.MethodGet, "/api/v1/admin/dev-tools/testdata/jobs/{jobId}")
	}

	// GET /api/v1/admin/dev-tools/testdata/batches
	{
		rec := stack.doJSON(t, http.MethodGet, "/api/v1/admin/dev-tools/testdata/batches", nil, adminCookies, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET batches = %d", rec.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "TestdataBatchListResponse", rec.Body.Bytes())
		markCovered(http.MethodGet, "/api/v1/admin/dev-tools/testdata/batches")
	}

	// DELETE /api/v1/admin/dev-tools/testdata/batches/{batchId}
	{
		rec := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/dev-tools/testdata/batches/"+batchID, nil, adminCookies, adminCSRF)
		if rec.Code != http.StatusOK {
			t.Fatalf("DELETE batch = %d, body=%s", rec.Code, rec.Body.String())
		}
		assertMatchesOpenAPISchema(t, doc, "DeleteTestdataBatchResponse", rec.Body.Bytes())
		markCovered(http.MethodDelete, "/api/v1/admin/dev-tools/testdata/batches/{batchId}")
	}

	// 3. Exercise all 14 auth, session, Email OTP, and self-service Passkey operations against real Postgres.
	exerciseAuthAndPasskeyChecklist(t, stack, doc, markCovered)

	// 4. Exercise all 21 department, user, and RBAC operations against real Postgres as the signed-in admin.
	exerciseOrgAdminChecklist(t, stack, doc, markCovered, adminCookies[0], adminCSRF)

	// 5. Exercise all 10 request-type catalog and chain-preview operations against real Postgres.
	exerciseCatalogChecklist(t, stack, doc, markCovered, adminCookies[0], adminCSRF)

	// 6. Exercise all 19 workflow lifecycle, queue, watcher, comment, print, race & IDOR operations.
	exerciseWorkflowChecklist(t, stack, doc, markCovered, adminCookies[0], adminCSRF)

	// 7. Exercise all 8 delegation and notification operations against real Postgres.
	exerciseNotifyChecklist(t, stack, doc, markCovered)

	// 8. Exercise all 6 audit explorer, CSV export, ops summary, reminder sweep, and embedded docs operations.
	exerciseOpsAuditChecklist(t, stack, doc, markCovered, adminCookies[0], adminCSRF)

	totalOps := countOpenAPIOperations(doc)
	t.Logf("OpenAPI checklist coverage: %d/%d operations covered", len(coveredOps), totalOps)

	// Assert OpenAPI spec completeness: every path + verb in api/openapi.yaml was tested.
	var uncovered []string
	for specPath, verbs := range doc.Paths {
		for verb := range verbs {
			key := strings.ToLower(verb) + " " + specPath
			if !coveredOps[key] {
				uncovered = append(uncovered, key)
			}
		}
	}
	if len(uncovered) > 0 {
		sort.Strings(uncovered)
		t.Fatalf("OpenAPI operations in api/openapi.yaml with no endpoint test coverage (%d): %s",
			len(uncovered), strings.Join(uncovered, ", "))
	}
}

func TestBatchCleanupDeletesExactLedgerRowsAndPreservesAppendOnlyAudit(t *testing.T) {
	t.Parallel()
	pool := openIsolatedTestDB(t)
	ctx := t.Context()

	// Create a real UUID-keyed probe table simulating a domain table with zero test columns (Q1).
	if _, err := pool.Exec(ctx, `CREATE TABLE sample_domain_items (id UUID PRIMARY KEY, title TEXT NOT NULL)`); err != nil {
		t.Fatalf("create sample_domain_items: %v", err)
	}

	st := store.New(pool, "0.1.0-qa")
	reg := testgen.NewRegistry()
	reg.Register(testgen.Journey{
		Code: "P1",
		Name: "Submitted sample",
		Run: func(rctx context.Context, jctx testgen.JourneyContext) error {
			id, err := store.NewUUID()
			if err != nil {
				return err
			}
			if _, err := pool.Exec(rctx, `INSERT INTO sample_domain_items (id, title) VALUES ($1, $2)`, id, "generated-"+jctx.BatchID); err != nil {
				return err
			}
			return jctx.Record(rctx, "sample_domain_item", id.String())
		},
	})

	eng := testgen.NewEngine(reg, time.Now)
	coord := store.NewTestdataCoordinator(st, eng)
	coord.RegisterCleaner("sample_domain_item", 10, func(cctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		tag, err := tx.Exec(cctx, `DELETE FROM sample_domain_items WHERE id = ANY($1)`, ids)
		if err != nil {
			return 0, err
		}
		return int(tag.RowsAffected()), nil
	})

	// Insert one non-generated baseline row that must NEVER be touched by batch cleanup.
	baselineID, _ := store.NewUUID()
	if _, err := pool.Exec(ctx, `INSERT INTO sample_domain_items (id, title) VALUES ($1, 'baseline')`, baselineID); err != nil {
		t.Fatalf("insert baseline row: %v", err)
	}

	adminActor := "00000000-0000-4000-8000-000000000001"
	batchA, err := coord.EnqueueGenerate(ctx, testgen.GenerateTestdataInput{Pattern: "P1", Count: 2, Seed: 10, ActorID: adminActor})
	if err != nil {
		t.Fatalf("enqueue batch A: %v", err)
	}
	batchB, err := coord.EnqueueGenerate(ctx, testgen.GenerateTestdataInput{Pattern: "P1", Count: 3, Seed: 20, ActorID: adminActor})
	if err != nil {
		t.Fatalf("enqueue batch B: %v", err)
	}

	// Process both jobs synchronously via ProcessNext.
	for i := 0; i < 2; i++ {
		processed, pErr := coord.ProcessNext(ctx)
		if pErr != nil || !processed {
			t.Fatalf("ProcessNext[%d] processed=%v err=%v", i, processed, pErr)
		}
	}

	var totalBefore int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM sample_domain_items`).Scan(&totalBefore)
	if totalBefore != 6 { // 1 baseline + 2 Batch A + 3 Batch B
		t.Fatalf("totalBefore = %d, want 6", totalBefore)
	}

	// Delete ONLY Batch A.
	deletedCount, err := coord.DeleteBatch(ctx, batchA.BatchID, adminActor)
	if err != nil {
		t.Fatalf("DeleteBatch(A) error = %v", err)
	}
	if deletedCount != 2 {
		t.Fatalf("deletedCount = %d, want 2", deletedCount)
	}

	var totalAfter int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM sample_domain_items`).Scan(&totalAfter)
	if totalAfter != 4 { // 1 baseline + 3 Batch B remain untouched
		t.Fatalf("totalAfter = %d, want 4", totalAfter)
	}

	remainingBatches, err := coord.ListBatches(ctx)
	if err != nil {
		t.Fatalf("ListBatches() error = %v", err)
	}
	if len(remainingBatches) != 1 || remainingBatches[0].ID != batchB.BatchID {
		t.Fatalf("remainingBatches = %+v, want only batchB (%s)", remainingBatches, batchB.BatchID)
	}

	// Verify audit_events preserved triggered, completed, and batch_cleaned events.
	cleanedEvents, err := st.CountAuditEventsByType(ctx, "testdata.batch_cleaned")
	if err != nil || cleanedEvents != 1 {
		t.Fatalf("testdata.batch_cleaned count = %d (err=%v), want 1", cleanedEvents, err)
	}

	// Verify PostgreSQL append-only trigger unconditionally blocks UPDATE and DELETE on audit_events.
	for _, stmt := range []string{
		`UPDATE audit_events SET event_type = 'tampered'`,
		`DELETE FROM audit_events`,
	} {
		_, mutErr := pool.Exec(ctx, stmt)
		var pgErr *pgconn.PgError
		if !errors.As(mutErr, &pgErr) || pgErr.Code != "55000" {
			t.Fatalf("statement %q error = %v, want PgError SQLSTATE 55000 from append-only trigger", stmt, mutErr)
		}
	}
}
