package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// CatalogStore implements catalog.Store over pgx/v5 and sqlc-generated queries.
type CatalogStore struct {
	pool *pgxpool.Pool
	db   dbgen.DBTX
	q    *dbgen.Queries
}

var _ catalog.Store = (*CatalogStore)(nil)

// NewCatalogStore constructs a CatalogStore backed by the shared pgxpool.Pool.
func NewCatalogStore(pool *pgxpool.Pool) *CatalogStore {
	return &CatalogStore{pool: pool, db: pool, q: dbgen.New(pool)}
}

// WithTx returns a shallow copy of CatalogStore executing all read queries on tx
// so callers already holding an open transaction never acquire a second pool connection.
func (s *CatalogStore) WithTx(tx pgx.Tx) *CatalogStore {
	return &CatalogStore{
		pool: s.pool,
		db:   tx,
		q:    s.q.WithTx(tx),
	}
}

func escapeILIKE(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%"
}

func pgTextPattern(search string) pgtype.Text {
	if search == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: escapeILIKE(search), Valid: true}
}

func int64ToPGInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func pgInt8ToPtr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	c := v.Int64
	return &c
}

func safeInt32(n int) (int32, error) {
	if n < 0 || n > math.MaxInt32 {
		return 0, &catalog.ValidationError{Field: "pagination", Message: "out of range"}
	}
	return int32(n), nil
}

func mapRequestTypeRow(r dbgen.RequestType, stepCount int) (catalog.RequestType, error) {
	defs := []catalog.FieldDef{}
	if len(r.FieldDefs) > 0 {
		if err := json.Unmarshal(r.FieldDefs, &defs); err != nil {
			return catalog.RequestType{}, fmt.Errorf("decode request_type field_defs: %w", err)
		}
	}
	return catalog.RequestType{
		ID:            r.ID.String(),
		Code:          r.Code,
		NameJA:        r.NameJa,
		NameEN:        r.NameEn,
		DescriptionJA: r.DescriptionJa,
		DescriptionEN: r.DescriptionEn,
		AmountPolicy:  catalog.AmountPolicy(r.AmountPolicy),
		FieldDefs:     defs,
		IsActive:      r.IsActive,
		StepCount:     stepCount,
		CreatedAt:     r.CreatedAt.Time,
		UpdatedAt:     r.UpdatedAt.Time,
	}, nil
}

func mapWorkflowStepRow(r dbgen.WorkflowStep) catalog.WorkflowStep {
	var targetUserID *string
	if r.TargetUserID.Valid {
		s := r.TargetUserID.String()
		targetUserID = &s
	}
	var targetRole catalog.TargetRole
	if r.TargetRole.Valid {
		targetRole = catalog.TargetRole(r.TargetRole.String)
	}
	return catalog.WorkflowStep{
		ID:            r.ID.String(),
		RequestTypeID: r.RequestTypeID.String(),
		Position:      int(r.Position),
		NameJA:        r.NameJa,
		NameEN:        r.NameEn,
		TargetKind:    catalog.TargetKind(r.TargetKind),
		TargetUserID:  targetUserID,
		TargetRole:    targetRole,
		MinAmountYen:  pgInt8ToPtr(r.MinAmountYen),
		CreatedAt:     r.CreatedAt.Time,
		UpdatedAt:     r.UpdatedAt.Time,
	}
}

func translateCatalogError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return catalog.ErrConflict
		case "23503":
			return catalog.ErrRequestTypeInUse
		}
	}
	return err
}

func (s *CatalogStore) stepCountMap(ctx context.Context) (map[string]int, error) {
	rows, err := s.q.CountWorkflowStepsGroupByRequestType(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.RequestTypeID.String()] = int(r.StepCount)
	}
	return counts, nil
}

