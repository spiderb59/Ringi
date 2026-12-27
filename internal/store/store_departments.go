package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// DepartmentSummaryRecord aliases org.DepartmentSummary so OrgStore satisfies consumer interfaces directly.
type DepartmentSummaryRecord = org.DepartmentSummary

// AdminDepartmentRecord aliases org.AdminDepartment so OrgStore satisfies consumer interfaces directly.
type AdminDepartmentRecord = org.AdminDepartment

// CreateDepartmentInput aliases org.CreateDepartmentInput so OrgStore satisfies consumer interfaces directly.
type CreateDepartmentInput = org.CreateDepartmentInput

// UpdateDepartmentInput aliases org.UpdateDepartmentInput so OrgStore satisfies consumer interfaces directly.
type UpdateDepartmentInput = org.UpdateDepartmentInput

// DepartmentHierarchySnapshot is a value-backed org.ParentLookup loaded with explicit context (zero stored context.Context).
type DepartmentHierarchySnapshot struct {
	users map[string]org.UserRef
}

var _ org.ParentLookup = DepartmentHierarchySnapshot{}

// GetUserRef implements org.ParentLookup.
func (s DepartmentHierarchySnapshot) GetUserRef(id string) (org.UserRef, bool) {
	u, ok := s.users[id]
	return u, ok
}

// LoadHierarchyLookup builds a DepartmentHierarchySnapshot satisfying org.ParentLookup for departmentID and optional candidateManagerID.
func (s *OrgStore) LoadHierarchyLookup(ctx context.Context, departmentID, candidateManagerID string) (org.ParentLookup, error) {
	deptUUID, err := ParseUUID(departmentID)
	if err != nil {
		return nil, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
	}
	var mgrUUID pgtype.UUID
	if strings.TrimSpace(candidateManagerID) != "" {
		mgrUUID, err = ParseUUID(strings.TrimSpace(candidateManagerID))
		if err != nil {
			return nil, &org.ValidationError{Field: "reports_to_id", Message: "invalid uuid"}
		}
	}
	snap, err := loadHierarchyLookupTx(ctx, s.q, deptUUID, mgrUUID)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	return snap, nil
}

func loadHierarchyLookupTx(ctx context.Context, q storeQueries, deptUUID, candidateMgrUUID pgtype.UUID) (DepartmentHierarchySnapshot, error) {
	rows, err := q.ListUserRefsByDepartment(ctx, deptUUID)
	if err != nil {
		return DepartmentHierarchySnapshot{}, err
	}
	users := make(map[string]org.UserRef, len(rows)+1)
	for _, r := range rows {
		var reportsTo string
		if r.ReportsToID.Valid {
			reportsTo = r.ReportsToID.String()
		}
		idStr := r.ID.String()
		users[idStr] = org.UserRef{
			ID:           idStr,
			DepartmentID: r.DepartmentID.String(),
			Tier:         org.Tier(r.DepartmentTier),
			IsActive:     r.IsActive,
			ReportsToID:  reportsTo,
		}
	}
	if candidateMgrUUID.Valid {
		mgrIDStr := candidateMgrUUID.String()
		if _, alreadyLoaded := users[mgrIDStr]; !alreadyLoaded {
			mgrRow, err := q.GetUserRefByID(ctx, candidateMgrUUID)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return DepartmentHierarchySnapshot{}, err
			}
			if err == nil {
				var reportsTo string
				if mgrRow.ReportsToID.Valid {
					reportsTo = mgrRow.ReportsToID.String()
				}
				users[mgrIDStr] = org.UserRef{
					ID:           mgrIDStr,
					DepartmentID: mgrRow.DepartmentID.String(),
					Tier:         org.Tier(mgrRow.DepartmentTier),
					IsActive:     mgrRow.IsActive,
					ReportsToID:  reportsTo,
				}
			}
		}
	}
	return DepartmentHierarchySnapshot{users: users}, nil
}

