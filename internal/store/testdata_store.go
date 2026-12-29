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

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/store/dbgen"
	"github.com/spiderb59/ringi/internal/testgen"
)

// Registered testdata ledger entity_type names and children-first cleanup orders for Unit 2 entities.
// Lower orders (< 100) are reserved for downstream workflow/catalog rows added in U3-U6.
const (
	TestdataEntityDelegation  = testgen.EntityTypeDelegation
	TestdataEntityRequest     = testgen.LifecycleEntityType
	TestdataEntityRequestType = testgen.EntityTypeRequestType
	TestdataEntityUser        = testgen.EntityTypeUser
	TestdataEntityRole        = testgen.EntityTypeRole
	TestdataEntityDepartment  = testgen.EntityTypeDepartment

	CleanerOrderDelegation  = 40
	CleanerOrderRequest     = 50
	CleanerOrderRequestType = 80
	CleanerOrderUser        = 100
	CleanerOrderRole        = 110
	CleanerOrderDepartment  = 120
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
	tc.registerOrgCleaners()
	return tc
}

func (tc *TestdataCoordinator) registerOrgCleaners() {
	tc.RegisterCleaner(TestdataEntityDelegation, CleanerOrderDelegation, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteDelegationsByIDs(ctx, ids)
		return int(n), translateConstraintError(err, true)
	})
	tc.RegisterCleaner(TestdataEntityRequest, CleanerOrderRequest, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteRequestsByIDs(ctx, ids)
		return int(n), translateConstraintError(err, true)
	})
	tc.RegisterCleaner(TestdataEntityRequestType, CleanerOrderRequestType, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteRequestTypesByIDs(ctx, ids)
		return int(n), translateConstraintError(err, true)
	})
	tc.RegisterCleaner(TestdataEntityUser, CleanerOrderUser, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteUsersByIDs(ctx, ids)
		return int(n), translateConstraintError(err, true)
	})
	tc.RegisterCleaner(TestdataEntityRole, CleanerOrderRole, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteCustomRolesByIDs(ctx, ids)
		return int(n), translateConstraintError(err, true)
	})
	tc.RegisterCleaner(TestdataEntityDepartment, CleanerOrderDepartment, func(ctx context.Context, tx pgx.Tx, ids []pgtype.UUID) (int, error) {
		n, err := tc.store.q.WithTx(tx).DeleteDepartmentsByIDs(ctx, ids)
		return int(n), translateConstraintError(err, true)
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
func (tc *TestdataCoordinator) EnqueueGenerate(ctx context.Context, in testgen.GenerateTestdataInput) (testgen.GenerateTestdataOutput, error) {
	if !tc.engine.HasPattern(in.Pattern) && len(tc.engine.RegisteredCodes()) > 0 {
		return testgen.GenerateTestdataOutput{}, &testgen.ValidationError{
			Field:   "pattern",
			Message: fmt.Sprintf("unknown pattern %q", in.Pattern),
		}
	}
	if in.Pattern != "all" && !tc.engine.HasPattern(in.Pattern) && len(tc.engine.RegisteredCodes()) == 0 {
		// Before U4 registers journeys, specific pattern codes like P1 fail validation truthfully,
		// while "all" enqueues and completes truthfully reporting 0 registered patterns.
		return testgen.GenerateTestdataOutput{}, &testgen.ValidationError{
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
			return testgen.GenerateTestdataOutput{}, err
		}
		for _, b := range batches {
			if _, err := tc.DeleteBatch(ctx, b.ID, in.ActorID); err != nil && !errors.Is(err, auth.ErrNotFound) {
				return testgen.GenerateTestdataOutput{}, err
			}
		}
	}

	jobUUID, err := NewUUID()
	if err != nil {
		return testgen.GenerateTestdataOutput{}, err
	}
	batchUUID, err := NewUUID()
	if err != nil {
		return testgen.GenerateTestdataOutput{}, err
	}
	actorUUID, err := parseOptionalActor(in.ActorID)
	if err != nil {
		return testgen.GenerateTestdataOutput{}, err
	}

	payloadBytes, err := json.Marshal(generateJobPayload{
		BatchID: batchUUID.String(),
		Pattern: in.Pattern,
		Count:   in.Count,
		Seed:    in.Seed,
	})
	if err != nil {
		return testgen.GenerateTestdataOutput{}, fmt.Errorf("marshal job payload: %w", err)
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
			RequestedCount: int32(in.Count), //nolint:gosec // G115: validated testdata generation count is small and bounded.
			Counts:         initCounts,
			CreatedBy:      actorUUID,
		}); err != nil {
			return fmt.Errorf("insert testdata batch: %w", err)
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    optionalPGUUIDString(actorUUID),
			EventType:  "testdata.generate_triggered",
			EntityType: "testdata_batch",
			EntityID:   batchUUID.String(),
			Metadata: map[string]any{
				"job_id":  jobUUID.String(),
				"pattern": in.Pattern,
				"count":   in.Count,
				"seed":    in.Seed,
				"clean":   in.Clean,
			},
		})
	})
	if err != nil {
		return testgen.GenerateTestdataOutput{}, err
	}

	if tc.notifyFn != nil {
		tc.notifyFn()
	}

	return testgen.GenerateTestdataOutput{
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
		cause := fmt.Errorf("unmarshal job payload: %w", uErr)
		if fErr := tc.failJobAndBatch(ctx, job, pgtype.UUID{}, cause); fErr != nil {
			return true, fmt.Errorf("mark job %s failed (%w): %w", job.ID.String(), cause, fErr)
		}
		return true, nil
	}
	batchUUID, pErr := ParseUUID(payload.BatchID)
	if pErr != nil {
		if fErr := tc.failJobAndBatch(ctx, job, pgtype.UUID{}, pErr); fErr != nil {
			return true, fmt.Errorf("mark job %s failed (%w): %w", job.ID.String(), pErr, fErr)
		}
		return true, nil
	}

	if err := tc.store.q.MarkTestdataBatchRunning(ctx, batchUUID); err != nil {
		return true, fmt.Errorf("mark testdata batch %s running: %w", batchUUID.String(), err)
	}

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
		if fErr := tc.failJobAndBatch(ctx, job, batchUUID, runErr); fErr != nil {
			return true, fmt.Errorf("mark job %s failed (%w): %w", job.ID.String(), runErr, fErr)
		}
		return true, nil
	}

	progressBytes, err := json.Marshal(runRes)
	if err != nil {
		cause := fmt.Errorf("marshal job progress: %w", err)
		if fErr := tc.failJobAndBatch(ctx, job, batchUUID, cause); fErr != nil {
			return true, fmt.Errorf("mark job %s failed (%w): %w", job.ID.String(), cause, fErr)
		}
		return true, cause
	}
	countsBytes, err := json.Marshal(runRes.CountsByPattern)
	if err != nil {
		cause := fmt.Errorf("marshal testdata batch counts: %w", err)
		if fErr := tc.failJobAndBatch(ctx, job, batchUUID, cause); fErr != nil {
			return true, fmt.Errorf("mark job %s failed (%w): %w", job.ID.String(), cause, fErr)
		}
		return true, cause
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
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    optionalPGUUIDString(job.CreatedBy),
			EventType:  "testdata.generate_completed",
			EntityType: "testdata_batch",
			EntityID:   batchUUID.String(),
			Metadata: map[string]any{
				"job_id":              job.ID.String(),
				"registered_patterns": runRes.RegisteredPatterns,
				"executed_patterns":   runRes.ExecutedPatterns,
				"generated_records":   runRes.GeneratedRecords,
				"counts_by_pattern":   runRes.CountsByPattern,
			},
		})
	})
	return true, err
}