// ListActiveRequestTypesPage implements catalog.Store.
func (s *CatalogStore) ListActiveRequestTypesPage(ctx context.Context, params catalog.ListParams) (catalog.RequestTypePage, error) {
	pat := pgTextPattern(params.Search)
	total, err := s.q.CountActiveRequestTypes(ctx, pat)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	lim, err := safeInt32(params.Limit)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	off, err := safeInt32(params.Offset)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	rows, err := s.q.ListActiveRequestTypesPage(ctx, dbgen.ListActiveRequestTypesPageParams{
		SearchPattern: pat,
		SortBy:        params.Sort,
		PageLimit:     lim,
		PageOffset:    off,
	})
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	counts, err := s.stepCountMap(ctx)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	out := make([]catalog.RequestType, 0, len(rows))
	for _, r := range rows {
		rt, mapErr := mapRequestTypeRow(r, counts[r.ID.String()])
		if mapErr != nil {
			return catalog.RequestTypePage{}, mapErr
		}
		out = append(out, rt)
	}
	return catalog.RequestTypePage{
		RequestTypes: out,
		Total:        int(total),
		Limit:        params.Limit,
		Offset:       params.Offset,
	}, nil
}

// ListAdminRequestTypesPage implements catalog.Store.
func (s *CatalogStore) ListAdminRequestTypesPage(ctx context.Context, params catalog.ListParams) (catalog.RequestTypePage, error) {
	pat := pgTextPattern(params.Search)
	total, err := s.q.CountAdminRequestTypes(ctx, pat)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	lim, err := safeInt32(params.Limit)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	off, err := safeInt32(params.Offset)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	rows, err := s.q.ListAdminRequestTypesPage(ctx, dbgen.ListAdminRequestTypesPageParams{
		SearchPattern: pat,
		SortBy:        params.Sort,
		PageLimit:     lim,
		PageOffset:    off,
	})
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	counts, err := s.stepCountMap(ctx)
	if err != nil {
		return catalog.RequestTypePage{}, err
	}
	out := make([]catalog.RequestType, 0, len(rows))
	for _, r := range rows {
		rt, mapErr := mapRequestTypeRow(r, counts[r.ID.String()])
		if mapErr != nil {
			return catalog.RequestTypePage{}, mapErr
		}
		out = append(out, rt)
	}
	return catalog.RequestTypePage{
		RequestTypes: out,
		Total:        int(total),
		Limit:        params.Limit,
		Offset:       params.Offset,
	}, nil
}

// GetRequestTypeByID implements catalog.Store.
func (s *CatalogStore) GetRequestTypeByID(ctx context.Context, id string) (catalog.RequestType, error) {
	uid, err := ParseUUID(id)
	if err != nil {
		return catalog.RequestType{}, catalog.ErrNotFound
	}
	r, err := s.q.GetRequestTypeByID(ctx, uid)
	if err != nil {
		return catalog.RequestType{}, translateCatalogError(err)
	}
	steps, err := s.q.ListWorkflowStepsByRequestType(ctx, uid)
	if err != nil {
		return catalog.RequestType{}, err
	}
	return mapRequestTypeRow(r, len(steps))
}