// ListActiveDepartments returns active departments ordered by code.
func (s *OrgStore) ListActiveDepartments(ctx context.Context) ([]DepartmentSummaryRecord, error) {
	rows, err := s.q.ListActiveDepartments(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	out := make([]DepartmentSummaryRecord, 0, len(rows))
	for _, d := range rows {
		out = append(out, DepartmentSummaryRecord{
			ID:     d.ID.String(),
			Code:   d.Code,
			NameJA: d.NameJa,
			NameEN: d.NameEn,
		})
	}
	return out, nil
}

// ListAdminDepartments returns all departments with member counts and active department heads without N+1 queries.
func (s *OrgStore) ListAdminDepartments(ctx context.Context) ([]AdminDepartmentRecord, error) {
	depts, err := s.q.ListAllDepartments(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	countRows, err := s.q.CountUsersGroupByDepartment(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	headRows, err := s.q.ListActiveDepartmentHeads(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}

	countsByDept := make(map[pgtype.UUID]int, len(countRows))
	for _, r := range countRows {
		countsByDept[r.DepartmentID] = int(r.MemberCount)
	}
	headsByDept := make(map[pgtype.UUID][]UserDirectoryRecord)
	for _, h := range headRows {
		headsByDept[h.DepartmentID] = append(headsByDept[h.DepartmentID], UserDirectoryRecord{
			ID:            h.ID.String(),
			DisplayNameJA: h.DisplayNameJa,
			DisplayNameEN: h.DisplayNameEn,
			DepartmentID:  h.DepartmentID.String(),
			Tier:          org.Tier(h.DepartmentTier),
		})
	}

	out := make([]AdminDepartmentRecord, 0, len(depts))
	for _, d := range depts {
		heads := headsByDept[d.ID]
		if heads == nil {
			heads = []UserDirectoryRecord{}
		}
		out = append(out, toAdminDepartmentRecord(d, countsByDept[d.ID], heads))
	}
	return out, nil
}

// ListAdminDepartmentsPage returns a paginated, search-filtered, deterministically sorted slice of departments and the total matching count.
func (s *OrgStore) ListAdminDepartmentsPage(ctx context.Context, params org.ListParams) ([]AdminDepartmentRecord, int, error) {
	var searchPat pgtype.Text
	if pat := org.ILIKEPattern(params.Search); pat != nil {
		searchPat = pgtype.Text{String: *pat, Valid: true}
	}
	total, err := s.q.CountAdminDepartments(ctx, searchPat)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	if total == 0 {
		return []AdminDepartmentRecord{}, 0, nil
	}
	depts, err := s.q.ListAdminDepartmentsPage(ctx, dbgen.ListAdminDepartmentsPageParams{
		SearchPattern: searchPat,
		SortBy:        params.Sort,
		PageLimit:     int32(params.Limit),  //nolint:gosec // G115: ParseListParams bounds Limit to 1..100.
		PageOffset:    int32(params.Offset), //nolint:gosec // G115: ParseListParams bounds Offset >= 0.
	})
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	if len(depts) == 0 {
		return []AdminDepartmentRecord{}, int(total), nil
	}
	countRows, err := s.q.CountUsersGroupByDepartment(ctx)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	headRows, err := s.q.ListActiveDepartmentHeads(ctx)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	countsByDept := make(map[pgtype.UUID]int, len(countRows))
	for _, r := range countRows {
		countsByDept[r.DepartmentID] = int(r.MemberCount)
	}
	headsByDept := make(map[pgtype.UUID][]UserDirectoryRecord)
	for _, h := range headRows {
		headsByDept[h.DepartmentID] = append(headsByDept[h.DepartmentID], UserDirectoryRecord{
			ID:            h.ID.String(),
			DisplayNameJA: h.DisplayNameJa,
			DisplayNameEN: h.DisplayNameEn,
			DepartmentID:  h.DepartmentID.String(),
			Tier:          org.Tier(h.DepartmentTier),
		})
	}
	out := make([]AdminDepartmentRecord, 0, len(depts))
	for _, d := range depts {
		heads := headsByDept[d.ID]
		if heads == nil {
			heads = []UserDirectoryRecord{}
		}
		out = append(out, toAdminDepartmentRecord(d, countsByDept[d.ID], heads))
	}
	return out, int(total), nil
}

// GetAdminDepartment returns a single department's admin detail view.
func (s *OrgStore) GetAdminDepartment(ctx context.Context, departmentID string) (AdminDepartmentRecord, error) {
	deptUUID, err := ParseUUID(departmentID)
	if err != nil {
		return AdminDepartmentRecord{}, ErrNotFound
	}
	return loadAdminDepartmentTx(ctx, s.q, deptUUID)
}

// CreateDepartment validates primary leaders, creates a department, and logs admin.department_created atomically.
func (s *OrgStore) CreateDepartment(ctx context.Context, in CreateDepartmentInput) (AdminDepartmentRecord, error) {
	code := strings.TrimSpace(in.Code)
	nameJA := strings.TrimSpace(in.NameJA)
	nameEN := strings.TrimSpace(in.NameEN)
	if code == "" {
		return AdminDepartmentRecord{}, &org.ValidationError{Field: "code", Message: "code is required"}
	}
	if nameJA == "" {
		return AdminDepartmentRecord{}, &org.ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if nameEN == "" {
		return AdminDepartmentRecord{}, &org.ValidationError{Field: "name_en", Message: "name_en is required"}
	}

	chiefUUID, err := parseOptionalPtrUUID(in.PrimarySectionChiefID, "primary_section_chief_id")
	if err != nil {
		return AdminDepartmentRecord{}, err
	}
	headUUID, err := parseOptionalPtrUUID(in.PrimaryDepartmentHeadID, "primary_department_head_id")
	if err != nil {
		return AdminDepartmentRecord{}, err
	}

	deptUUID, err := NewUUID()
	if err != nil {
		return AdminDepartmentRecord{}, err
	}

	var out AdminDepartmentRecord
	err = s.withTx(ctx, func(q storeQueries) error {
		if err := validateDepartmentLeadersTx(ctx, q, deptUUID, chiefUUID, headUUID); err != nil {
			return err
		}
		created, err := q.CreateDepartment(ctx, dbgen.CreateDepartmentParams{
			ID:                      deptUUID,
			Code:                    code,
			NameJa:                  nameJA,
			NameEn:                  nameEN,
			PrimarySectionChiefID:   chiefUUID,
			PrimaryDepartmentHeadID: headUUID,
			IsActive:                in.IsActive,
		})
		if err != nil {
			return err
		}
		out = toAdminDepartmentRecord(created, 0, []UserDirectoryRecord{})

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      in.ActorID,
			DepartmentID: out.ID,
			EventType:    "admin.department_created",
			EntityType:   "department",
			EntityID:     out.ID,
			Metadata: map[string]any{
				"code":      out.Code,
				"is_active": out.IsActive,
			},
		})
	})
	if err != nil {
		return AdminDepartmentRecord{}, translateConstraintError(err, false)
	}
	return out, nil
}

// UpdateDepartment validates primary leaders, updates a department, and logs admin.department_updated atomically.
func (s *OrgStore) UpdateDepartment(ctx context.Context, in UpdateDepartmentInput) (AdminDepartmentRecord, error) {
	deptUUID, err := ParseUUID(in.ID)
	if err != nil {
		return AdminDepartmentRecord{}, ErrNotFound
	}
	nameJA := strings.TrimSpace(in.NameJA)
	nameEN := strings.TrimSpace(in.NameEN)
	if nameJA == "" {
		return AdminDepartmentRecord{}, &org.ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if nameEN == "" {
		return AdminDepartmentRecord{}, &org.ValidationError{Field: "name_en", Message: "name_en is required"}
	}

	chiefUUID, err := parseOptionalPtrUUID(in.PrimarySectionChiefID, "primary_section_chief_id")
	if err != nil {
		return AdminDepartmentRecord{}, err
	}
	headUUID, err := parseOptionalPtrUUID(in.PrimaryDepartmentHeadID, "primary_department_head_id")
	if err != nil {
		return AdminDepartmentRecord{}, err
	}

	var out AdminDepartmentRecord
	err = s.withTx(ctx, func(q storeQueries) error {
		if _, err := q.GetDepartmentByID(ctx, deptUUID); err != nil {
			return err
		}
		if err := validateDepartmentLeadersTx(ctx, q, deptUUID, chiefUUID, headUUID); err != nil {
			return err
		}
		if _, err := q.UpdateDepartment(ctx, dbgen.UpdateDepartmentParams{
			ID:                      deptUUID,
			NameJa:                  nameJA,
			NameEn:                  nameEN,
			PrimarySectionChiefID:   chiefUUID,
			PrimaryDepartmentHeadID: headUUID,
			IsActive:                in.IsActive,
		}); err != nil {
			return err
		}
		detail, err := loadAdminDepartmentTx(ctx, q, deptUUID)
		if err != nil {
			return err
		}
		out = detail

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      in.ActorID,
			DepartmentID: out.ID,
			EventType:    "admin.department_updated",
			EntityType:   "department",
			EntityID:     out.ID,
			Metadata: map[string]any{
				"is_active":                  out.IsActive,
				"primary_section_chief_id":   out.PrimarySectionChiefID,
				"primary_department_head_id": out.PrimaryDepartmentHeadID,
			},
		})
	})
	if err != nil {
		return AdminDepartmentRecord{}, translateConstraintError(err, false)
	}
	return out, nil
}

// DeleteDepartment verifies zero assigned members, deletes departmentID, and logs admin.department_deleted atomically.
func (s *OrgStore) DeleteDepartment(ctx context.Context, departmentID, actorID string) error {
	deptUUID, err := ParseUUID(departmentID)
	if err != nil {
		return ErrNotFound
	}
	err = s.withTx(ctx, func(q storeQueries) error {
		dept, err := q.GetDepartmentByID(ctx, deptUUID)
		if err != nil {
			return err
		}
		memberCount, err := q.CountUsersInDepartment(ctx, deptUUID)
		if err != nil {
			return err
		}
		if err := org.ValidateDeleteDepartment(memberCount); err != nil {
			return err
		}
		affected, err := q.DeleteDepartment(ctx, deptUUID)
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: departmentID,
			EventType:    "admin.department_deleted",
			EntityType:   "department",
			EntityID:     departmentID,
			Metadata: map[string]any{
				"code": dept.Code,
			},
		})
	})
	return translateConstraintError(err, true)
}