func (tc *TestdataCoordinator) failJobAndBatch(ctx context.Context, job dbgen.Job, batchUUID pgtype.UUID, cause error) error {
	return tc.store.WithTx(ctx, func(q *dbgen.Queries) error {
		if err := q.FailJob(ctx, dbgen.FailJobParams{
			ID:    job.ID,
			Error: pgtype.Text{String: cause.Error(), Valid: true},
		}); err != nil {
			return err
		}
		if batchUUID.Valid {
			if err := q.FailTestdataBatch(ctx, batchUUID); err != nil {
				return err
			}
			if err := insertAuditEntry(ctx, q, AuditEntry{
				ActorID:    optionalPGUUIDString(job.CreatedBy),
				EventType:  "testdata.generate_failed",
				EntityType: "testdata_batch",
				EntityID:   batchUUID.String(),
				Metadata: map[string]any{
					"job_id": job.ID.String(),
					"error":  cause.Error(),
				},
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetJob returns the current state of an asynchronous generation job.
func (tc *TestdataCoordinator) GetJob(ctx context.Context, jobID string) (testgen.TestdataJobView, error) {
	id, err := ParseUUID(jobID)
	if err != nil {
		return testgen.TestdataJobView{}, auth.ErrNotFound
	}
	row, err := tc.store.q.GetJobByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return testgen.TestdataJobView{}, auth.ErrNotFound
	}
	if err != nil {
		return testgen.TestdataJobView{}, fmt.Errorf("get job %s: %w", jobID, err)
	}
	progress := map[string]any{}
	if len(row.Progress) > 0 {
		if err := json.Unmarshal(row.Progress, &progress); err != nil {
			return testgen.TestdataJobView{}, fmt.Errorf("unmarshal job %s progress: %w", jobID, err)
		}
	}

	var errPtr *string
	if row.Error.Valid {
		s := row.Error.String
		errPtr = &s
	}
	return testgen.TestdataJobView{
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
func (tc *TestdataCoordinator) ListBatches(ctx context.Context) ([]testgen.TestdataBatchView, error) {
	rows, err := tc.store.q.ListTestdataBatches(ctx)
	if err != nil {
		return nil, fmt.Errorf("list testdata batches: %w", err)
	}
	out := make([]testgen.TestdataBatchView, 0, len(rows))
	for _, r := range rows {
		counts := map[string]int{}
		if len(r.Counts) > 0 {
			if err := json.Unmarshal(r.Counts, &counts); err != nil {
				return nil, fmt.Errorf("unmarshal testdata batch %s counts: %w", r.ID.String(), err)
			}
		}
		var jobIDPtr *string
		if r.JobID.Valid {
			s := r.JobID.String()
			jobIDPtr = &s
		}
		out = append(out, testgen.TestdataBatchView{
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
		return 0, auth.ErrNotFound
	}
	actorUUID, err := parseOptionalActor(actorID)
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
				return auth.ErrNotFound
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
			return auth.ErrNotFound
		}

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    optionalPGUUIDString(actorUUID),
			EventType:  "testdata.batch_cleaned",
			EntityType: "testdata_batch",
			EntityID:   id.String(),
			Metadata: map[string]any{
				"deleted_records": totalDeleted,
				"deleted_by_type": deletedByType,
				"ledger_entries":  len(recs),
			},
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

func optionalPGUUIDString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return u.String()
}

func parseOptionalActor(actorID string) (pgtype.UUID, error) {
	if actorID == "" {
		return pgtype.UUID{}, nil
	}
	u, err := ParseUUID(actorID)
	if err != nil {
		return pgtype.UUID{}, &testgen.ValidationError{Field: "actor_id", Message: "invalid uuid"}
	}
	return u, nil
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