// CreateRequestType implements catalog.Store.
func (s *CatalogStore) CreateRequestType(ctx context.Context, rt catalog.RequestType, audit catalog.AuditEntry) (catalog.RequestType, error) {
	uid, err := ParseUUID(rt.ID)
	if err != nil {
		return catalog.RequestType{}, fmt.Errorf("parse request_type id: %w", err)
	}
	defsJSON, err := json.Marshal(rt.FieldDefs)
	if err != nil {
		return catalog.RequestType{}, fmt.Errorf("encode field_defs: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return catalog.RequestType{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	row, err := q.CreateRequestType(ctx, dbgen.CreateRequestTypeParams{
		ID:            uid,
		Code:          rt.Code,
		NameJa:        rt.NameJA,
		NameEn:        rt.NameEN,
		DescriptionJa: rt.DescriptionJA,
		DescriptionEn: rt.DescriptionEN,
		AmountPolicy:  string(rt.AmountPolicy),
		FieldDefs:     defsJSON,
		IsActive:      rt.IsActive,
	})
	if err != nil {
		return catalog.RequestType{}, translateCatalogError(err)
	}
	if err := insertAuditEntry(ctx, q, toStoreAudit(audit)); err != nil {
		return catalog.RequestType{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return catalog.RequestType{}, err
	}
	return mapRequestTypeRow(row, 0)
}

// UpdateRequestType implements catalog.Store.
func (s *CatalogStore) UpdateRequestType(ctx context.Context, id string, input catalog.UpdateRequestTypeInput, audit catalog.AuditEntry) (catalog.RequestType, error) {
	uid, err := ParseUUID(id)
	if err != nil {
		return catalog.RequestType{}, catalog.ErrNotFound
	}
	defsJSON, err := json.Marshal(input.FieldDefs)
	if err != nil {
		return catalog.RequestType{}, fmt.Errorf("encode field_defs: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return catalog.RequestType{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	row, err := q.UpdateRequestType(ctx, dbgen.UpdateRequestTypeParams{
		ID:            uid,
		NameJa:        input.NameJA,
		NameEn:        input.NameEN,
		DescriptionJa: input.DescriptionJA,
		DescriptionEn: input.DescriptionEN,
		AmountPolicy:  string(input.AmountPolicy),
		FieldDefs:     defsJSON,
		IsActive:      input.IsActive,
	})
	if err != nil {
		return catalog.RequestType{}, translateCatalogError(err)
	}
	if err := insertAuditEntry(ctx, q, toStoreAudit(audit)); err != nil {
		return catalog.RequestType{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return catalog.RequestType{}, err
	}
	return mapRequestTypeRow(row, 0)
}

// DeleteRequestType implements catalog.Store.
func (s *CatalogStore) DeleteRequestType(ctx context.Context, id string, audit catalog.AuditEntry) error {
	uid, err := ParseUUID(id)
	if err != nil {
		return catalog.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	n, err := q.DeleteRequestType(ctx, uid)
	if err != nil {
		return translateCatalogError(err)
	}
	if n == 0 {
		return catalog.ErrNotFound
	}
	if err := insertAuditEntry(ctx, q, toStoreAudit(audit)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ListWorkflowSteps implements catalog.Store.
func (s *CatalogStore) ListWorkflowSteps(ctx context.Context, requestTypeID string) ([]catalog.WorkflowStep, error) {
	uid, err := ParseUUID(requestTypeID)
	if err != nil {
		return nil, catalog.ErrNotFound
	}
	rows, err := s.q.ListWorkflowStepsByRequestType(ctx, uid)
	if err != nil {
		return nil, err
	}
	out := make([]catalog.WorkflowStep, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapWorkflowStepRow(r))
	}
	return out, nil
}

// ReplaceWorkflowSteps implements catalog.Store.
func (s *CatalogStore) ReplaceWorkflowSteps(ctx context.Context, requestTypeID string, steps []catalog.WorkflowStepInput, audit catalog.AuditEntry) ([]catalog.WorkflowStep, error) {
	rtUID, err := ParseUUID(requestTypeID)
	if err != nil {
		return nil, catalog.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	if err := q.DeleteWorkflowStepsByRequestType(ctx, rtUID); err != nil {
		return nil, err
	}
	out := make([]catalog.WorkflowStep, 0, len(steps))
	for i, st := range steps {
		pos, err := safeInt32(i + 1)
		if err != nil {
			return nil, err
		}
		stepID, err := uuid.NewRandom()
		if err != nil {
			return nil, err
		}
		var targetUser pgtype.UUID
		if st.TargetKind == catalog.TargetKindUser && st.TargetUserID != nil {
			targetUser, err = ParseUUID(*st.TargetUserID)
			if err != nil {
				return nil, &catalog.ValidationError{Field: "steps.target_user_id", Message: "invalid uuid"}
			}
		}
		var targetRole pgtype.Text
		if st.TargetKind == catalog.TargetKindRole && st.TargetRole != "" {
			targetRole = pgtype.Text{String: string(st.TargetRole), Valid: true}
		}
		row, err := q.CreateWorkflowStep(ctx, dbgen.CreateWorkflowStepParams{
			ID:            pgtype.UUID{Bytes: stepID, Valid: true},
			RequestTypeID: rtUID,
			Position:      pos,
			NameJa:        strings.TrimSpace(st.NameJA),
			NameEn:        strings.TrimSpace(st.NameEN),
			TargetKind:    string(st.TargetKind),
			TargetUserID:  targetUser,
			TargetRole:    targetRole,
			MinAmountYen:  int64ToPGInt8(st.MinAmountYen),
		})
		if err != nil {
			return nil, translateCatalogError(err)
		}
		out = append(out, mapWorkflowStepRow(row))
	}
	if err := insertAuditEntry(ctx, q, toStoreAudit(audit)); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

// GetUserDepartmentID implements catalog.Store.
func (s *CatalogStore) GetUserDepartmentID(ctx context.Context, userID string) (string, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return "", catalog.ErrNotFound
	}
	var deptID pgtype.UUID
	if err := s.pool.QueryRow(ctx, `SELECT department_id FROM users WHERE id = $1`, uid).Scan(&deptID); err != nil {
		return "", translateCatalogError(err)
	}
	return deptID.String(), nil
}

// GetDepartmentLeaders implements catalog.Store.
func (s *CatalogStore) GetDepartmentLeaders(ctx context.Context, departmentID string) (catalog.DepartmentLeaders, error) {
	deptUID, err := ParseUUID(departmentID)
	if err != nil {
		return catalog.DepartmentLeaders{}, catalog.ErrNotFound
	}
	dept, err := s.q.GetDepartmentByID(ctx, deptUID)
	if err != nil {
		return catalog.DepartmentLeaders{}, translateCatalogError(err)
	}
	var leaders catalog.DepartmentLeaders
	if dept.PrimarySectionChiefID.Valid {
		leaders.PrimarySectionChiefID = dept.PrimarySectionChiefID.String()
	}
	if dept.PrimaryDepartmentHeadID.Valid {
		leaders.PrimaryDepartmentHeadID = dept.PrimaryDepartmentHeadID.String()
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, display_name_ja, display_name_en, department_tier, is_active
		FROM users
		WHERE department_id = $1 AND is_active = true AND department_tier IN ('manager', 'department_head')
		ORDER BY id ASC
	`, deptUID)
	if err != nil {
		return catalog.DepartmentLeaders{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var id pgtype.UUID
		var nameJA, nameEN, tier string
		var active bool
		if err := rows.Scan(&id, &nameJA, &nameEN, &tier, &active); err != nil {
			return catalog.DepartmentLeaders{}, err
		}
		a := catalog.Approver{
			ID:            id.String(),
			DisplayNameJA: nameJA,
			DisplayNameEN: nameEN,
			IsActive:      active,
		}
		switch tier {
		case "manager":
			leaders.SectionChiefs = append(leaders.SectionChiefs, a)
		case "department_head":
			leaders.DepartmentHeads = append(leaders.DepartmentHeads, a)
		}
	}
	return leaders, rows.Err()
}

// ListActiveFinanceApprovers implements catalog.Store.
func (s *CatalogStore) ListActiveFinanceApprovers(ctx context.Context) ([]catalog.Approver, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, display_name_ja, display_name_en, is_active
		FROM users
		WHERE is_active = true AND is_finance_approver = true
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []catalog.Approver
	for rows.Next() {
		var id pgtype.UUID
		var nameJA, nameEN string
		var active bool
		if err := rows.Scan(&id, &nameJA, &nameEN, &active); err != nil {
			return nil, err
		}
		out = append(out, catalog.Approver{
			ID:            id.String(),
			DisplayNameJA: nameJA,
			DisplayNameEN: nameEN,
			IsActive:      active,
		})
	}
	return out, rows.Err()
}

// GetApproversByIDs implements catalog.Store.
func (s *CatalogStore) GetApproversByIDs(ctx context.Context, ids []string) (map[string]catalog.Approver, error) {
	uuids := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		uid, err := ParseUUID(id)
		if err != nil {
			continue
		}
		uuids = append(uuids, uid)
	}
	if len(uuids) == 0 {
		return map[string]catalog.Approver{}, nil
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, display_name_ja, display_name_en, is_active
		FROM users
		WHERE id = ANY($1::uuid[])
	`, uuids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]catalog.Approver, len(uuids))
	for rows.Next() {
		var id pgtype.UUID
		var nameJA, nameEN string
		var active bool
		if err := rows.Scan(&id, &nameJA, &nameEN, &active); err != nil {
			return nil, err
		}
		out[id.String()] = catalog.Approver{
			ID:            id.String(),
			DisplayNameJA: nameJA,
			DisplayNameEN: nameEN,
			IsActive:      active,
		}
	}
	return out, rows.Err()
}

func toStoreAudit(a catalog.AuditEntry) AuditEntry {
	return AuditEntry{
		ActorID:      a.ActorID,
		DepartmentID: a.DepartmentID,
		EventType:    a.EventType,
		EntityType:   a.EntityType,
		EntityID:     a.EntityID,
		Metadata:     a.Metadata,
	}
}
