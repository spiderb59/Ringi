package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/reqid"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// SystemConfigEntityID is the stable entity UUID recorded in audit_events for system_meta configuration mutations.
const SystemConfigEntityID = "00000000-0000-4000-8000-000000000000"

// NilEntityID is the zero UUID used in audit_events when an unauthenticated event cannot resolve an existing entity row.
const NilEntityID = "00000000-0000-0000-0000-000000000000"

// AuditEntry aliases auth.AuditEntry so AuthStore satisfies domain AuditRecorder directly.
type AuditEntry = auth.AuditEntry

// RecordAuditEvent appends an immutable audit_events row outside a larger domain mutation transaction.
func (s *AuthStore) RecordAuditEvent(ctx context.Context, entry AuditEntry) error {
	return translateConstraintError(insertAuditEntry(ctx, s.q, entry), false)
}
func insertAuditEntry(ctx context.Context, q storeQueries, entry AuditEntry) error {
	pubID, err := NewUUID()
	if err != nil {
		return err
	}
	entityIDStr := entry.EntityID
	if entityIDStr == "" {
		entityIDStr = NilEntityID
	}
	entityUUID, err := ParseUUID(entityIDStr)
	if err != nil {
		return fmt.Errorf("parse audit entity_id: %w", err)
	}

	actorKind := "system"
	var actorUUID pgtype.UUID
	if entry.ActorID != "" {
		actorUUID, err = ParseUUID(entry.ActorID)
		if err != nil {
			return fmt.Errorf("parse audit actor_id: %w", err)
		}
		actorKind = "user"
	}

	onBehalfUUID, err := parseOptionalPGUUID(entry.OnBehalfOfID)
	if err != nil {
		return fmt.Errorf("parse audit on_behalf_of_id: %w", err)
	}
	deptUUID, err := parseOptionalPGUUID(entry.DepartmentID)
	if err != nil {
		return fmt.Errorf("parse audit department_id: %w", err)
	}
	reqIDStr := entry.RequestID
	if reqIDStr == "" {
		reqIDStr = reqid.FromContext(ctx)
	}
	reqUUID, err := parseOptionalPGUUID(reqIDStr)
	if err != nil {
		return fmt.Errorf("parse audit request_id: %w", err)
	}

	meta := entry.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("marshal audit metadata: %w", err)
	}

	_, err = q.InsertAuditEvent(ctx, dbgen.InsertAuditEventParams{
		PublicID:     pubID,
		ActorKind:    actorKind,
		ActorID:      actorUUID,
		OnBehalfOfID: onBehalfUUID,
		DepartmentID: deptUUID,
		EventType:    entry.EventType,
		EntityType:   entry.EntityType,
		EntityID:     entityUUID,
		RequestID:    reqUUID,
		Metadata:     metaBytes,
	})
	return err
}