func validateDepartmentLeadersTx(ctx context.Context, q storeQueries, deptUUID, chiefUUID, headUUID pgtype.UUID) error {
	deptIDStr := deptUUID.String()
	if chiefUUID.Valid {
		leaderRow, err := q.GetUserRefByID(ctx, chiefUUID)
		if errors.Is(err, pgx.ErrNoRows) {
			return org.ErrInvalidPrimaryLeader
		}
		if err != nil {
			return err
		}
		if err := org.ValidatePrimaryLeader(deptIDStr, org.TierManager, org.UserRef{
			ID:           leaderRow.ID.String(),
			DepartmentID: leaderRow.DepartmentID.String(),
			Tier:         org.Tier(leaderRow.DepartmentTier),
			IsActive:     leaderRow.IsActive,
		}); err != nil {
			return err
		}
	}
	if headUUID.Valid {
		leaderRow, err := q.GetUserRefByID(ctx, headUUID)
		if errors.Is(err, pgx.ErrNoRows) {
			return org.ErrInvalidPrimaryLeader
		}
		if err != nil {
			return err
		}
		if err := org.ValidatePrimaryLeader(deptIDStr, org.TierDepartmentHead, org.UserRef{
			ID:           leaderRow.ID.String(),
			DepartmentID: leaderRow.DepartmentID.String(),
			Tier:         org.Tier(leaderRow.DepartmentTier),
			IsActive:     leaderRow.IsActive,
		}); err != nil {
			return err
		}
	}
	return nil
}

