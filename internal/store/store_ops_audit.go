package store

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spiderb59/ringi/internal/audit"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/opsdash"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// OpsAuditStore serves the Audit Explorer, CSV export, and Ops Command Dashboard.
type OpsAuditStore struct {
	pool    *pgxpool.Pool
	q       *dbgen.Queries
	sweeper *NotifyStore
}

// NewOpsAuditStore creates an OpsAuditStore backed by pool and sweeper.
func NewOpsAuditStore(pool *pgxpool.Pool, sweeper *NotifyStore) *OpsAuditStore {
	return &OpsAuditStore{
		pool:    pool,
		q:       dbgen.New(pool),
		sweeper: sweeper,
	}
}

func optText(raw string) pgtype.Text {
	t := strings.TrimSpace(raw)
	if t == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: t, Valid: true}
}

func optUUID(raw string) pgtype.UUID {
	t := strings.TrimSpace(raw)
	if t == "" {
		return pgtype.UUID{}
	}
	var u pgtype.UUID
	if err := u.Scan(t); err != nil {
		return pgtype.UUID{}
	}
	return u
}

func uuidStr(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return u.String()
}

// ListAuditEvents returns a paginated slice of audit_events matching optional filters.
func (s *OpsAuditStore) ListAuditEvents(
	ctx context.Context,
	eventType, entityType, actorID, departmentID string,
	limit, offset int,
) (opsdash.AuditEventPage, error) {
	lim, off, err := ntNormLimitOffset(limit, offset)
	if err != nil {
		return opsdash.AuditEventPage{}, err
	}
	lim32, err := ntInt32(lim)
	if err != nil {
		return opsdash.AuditEventPage{}, err
	}
	off32, err := ntInt32(off)
	if err != nil {
		return opsdash.AuditEventPage{}, err
	}
	et := optText(eventType)
	ent := optText(entityType)
	act := optUUID(actorID)
	dep := optUUID(departmentID)

	rows, err := s.q.ListAuditEventsPage(ctx, dbgen.ListAuditEventsPageParams{
		EventType:    et,
		EntityType:   ent,
		ActorID:      act,
		DepartmentID: dep,
		PageLimit:    lim32,
		PageOffset:   off32,
	})
	if err != nil {
		return opsdash.AuditEventPage{}, err
	}
	total, err := s.q.CountAuditEvents(ctx, dbgen.CountAuditEventsParams{
		EventType:    et,
		EntityType:   ent,
		ActorID:      act,
		DepartmentID: dep,
	})
	if err != nil {
		return opsdash.AuditEventPage{}, err
	}
	out := make([]opsdash.AuditEvent, 0, len(rows))
	for _, r := range rows {
		out = append(out, opsdash.AuditEvent{
			PublicID:     r.PublicID.String(),
			OccurredAt:   r.OccurredAt.Time.UTC().Format(time.RFC3339),
			ActorKind:    r.ActorKind,
			ActorID:      uuidStr(r.ActorID),
			OnBehalfOfID: uuidStr(r.OnBehalfOfID),
			DepartmentID: uuidStr(r.DepartmentID),
			EventType:    r.EventType,
			EntityType:   r.EntityType,
			EntityID:     r.EntityID.String(),
			RequestID:    uuidStr(r.RequestID),
			MetadataJSON: string(r.Metadata),
		})
	}
	return opsdash.AuditEventPage{Events: out, Total: total, Limit: lim, Offset: off}, nil
}

// ExportAuditEvents returns filtered audit rows for CSV streaming and records audit.exported_csv.
func (s *OpsAuditStore) ExportAuditEvents(
	ctx context.Context,
	actorID string,
	eventType, entityType, filterActorID, departmentID string,
) ([]audit.EventRow, error) {
	rows, err := s.q.ListAuditEventsForExport(ctx, dbgen.ListAuditEventsForExportParams{
		EventType:    optText(eventType),
		EntityType:   optText(entityType),
		ActorID:      optUUID(filterActorID),
		DepartmentID: optUUID(departmentID),
	})
	if err != nil {
		return nil, err
	}

	out := make([]audit.EventRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, audit.EventRow{
			PublicID:     r.PublicID.String(),
			OccurredAt:   r.OccurredAt.Time.UTC().Format(time.RFC3339),
			ActorKind:    r.ActorKind,
			ActorID:      uuidStr(r.ActorID),
			OnBehalfOfID: uuidStr(r.OnBehalfOfID),
			DepartmentID: uuidStr(r.DepartmentID),
			EventType:    r.EventType,
			EntityType:   r.EntityType,
			EntityID:     r.EntityID.String(),
			RequestID:    uuidStr(r.RequestID),
			MetadataJSON: string(r.Metadata),
		})
	}

	// Self-audit every export inside a transaction.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertAuditEntry(ctx, s.q.WithTx(tx), auth.AuditEntry{
		EventType:  audit.EventTypeExportedCSV,
		ActorID:    actorID,
		EntityType: "audit_export",
		EntityID:   actorID,
		Metadata:   map[string]any{"row_count": len(out)},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

// GetOpsSummary returns aggregated operational command dashboard counts.
func (s *OpsAuditStore) GetOpsSummary(ctx context.Context) (opsdash.OpsSummary, error) {
	row, err := s.q.GetOpsSummaryCounts(ctx)
	if err != nil {
		return opsdash.OpsSummary{}, err
	}
	return opsdash.OpsSummary{
		InReviewRequests:          row.InReviewRequests,
		StaleSteps:                row.StaleSteps,
		DepartmentsMissingLeaders: row.DepartmentsMissingLeaders,
		ActiveUsers:               row.ActiveUsers,
		AuditEventCount:           row.AuditEventCount,
	}, nil
}

// TriggerReminderSweep runs one idempotent stale-step reminder sweep immediately.
func (s *OpsAuditStore) TriggerReminderSweep(ctx context.Context) (int, error) {
	now := time.Now().UTC()
	return s.sweeper.SweepStaleSteps(ctx, now.Add(-notify.StaleStepThreshold), now)
}
