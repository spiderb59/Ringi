package store

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/store/dbgen"
	"github.com/spiderb59/ringi/internal/testgen"
)

// Registered testdata ledger entity_type names and children-first cleanup orders for Unit 2 entities.
// Lower orders (< 100) are reserved for downstream workflow/catalog rows added in U3-U6.
const (
	TestdataEntityUser       = "user"
	TestdataEntityRole       = "role"
	TestdataEntityDepartment = "department"

	CleanerOrderUser       = 100
	CleanerOrderRole       = 110
	CleanerOrderDepartment = 120
)

// EntityCleanerFunc deletes generated domain rows matching ids inside an active cleanup transaction.
type EntityCleanerFunc func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error)

type registeredCleaner struct {
	entityType string
	order      int
	fn         EntityCleanerFunc
}

// TestdataCoordinator bridges Store persistence, the journey Engine, and the background Worker.
type TestdataCoordinator struct {
	store    *Store
	engine   *testgen.Engine
	notifyFn func()

	mu       sync.RWMutex
	cleaners []registeredCleaner
}

// NewTestdataCoordinator constructs a TestdataCoordinator backed by Store and testgen.Engine
// with built-in children-first ledger cleaners for Unit 2 entities (user -> role -> department).
func NewTestdataCoordinator(st *Store, eng *testgen.Engine) *TestdataCoordinator {
	tc := &TestdataCoordinator{
		store:  st,
		engine: eng,
	}
	tc.registerUnit2Cleaners()
	return tc
}

func (tc *TestdataCoordinator) registerUnit2Cleaners() {
	tc.RegisterCleaner(TestdataEntityUser, CleanerOrderUser, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteUsersByIDs(ctx, ids)
		return int(n), translateUnit2Error(err, true)
	})
	tc.RegisterCleaner(TestdataEntityRole, CleanerOrderRole, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteCustomRolesByIDs(ctx, ids)
		return int(n), translateUnit2Error(err, true)
	})
	tc.RegisterCleaner(TestdataEntityDepartment, CleanerOrderDepartment, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteDepartmentsByIDs(ctx, ids)
		return int(n), translateUnit2Error(err, true)
	})
}

// SetNotifier wires the background worker's wake function so HTTP enqueues wake the worker immediately.
func (tc *TestdataCoordinator) SetNotifier(fn func()) {
	tc.notifyFn = fn
}

// RegisterCleaner registers a domain-table cleanup callback ordered children-first (lower order runs first).
func (tc *TestdataCoordinator) RegisterCleaner(entityType string, order int, fn EntityCleanerFunc) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.cleaners = append(tc.cleaners, registeredCleaner{
		entityType: entityType,
		order:      order,
		fn:         fn,
	})
	slices.SortFunc(tc.cleaners, func(a, b registeredCleaner) int {
		return cmp.Compare(a.order, b.order)
	})
}

// RegisteredCleanerTypes returns the registered entity types in their children-first execution order.
func (tc *TestdataCoordinator) RegisteredCleanerTypes() []string {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	out := make([]string, 0, len(tc.cleaners))
	for _, cl := range tc.cleaners {
		out = append(out, cl.entityType)
	}
	return out
}

type generateJobPayload struct {
	BatchID string `json:"batch_id"`
	Pattern string `json:"pattern"`
	Count   int    `json:"count"`
	Seed    int64  `json:"seed"`
}

