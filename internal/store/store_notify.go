package store

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// NotifyStore persists delegations, notifications, and idempotent stale-step reminders.
type NotifyStore struct {
	pool *pgxpool.Pool
	q    *dbgen.Queries
}

// NewNotifyStore creates a NotifyStore backed by pool.
func NewNotifyStore(pool *pgxpool.Pool) *NotifyStore {
	return &NotifyStore{pool: pool, q: dbgen.New(pool)}
}

func ntNewUUID() ([16]byte, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return id, fmt.Errorf("generate uuid: %w", err)
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	return id, nil
}

func ntParseUUID(raw string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if err := u.Scan(strings.TrimSpace(raw)); err != nil {
		return pgtype.UUID{}, notify.ErrNotFound
	}
	return u, nil
}

func ntInt32(n int) (int32, error) {
	if n < 0 || n > math.MaxInt32 {
		return 0, &notify.ValidationError{Field: "pagination", Message: "out of range"}
	}
	return int32(n), nil
}

func ntNormLimitOffset(limit, offset int) (int, int, error) {
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 {
		return 0, 0, &notify.ValidationError{Field: "limit", Message: "must be between 1 and 100"}
	}
	if offset < 0 {
		return 0, 0, &notify.ValidationError{Field: "offset", Message: "must be non-negative"}
	}
	return limit, offset, nil
}

func mapDelegationRow(r dbgen.Delegation) notify.Delegation {
	var revoked *time.Time
	if r.RevokedAt.Valid {
		t := r.RevokedAt.Time
		revoked = &t
	}
	return notify.Delegation{
		ID:          r.ID.String(),
		PrincipalID: r.PrincipalID.String(),
		DelegateID:  r.DelegateID.String(),
		StartsAt:    r.StartsAt.Time,
		EndsAt:      r.EndsAt.Time,
		Reason:      r.Reason,
		RevokedAt:   revoked,
		CreatedBy:   r.CreatedBy.String(),
		CreatedAt:   r.CreatedAt.Time,
		UpdatedAt:   r.UpdatedAt.Time,
	}
}

func mapNotificationRow(r dbgen.Notification) notify.Notification {
	var reqID *string
	if r.RequestID.Valid {
		s := r.RequestID.String()
		reqID = &s
	}
	var readAt *time.Time
	if r.ReadAt.Valid {
		t := r.ReadAt.Time
		readAt = &t
	}
	return notify.Notification{
		ID:        r.ID.String(),
		UserID:    r.UserID.String(),
		EventType: r.EventType,
		RequestID: reqID,
		TitleJA:   r.TitleJa,
		TitleEN:   r.TitleEn,
		BodyJA:    r.BodyJa,
		BodyEN:    r.BodyEn,
		ReadAt:    readAt,
		CreatedAt: r.CreatedAt.Time,
	}
}

// ListDelegations returns paginated delegations for the caller (admin sees all if canManageAny).
func (s *NotifyStore) ListDelegations(ctx context.Context, actorID string, canManageAny bool, limit, offset int) (notify.DelegationPage, error) {
	lim, off, err := ntNormLimitOffset(limit, offset)
	if err != nil {
		return notify.DelegationPage{}, err
	}
	lim32, err := ntInt32(lim)
	if err != nil {
		return notify.DelegationPage{}, err
	}
	off32, err := ntInt32(off)
	if err != nil {
		return notify.DelegationPage{}, err
	}
	var principalFilter pgtype.UUID
	if !canManageAny {
		principalFilter, err = ntParseUUID(actorID)
		if err != nil {
			return notify.DelegationPage{}, err
		}
	}
	rows, err := s.q.ListDelegationsPage(ctx, dbgen.ListDelegationsPageParams{
		PrincipalID: principalFilter,
		PageLimit:   lim32,
		PageOffset:  off32,
	})
	if err != nil {
		return notify.DelegationPage{}, err
	}
	total, err := s.q.CountDelegations(ctx, dbgen.CountDelegationsParams{
		PrincipalID: principalFilter,
	})
	if err != nil {
		return notify.DelegationPage{}, err
	}
	out := make([]notify.Delegation, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapDelegationRow(r))
	}
	return notify.DelegationPage{Delegations: out, Total: total, Limit: lim, Offset: off}, nil
}