func loadAdminDepartmentTx(ctx context.Context, q storeQueries, deptUUID pgtype.UUID) (AdminDepartmentRecord, error) {
	dept, err := q.GetDepartmentByID(ctx, deptUUID)
	if err != nil {
		return AdminDepartmentRecord{}, translateConstraintError(err, false)
	}
	memberCount, err := q.CountUsersInDepartment(ctx, deptUUID)
	if err != nil {
		return AdminDepartmentRecord{}, translateConstraintError(err, false)
	}
	headRows, err := q.ListUsersByDepartmentAndTier(ctx, dbgen.ListUsersByDepartmentAndTierParams{
		DepartmentID:   deptUUID,
		DepartmentTier: string(org.TierDepartmentHead),
	})
	if err != nil {
		return AdminDepartmentRecord{}, translateConstraintError(err, false)
	}
	heads := make([]UserDirectoryRecord, 0, len(headRows))
	for _, h := range headRows {
		heads = append(heads, UserDirectoryRecord{
			ID:            h.ID.String(),
			DisplayNameJA: h.DisplayNameJa,
			DisplayNameEN: h.DisplayNameEn,
			DepartmentID:  h.DepartmentID.String(),
			Tier:          org.Tier(h.DepartmentTier),
		})
	}
	return toAdminDepartmentRecord(dept, int(memberCount), heads), nil
}
func toAdminDepartmentRecord(d dbgen.Department, memberCount int, heads []UserDirectoryRecord) AdminDepartmentRecord {
	return AdminDepartmentRecord{
		ID:                      d.ID.String(),
		Code:                    d.Code,
		NameJA:                  d.NameJa,
		NameEN:                  d.NameEn,
		PrimarySectionChiefID:   uuidStringPtr(d.PrimarySectionChiefID),
		PrimaryDepartmentHeadID: uuidStringPtr(d.PrimaryDepartmentHeadID),
		IsActive:                d.IsActive,
		MemberCount:             memberCount,
		DepartmentHeads:         heads,
		CreatedAt:               d.CreatedAt.Time,
		UpdatedAt:               d.UpdatedAt.Time,
	}
}