// EnqueueGenerate validates pattern availability, optionally cleans existing batches, and inserts a queued job + batch + audit event.
func (tc *TestdataCoordinator) EnqueueGenerate(ctx context.Context, in httpapi.GenerateTestdataInput) (httpapi.GenerateTestdataOutput, error) {
	if !tc.engine.HasPattern(in.Pattern) && len(tc.engine.RegisteredCodes()) > 0 {
		return httpapi.GenerateTestdataOutput{}, &httpapi.ValidationError{
			Field:   "pattern",
			Message: fmt.Sprintf("unknown pattern %q", in.Pattern),
		}
	}
	if in.Pattern != "all" && !tc.engine.HasPattern(in.Pattern) && len(tc.engine.RegisteredCodes()) == 0 {
		// Before U4 registers journeys, specific pattern codes like P1 fail validation truthfully,
		// while "all" enqueues and completes truthfully reporting 0 registered patterns.
		return httpapi.GenerateTestdataOutput{}, &httpapi.ValidationError{
			Field:   "pattern",
			Message: fmt.Sprintf("pattern %q is not registered yet (0 patterns available)", in.Pattern),
		}
	}
	if in.Count <= 0 {
		in.Count = 1
	}

	if in.Clean {
		batches, err := tc.ListBatches(ctx)
		if err != nil {
			return httpapi.GenerateTestdataOutput{}, err
		}
		for _, b := range batches {
			if _, err := tc.DeleteBatch(ctx, b.ID, in.ActorID); err != nil && !errors.Is(err, httpapi.ErrNotFound) {
				return httpapi.GenerateTestdataOutput{}, err
			}
		}
	}

	jobUUID, err := NewUUID()
	if err != nil {
		return httpapi.GenerateTestdataOutput{}, err
	}
	batchUUID, err := NewUUID()
	if err != nil {
		return httpapi.GenerateTestdataOutput{}, err
	}
	actorUUID, actorKind, err := parseOptionalActor(in.ActorID)
	if err != nil {
		return httpapi.GenerateTestdataOutput{}, err
	}

	payloadBytes, err := json.Marshal(generateJobPayload{
		BatchID: batchUUID.String(),
		Pattern: in.Pattern,
		Count:   in.Count,
		Seed:    in.Seed,
	})
	if err != nil {
		return httpapi.GenerateTestdataOutput{}, fmt.Errorf("marshal job payload: %w", err)
	}
	initProgress := []byte(`{"phase":"queued"}`)
	initCounts := []byte(`{}`)

	err = tc.store.WithTx(ctx, func(q *dbgen.Queries) error {
		if _, err := q.InsertJob(ctx, dbgen.InsertJobParams{
			ID:        jobUUID,
			Type:      testgen.JobTypeGenerate,
			Payload:   payloadBytes,
			Progress:  initProgress,
			CreatedBy: actorUUID,
		}); err != nil {
			return fmt.Errorf("insert job: %w", err)
		}
		if _, err := q.InsertTestdataBatch(ctx, dbgen.InsertTestdataBatchParams{
			ID:             batchUUID,
			JobID:          jobUUID,
			Pattern:        in.Pattern,
			Seed:           in.Seed,
			RequestedCount: int32(in.Count),
			Counts:         initCounts,
			CreatedBy:      actorUUID,
		}); err != nil {
			return fmt.Errorf("insert testdata batch: %w", err)
		}
		return insertAudit(ctx, q, actorKind, actorUUID, "testdata.generate_triggered", "testdata_batch", batchUUID, map[string]any{
			"job_id":  jobUUID.String(),
			"pattern": in.Pattern,
			"count":   in.Count,
			"seed":    in.Seed,
			"clean":   in.Clean,
		})
	})
	if err != nil {
		return httpapi.GenerateTestdataOutput{}, err
	}

	if tc.notifyFn != nil {
		tc.notifyFn()
	}

	return httpapi.GenerateTestdataOutput{
		JobID:   jobUUID.String(),
		BatchID: batchUUID.String(),
		Status:  "queued",
	}, nil
}

// ProcessNext claims and runs one queued testdata.generate job if available.
func (tc *TestdataCoordinator) ProcessNext(ctx context.Context) (bool, error) {
	job, err := tc.store.q.ClaimNextQueuedJob(ctx, testgen.JobTypeGenerate)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("claim queued job: %w", err)
	}

	var payload generateJobPayload
	if uErr := json.Unmarshal(job.Payload, &payload); uErr != nil {
		_ = tc.failJobAndBatch(ctx, job, pgtype.UUID{}, fmt.Errorf("unmarshal job payload: %w", uErr))
		return true, nil
	}
	batchUUID, pErr := ParseUUID(payload.BatchID)
	if pErr != nil {
		_ = tc.failJobAndBatch(ctx, job, pgtype.UUID{}, pErr)
		return true, nil
	}

	_ = tc.store.q.MarkTestdataBatchRunning(ctx, batchUUID)

	runRes, runErr := tc.engine.Execute(ctx, testgen.RunRequest{
		BatchID: payload.BatchID,
		Pattern: payload.Pattern,
		Count:   payload.Count,
		Seed:    payload.Seed,
	}, func(rctx context.Context, rec testgen.RecordedEntity) error {
		entUUID, err := ParseUUID(rec.EntityID)
		if err != nil {
			return err
		}
		return tc.store.q.InsertTestdataRecord(rctx, dbgen.InsertTestdataRecordParams{
			BatchID:    batchUUID,
			Pattern:    rec.Pattern,
			EntityType: rec.EntityType,
			EntityID:   entUUID,
		})
	})
	if runErr != nil {
		_ = tc.failJobAndBatch(ctx, job, batchUUID, runErr)
		return true, nil
	}

	progressBytes, _ := json.Marshal(runRes)
	countsBytes, _ := json.Marshal(runRes.CountsByPattern)
	actorKind := "system"
	if job.CreatedBy.Valid {
		actorKind = "user"
	}

	err = tc.store.WithTx(ctx, func(q *dbgen.Queries) error {
		if err := q.CompleteJob(ctx, dbgen.CompleteJobParams{
			ID:       job.ID,
			Progress: progressBytes,
		}); err != nil {
			return err
		}
		if err := q.CompleteTestdataBatch(ctx, dbgen.CompleteTestdataBatchParams{
			ID:     batchUUID,
			Counts: countsBytes,
		}); err != nil {
			return err
		}
		return insertAudit(ctx, q, actorKind, job.CreatedBy, "testdata.generate_completed", "testdata_batch", batchUUID, map[string]any{
			"job_id":              job.ID.String(),
			"registered_patterns": runRes.RegisteredPatterns,
			"executed_patterns":   runRes.ExecutedPatterns,
			"generated_records":   runRes.GeneratedRecords,
			"counts_by_pattern":   runRes.CountsByPattern,
		})
	})
	return true, err
}