// CreateDelegation persists a new delegation after validating window and self-delegation rules.
func (s *NotifyStore) CreateDelegation(
	ctx context.Context,
	actorID string,
	perms []string,
	principalID string,
	delegateID string,
	startsAt time.Time,
	endsAt time.Time,
	reason string,
) (notify.Delegation, error) {
	if strings.TrimSpace(principalID) == "" {
		principalID = actorID
	}
	canManageAny := slices.Contains(perms, "delegations:manage_any")
	canManageOwn := slices.Contains(perms, "delegations:manage_own")
	if principalID != actorID && !canManageAny {
		return notify.Delegation{}, notify.ErrForbidden
	}
	if principalID == actorID && !canManageOwn && !canManageAny {
		return notify.Delegation{}, notify.ErrForbidden
	}
	if err := notify.ValidateDelegationInput(principalID, delegateID, startsAt, endsAt, reason); err != nil {
		return notify.Delegation{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return notify.Delegation{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	idBytes, err := ntNewUUID()
	if err != nil {
		return notify.Delegation{}, err
	}
	pUID, err := ntParseUUID(principalID)
	if err != nil {
		return notify.Delegation{}, &notify.ValidationError{Field: "principal_id", Message: "invalid uuid"}
	}
	dUID, err := ntParseUUID(delegateID)
	if err != nil {
		return notify.Delegation{}, &notify.ValidationError{Field: "delegate_id", Message: "invalid uuid"}
	}
	aUID, err := ntParseUUID(actorID)
	if err != nil {
		return notify.Delegation{}, notify.ErrNotFound
	}
	row, err := q.CreateDelegation(ctx, dbgen.CreateDelegationParams{
		ID:          pgtype.UUID{Bytes: idBytes, Valid: true},
		PrincipalID: pUID,
		DelegateID:  dUID,
		StartsAt:    pgtype.Timestamptz{Time: startsAt, Valid: true},
		EndsAt:      pgtype.Timestamptz{Time: endsAt, Valid: true},
		Reason:      strings.TrimSpace(reason),
		CreatedBy:   aUID,
	})
	if err != nil {
		return notify.Delegation{}, err
	}

	if err := insertAuditEntry(ctx, q, auth.AuditEntry{
		EventType:  notify.EventTypeDelegationCreated,
		ActorID:    actorID,
		EntityType: "delegation",
		EntityID:   row.ID.String(),
		Metadata: map[string]any{
			"principal_id": principalID,
			"delegate_id":  delegateID,
		},
	}); err != nil {
		return notify.Delegation{}, err
	}

	if err := s.insertNotificationTx(ctx, q, delegateID, notify.EventTypeDelegationCreated, "",
		"代理承認が設定されました",
		"Proxy approval delegation assigned",
		"代理承認ウィンドウが登録されました。",
		"A proxy approval window has been assigned to you.",
	); err != nil {
		return notify.Delegation{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return notify.Delegation{}, err
	}
	return mapDelegationRow(row), nil
}

// UpdateDelegation updates window/reason of an active delegation.
func (s *NotifyStore) UpdateDelegation(
	ctx context.Context,
	actorID string,
	perms []string,
	delegationID string,
	startsAt time.Time,
	endsAt time.Time,
	reason string,
) (notify.Delegation, error) {
	uid, err := ntParseUUID(delegationID)
	if err != nil {
		return notify.Delegation{}, err
	}
	existing, err := s.q.GetDelegationByID(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return notify.Delegation{}, notify.ErrNotFound
		}
		return notify.Delegation{}, err
	}
	canManageAny := slices.Contains(perms, "delegations:manage_any")
	if existing.PrincipalID.String() != actorID && !canManageAny {
		return notify.Delegation{}, notify.ErrNotFound
	}
	if err := notify.ValidateDelegationInput(existing.PrincipalID.String(), existing.DelegateID.String(), startsAt, endsAt, reason); err != nil {
		return notify.Delegation{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return notify.Delegation{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	row, err := q.UpdateDelegation(ctx, dbgen.UpdateDelegationParams{
		ID:       uid,
		StartsAt: pgtype.Timestamptz{Time: startsAt, Valid: true},
		EndsAt:   pgtype.Timestamptz{Time: endsAt, Valid: true},
		Reason:   strings.TrimSpace(reason),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return notify.Delegation{}, notify.ErrNotFound
		}
		return notify.Delegation{}, err
	}
	if err := insertAuditEntry(ctx, q, auth.AuditEntry{
		EventType:  notify.EventTypeDelegationUpdated,
		ActorID:    actorID,
		EntityType: "delegation",
		EntityID:   row.ID.String(),
	}); err != nil {
		return notify.Delegation{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return notify.Delegation{}, err
	}
	return mapDelegationRow(row), nil
}

// RevokeDelegation revokes a delegation immediately.
func (s *NotifyStore) RevokeDelegation(ctx context.Context, actorID string, perms []string, delegationID string) error {
	uid, err := ntParseUUID(delegationID)
	if err != nil {
		return err
	}
	existing, err := s.q.GetDelegationByID(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return notify.ErrNotFound
		}
		return err
	}
	canManageAny := slices.Contains(perms, "delegations:manage_any")
	if existing.PrincipalID.String() != actorID && !canManageAny {
		return notify.ErrNotFound
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	affected, err := q.RevokeDelegation(ctx, uid)
	if err != nil {
		return err
	}
	if affected == 0 {
		return notify.ErrNotFound
	}
	if err := insertAuditEntry(ctx, q, auth.AuditEntry{
		EventType:  notify.EventTypeDelegationRevoked,
		ActorID:    actorID,
		EntityType: "delegation",
		EntityID:   delegationID,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ListNotifications returns paginated notifications for userID.
func (s *NotifyStore) ListNotifications(ctx context.Context, userID string, unreadOnly bool, limit, offset int) (notify.NotificationPage, error) {
	lim, off, err := ntNormLimitOffset(limit, offset)
	if err != nil {
		return notify.NotificationPage{}, err
	}
	lim32, err := ntInt32(lim)
	if err != nil {
		return notify.NotificationPage{}, err
	}
	off32, err := ntInt32(off)
	if err != nil {
		return notify.NotificationPage{}, err
	}
	uid, err := ntParseUUID(userID)
	if err != nil {
		return notify.NotificationPage{}, err
	}
	rows, err := s.q.ListNotificationsForUserPage(ctx, dbgen.ListNotificationsForUserPageParams{
		UserID:     uid,
		UnreadOnly: unreadOnly,
		PageLimit:  lim32,
		PageOffset: off32,
	})
	if err != nil {
		return notify.NotificationPage{}, err
	}
	total, err := s.q.CountNotificationsForUser(ctx, dbgen.CountNotificationsForUserParams{
		UserID:     uid,
		UnreadOnly: unreadOnly,
	})
	if err != nil {
		return notify.NotificationPage{}, err
	}
	out := make([]notify.Notification, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapNotificationRow(r))
	}
	return notify.NotificationPage{Notifications: out, Total: total, Limit: lim, Offset: off}, nil
}

// UnreadCount returns the unread notification count for userID.
func (s *NotifyStore) UnreadCount(ctx context.Context, userID string) (int64, error) {
	uid, err := ntParseUUID(userID)
	if err != nil {
		return 0, err
	}
	return s.q.CountUnreadNotificationsForUser(ctx, uid)
}

// MarkRead marks a single notification read iff it belongs to userID (404 IDOR masking otherwise).
func (s *NotifyStore) MarkRead(ctx context.Context, userID, notificationID string) error {
	nUID, err := ntParseUUID(notificationID)
	if err != nil {
		return err
	}
	uUID, err := ntParseUUID(userID)
	if err != nil {
		return err
	}
	affected, err := s.q.MarkNotificationRead(ctx, dbgen.MarkNotificationReadParams{
		ID:     nUID,
		UserID: uUID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return notify.ErrNotFound
	}
	return nil
}

// MarkAllRead marks all unread notifications for userID as read and returns the new unread count (0).
func (s *NotifyStore) MarkAllRead(ctx context.Context, userID string) (int64, error) {
	uUID, err := ntParseUUID(userID)
	if err != nil {
		return 0, err
	}
	if _, err := s.q.MarkAllNotificationsRead(ctx, uUID); err != nil {
		return 0, err
	}
	return 0, nil
}

// SweepStaleSteps implements notify.StaleStepSweeper against PostgreSQL idempotently.
func (s *NotifyStore) SweepStaleSteps(ctx context.Context, cutoff time.Time, now time.Time) (int, error) {
	rows, err := s.q.ListActiveStaleSteps(ctx, dbgen.ListActiveStaleStepsParams{
		ActivatedAt: pgtype.Timestamptz{Time: cutoff, Valid: true},
		BatchLimit:  100,
	})
	if err != nil {
		return 0, err
	}
	dispatched := 0
	for _, st := range rows {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return dispatched, err
		}
		q := s.q.WithTx(tx)
		affected, err := q.MarkStepReminded(ctx, dbgen.MarkStepRemindedParams{
			ID:         st.ID,
			RemindedAt: pgtype.Timestamptz{Time: now, Valid: true},
		})
		if err != nil || affected == 0 {
			_ = tx.Rollback(ctx)
			if err != nil {
				return dispatched, err
			}
			continue
		}
		if err := s.insertNotificationTx(
			ctx, q, st.AssigneeUserID.String(), notify.EventTypeStaleStepReminded, st.RequestID.String(),
			"承認待ちが滞留しています",
			"Approval step awaiting action",
			fmt.Sprintf("「%s」が 72 時間以上承認待ちです。", st.NameJa),
			fmt.Sprintf("\"%s\" has been waiting for over 72 hours.", st.NameEn),
		); err != nil {
			_ = tx.Rollback(ctx)
			return dispatched, err
		}
		if err := insertAuditEntry(ctx, q, auth.AuditEntry{
			EventType:  notify.EventTypeStaleStepReminded,
			EntityType: "step_instance",
			EntityID:   st.ID.String(),
		}); err != nil {
			_ = tx.Rollback(ctx)
			return dispatched, err
		}
		if err := tx.Commit(ctx); err != nil {
			return dispatched, err
		}
		dispatched++
	}
	return dispatched, nil
}

func (s *NotifyStore) insertNotificationTx(
	ctx context.Context,
	q *dbgen.Queries,
	userID, eventType, requestID, titleJA, titleEN, bodyJA, bodyEN string,
) error {
	idBytes, err := ntNewUUID()
	if err != nil {
		return err
	}
	uUID, err := ntParseUUID(userID)
	if err != nil {
		return err
	}
	var rUID pgtype.UUID
	if requestID != "" {
		var parseErr error
		rUID, parseErr = ntParseUUID(requestID)
		if parseErr != nil {
			return fmt.Errorf("parse notification request_id %q: %w", requestID, parseErr)
		}
	}
	_, err = q.InsertNotification(ctx, dbgen.InsertNotificationParams{
		ID:        pgtype.UUID{Bytes: idBytes, Valid: true},
		UserID:    uUID,
		EventType: eventType,
		RequestID: rUID,
		TitleJa:   titleJA,
		TitleEn:   titleEN,
		BodyJa:    bodyJA,
		BodyEn:    bodyEN,
	})
	return err
}