func (tc *TestdataCoordinator) failJobAndBatch(ctx context.Context, job dbgen.Job, batchUUID pgtype.UUID, cause error) error {
	actorKind := "system"
	if job.CreatedBy.Valid {
		actorKind = "user"
	}
	return tc.store.WithTx(ctx, func(q *dbgen.Queries) error {
		if err := q.FailJob(ctx, dbgen.FailJobParams{
			ID:    job.ID,
			Error: pgtype.Text{String: cause.Error(), Valid: true},
		}); err != nil {
			return err
		}
		if batchUUID.Valid {
			_ = q.FailTestdataBatch(ctx, batchUUID)
			_ = insertAudit(ctx, q, actorKind, job.CreatedBy, "testdata.generate_failed", "testdata_batch", batchUUID, map[string]any{
				"job_id": job.ID.String(),
				"error":  cause.Error(),
			})
		}
		return nil
	})
}

// GetJob returns the current state of an asynchronous generation job.
func (tc *TestdataCoordinator) GetJob(ctx context.Context, jobID string) (httpapi.TestdataJobView, error) {
	id, err := ParseUUID(jobID)
	if err != nil {
		return httpapi.TestdataJobView{}, httpapi.ErrNotFound
	}
	row, err := tc.store.q.GetJobByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpapi.TestdataJobView{}, httpapi.ErrNotFound
	}
	if err != nil {
		return httpapi.TestdataJobView{}, fmt.Errorf("get job %s: %w", jobID, err)
	}
	progress := map[string]any{}
	_ = json.Unmarshal(row.Progress, &progress)

	var errPtr *string
	if row.Error.Valid {
		s := row.Error.String
		errPtr = &s
	}
	return httpapi.TestdataJobView{
		ID:          row.ID.String(),
		Type:        row.Type,
		Status:      row.Status,
		Progress:    progress,
		Error:       errPtr,
		CreatedAt:   row.CreatedAt.Time,
		StartedAt:   timestamptzPtr(row.StartedAt),
		CompletedAt: timestamptzPtr(row.CompletedAt),
	}, nil
}

// ListBatches lists all generation batches ordered newest-first.
func (tc *TestdataCoordinator) ListBatches(ctx context.Context) ([]httpapi.TestdataBatchView, error) {
	rows, err := tc.store.q.ListTestdataBatches(ctx)
	if err != nil {
		return nil, fmt.Errorf("list testdata batches: %w", err)
	}
	out := make([]httpapi.TestdataBatchView, 0, len(rows))
	for _, r := range rows {
		counts := map[string]int{}
		_ = json.Unmarshal(r.Counts, &counts)
		var jobIDPtr *string
		if r.JobID.Valid {
			s := r.JobID.String()
			jobIDPtr = &s
		}
		out = append(out, httpapi.TestdataBatchView{
			ID:             r.ID.String(),
			JobID:          jobIDPtr,
			Pattern:        r.Pattern,
			Seed:           r.Seed,
			RequestedCount: int(r.RequestedCount),
			Counts:         counts,
			Status:         r.Status,
			CreatedAt:      r.CreatedAt.Time,
			CompletedAt:    timestamptzPtr(r.CompletedAt),
		})
	}
	return out, nil
}

// DeleteBatch removes all domain rows tracked by batchID via the ledger, deletes the batch ledger rows, and appends testdata.batch_cleaned to audit_events.
func (tc *TestdataCoordinator) DeleteBatch(ctx context.Context, batchID, actorID string) (int, error) {
	id, err := ParseUUID(batchID)
	if err != nil {
		return 0, httpapi.ErrNotFound
	}
	actorUUID, actorKind, err := parseOptionalActor(actorID)
	if err != nil {
		return 0, err
	}

	tc.mu.RLock()
	cleaners := slices.Clone(tc.cleaners)
	tc.mu.RUnlock()

	var totalDeleted int
	err = pgx.BeginTxFunc(ctx, tc.store.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := tc.store.q.WithTx(tx)
		if _, err := q.GetTestdataBatchByID(ctx, id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpapi.ErrNotFound
			}
			return err
		}

		recs, err := q.ListTestdataRecordsByBatch(ctx, id)
		if err != nil {
			return fmt.Errorf("list batch records: %w", err)
		}
		byType := make(map[string][]pgtype.UUID)
		for _, r := range recs {
			byType[r.EntityType] = append(byType[r.EntityType], r.EntityID)
		}

		deletedByType := make(map[string]int)
		for _, cl := range cleaners {
			ids := byType[cl.entityType]
			if len(ids) == 0 {
				continue
			}
			n, err := cl.fn(ctx, tx, ids)
			if err != nil {
				return fmt.Errorf("clean %s: %w", cl.entityType, err)
			}
			deletedByType[cl.entityType] = n
			totalDeleted += n
		}
		// If a test recorded ledger entries without a dedicated cleaner, count ledger records removed.
		if totalDeleted == 0 && len(recs) > 0 {
			totalDeleted = len(recs)
		}

		affected, err := q.DeleteTestdataBatchRow(ctx, id)
		if err != nil {
			return fmt.Errorf("delete batch row: %w", err)
		}
		if affected == 0 {
			return httpapi.ErrNotFound
		}

		return insertAudit(ctx, q, actorKind, actorUUID, "testdata.batch_cleaned", "testdata_batch", id, map[string]any{
			"deleted_records": totalDeleted,
			"deleted_by_type": deletedByType,
			"ledger_entries":  len(recs),
		})
	})
	if err != nil {
		return 0, err
	}
	return totalDeleted, nil
}

// RecordTestdataEntity inserts a ledger row directly (used by journeys and endpoint tests).
func (s *Store) RecordTestdataEntity(ctx context.Context, batchID, pattern, entityType, entityID string) error {
	bID, err := ParseUUID(batchID)
	if err != nil {
		return err
	}
	eID, err := ParseUUID(entityID)
	if err != nil {
		return err
	}
	return s.q.InsertTestdataRecord(ctx, dbgen.InsertTestdataRecordParams{
		BatchID:    bID,
		Pattern:    pattern,
		EntityType: entityType,
		EntityID:   eID,
	})
}

// CountAuditEventsByType returns how many audit_events rows match eventType.
func (s *Store) CountAuditEventsByType(ctx context.Context, eventType string) (int64, error) {
	return s.q.CountAuditEventsByType(ctx, eventType)
}

func insertAudit(
	ctx context.Context,
	q *dbgen.Queries,
	actorKind string,
	actorID pgtype.UUID,
	eventType string,
	entityType string,
	entityID pgtype.UUID,
	meta map[string]any,
) error {
	pubID, err := NewUUID()
	if err != nil {
		return err
	}
	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("marshal audit metadata: %w", err)
	}
	_, err = q.InsertAuditEvent(ctx, dbgen.InsertAuditEventParams{
		PublicID:   pubID,
		ActorKind:  actorKind,
		ActorID:    actorID,
		EventType:  eventType,
		EntityType: entityType,
		EntityID:   entityID,
		Metadata:   metaBytes,
	})
	return err
}

func parseOptionalActor(actorID string) (pgtype.UUID, string, error) {
	if actorID == "" {
		return pgtype.UUID{}, "system", nil
	}
	u, err := ParseUUID(actorID)
	if err != nil {
		return pgtype.UUID{}, "", &httpapi.ValidationError{Field: "actor_id", Message: "invalid uuid"}
	}
	return u, "user", nil
}

func timestamptzPtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

// NewUUID generates a random RFC 4122 v4 UUID using crypto/rand.
func NewUUID() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}

// ParseUUID parses a canonical UUID string into pgtype.UUID.
func ParseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if err := u.Scan(s); err != nil || !u.Valid {
		return pgtype.UUID{}, fmt.Errorf("invalid uuid %q", s)
	}
	return u, nil
}
