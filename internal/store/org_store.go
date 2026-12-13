package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// TierLabelsMetaKey is the system_meta primary key storing JSON-encoded admin tier-label overrides.
const TierLabelsMetaKey = "org.tier_labels"

// DepartmentSummaryRecord mirrors OpenAPI DepartmentSummary for active department lists.
type DepartmentSummaryRecord struct {
	ID     string
	Code   string
	NameJA string
	NameEN string
}

// UserDirectoryRecord mirrors OpenAPI UserDirectoryItem for safe user pickers and department head lists.
type UserDirectoryRecord struct {
	ID            string
	DisplayNameJA string
	DisplayNameEN string
	DepartmentID  string
	Tier          org.Tier
}

// AdminDepartmentRecord mirrors OpenAPI AdminDepartmentDetail including member count and department heads.
type AdminDepartmentRecord struct {
	ID                      string
	Code                    string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	MemberCount             int
	DepartmentHeads         []UserDirectoryRecord
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// CreateDepartmentInput defines fields for creating a department.
type CreateDepartmentInput struct {
	Code                    string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	ActorID                 string
}

// UpdateDepartmentInput defines fields for updating an existing department.
type UpdateDepartmentInput struct {
	ID                      string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	ActorID                 string
}

// UserFilter specifies optional filters for ListAdminUsers.
type UserFilter struct {
	DepartmentID *string
	Tier         *org.Tier
	RoleCode     *string
	IsActive     *bool
}

// AdminUserRecord mirrors OpenAPI AdminUserDetail.
type AdminUserRecord struct {
	ID                string
	Email             string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              org.Tier
	ReportsToID       *string
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	Roles             []string
	PasskeyCount      int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CreateUserInput defines fields for creating a user and assigning initial RBAC roles.
type CreateUserInput struct {
	Email             string
	PasswordHash      string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              org.Tier
	ReportsToID       *string
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	RoleIDs           []string
	ActorID           string
}

// UpdateUserInput defines fields for updating a user (deactivating revokes active sessions atomically).
type UpdateUserInput struct {
	ID                string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              org.Tier
	ReportsToID       *string
	IsFinanceApprover bool
	IsActive          bool
	ActorID           string
}

// PermissionRecord mirrors OpenAPI PermissionItem.
type PermissionRecord struct {
	Code          org.Permission
	DescriptionJA string
	DescriptionEN string
}

// RoleRecord mirrors OpenAPI RoleDetail.
type RoleRecord struct {
	ID            string
	Code          string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	IsSystem      bool
	Permissions   []org.Permission
	UserCount     int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// CreateRoleInput defines fields for creating a custom RBAC role.
type CreateRoleInput struct {
	Code          string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	Permissions   []org.Permission
	ActorID       string
}

// UpdateRoleInput defines fields for updating an RBAC role's metadata and permission mappings.
type UpdateRoleInput struct {
	ID            string
	NewCode       string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	Permissions   []org.Permission
	ActorID       string
}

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

type tierLabelJSON struct {
	JA string `json:"ja,omitempty"`
	EN string `json:"en,omitempty"`
}

type builtInRoleSeed struct {
	code          string
	nameJA        string
	nameEN        string
	descriptionJA string
	descriptionEN string
	permissions   []org.Permission
}

var permissionCatalogDescriptions = map[org.Permission]struct {
	ja string
	en string
}{
	org.PermAdminDashboard:                     {ja: "システム運用ダッシュボードの閲覧", en: "View operational system manager dashboard"},
	org.PermAdminDocs:                          {ja: "設計ドキュメント・図表ビューアの閲覧", en: "View embedded bilingual architecture, schema, and screen design docs"},
	org.PermAuditRead:                          {ja: "監査証跡の閲覧およびCSV出力", en: "Inspect audit trail events and export audit CSV"},
	org.PermCatalogManage:                      {ja: "申請種別および承認ルート定義の管理", en: "Manage request types and approval workflow chains"},
	org.PermDelegationsManageAny:               {ja: "全ユーザーの緊急代理承認設定の管理", en: "Create or revoke emergency proxy delegations for any user"},
	org.PermDelegationsManageOwn:               {ja: "自身の代理承認設定の管理", en: "Manage own leave/proxy approval delegations"},
	org.PermDepartmentsManage:                  {ja: "部門および部門責任者構成の管理", en: "Manage departments, leadership assignments, and tier labels"},
	org.PermJobsTrigger:                        {ja: "滞留リマインダー等の運用ジョブ手動実行", en: "Trigger operational background jobs such as stale-step reminders"},
	org.PermRBACManage:                         {ja: "ロール・権限およびユーザー権限割当の管理", en: "Manage RBAC roles, permissions, and user role assignments"},
	org.PermRequestsCreate:                     {ja: "稟議申請の下書き作成・提出・取り下げ", en: "Create drafts, submit, resubmit, and withdraw own requests"},
	org.PermRequestsReadAllSubmitted:           {ja: "提出済み全稟議申請の横断閲覧（監査用・読み取り専用）", en: "Read all non-draft requests across departments for audit"},
	org.PermRequestsReadDepartmentSubordinates: {ja: "自部門配下メンバーの提出済み稟議申請の閲覧", en: "Read submitted requests of lower-tier users in own department"},
	org.PermRequestsReadOwn:                    {ja: "自身が作成した稟議申請の閲覧", en: "Read own requests across all statuses"},
	org.PermStepsActAssigned:                   {ja: "割当または代理承認ステップの承認・差し戻し・却下", en: "Approve, return, or reject assigned or delegated workflow steps"},
	org.PermUsersManage:                        {ja: "ユーザーアカウントおよびセッションの管理", en: "Create, update, deactivate users and revoke user sessions"},
	org.PermUsersManage2FA:                     {ja: "ユーザーのパスキー・二要素認証リカバリ管理", en: "Reset user passkeys for account recovery"},
}

var builtInSystemRoles = []builtInRoleSeed{
	{
		code:          "applicant",
		nameJA:        "申請者",
		nameEN:        "Applicant",
		descriptionJA: "稟議申請の作成・提出および自身の申請状況を確認する基本ロール",
		descriptionEN: "Standard role for creating, submitting, and tracking own requests",
		permissions: []org.Permission{
			org.PermRequestsCreate,
			org.PermRequestsReadOwn,
		},
	},
	{
		code:          "approver",
		nameJA:        "承認者",
		nameEN:        "Approver",
		descriptionJA: "割当ステップの承認判断、自身の代理承認設定、自部門配下の申請閲覧を行うロール",
		descriptionEN: "Role for acting on assigned approval steps, managing own delegations, and viewing department subordinate requests",
		permissions: []org.Permission{
			org.PermStepsActAssigned,
			org.PermDelegationsManageOwn,
			org.PermRequestsReadDepartmentSubordinates,
		},
	},
	{
		code:          "workflow_admin",
		nameJA:        "ワークフロー管理者",
		nameEN:        "Workflow Administrator",
		descriptionJA: "申請種別・承認ルートおよび部門構成を管理する運用ロール",
		descriptionEN: "Operational role for managing request types, approval chains, and departments",
		permissions: []org.Permission{
			org.PermCatalogManage,
			org.PermDepartmentsManage,
		},
	},
	{
		code:          "auditor",
		nameJA:        "内部監査人",
		nameEN:        "Internal Auditor",
		descriptionJA: "提出済み全申請および監査証跡を読み取り専用で横断監査するロール",
		descriptionEN: "Strictly read-only role for inspecting all submitted requests across departments and exporting audit trails",
		permissions: []org.Permission{
			org.PermAuditRead,
			org.PermRequestsReadAllSubmitted,
		},
	},
	{
		code:          "admin",
		nameJA:        "システム管理者",
		nameEN:        "System Administrator",
		descriptionJA: "システム運用ダッシュボード、ユーザー・2FA・RBAC・部門・申請種別・監査を統括する管理者ロール",
		descriptionEN: "Full administrative role governing operational dashboard, users, 2FA recovery, RBAC, departments, catalog, and audit",
		permissions: []org.Permission{
			org.PermAdminDashboard,
			org.PermAdminDocs,
			org.PermUsersManage,
			org.PermUsersManage2FA,
			org.PermRBACManage,
			org.PermCatalogManage,
			org.PermDepartmentsManage,
			org.PermDelegationsManageAny,
			org.PermJobsTrigger,
			org.PermAuditRead,
		},
	},
}

// OrgStore persists departments, users, tier-label overrides, and managed RBAC roles/permissions.
type OrgStore struct {
	q      unit2Queries
	withTx unit2TxFunc
}

// NewOrgStore constructs an OrgStore backed by Store.
func NewOrgStore(st *Store) *OrgStore {
	var q unit2Queries
	if st != nil {
		q = st.q
	}
	return &OrgStore{
		q:      q,
		withTx: makePoolTxFunc(st),
	}
}

func newOrgStoreWithQueries(q unit2Queries, txFn unit2TxFunc) *OrgStore {
	return &OrgStore{
		q:      q,
		withTx: txFn,
	}
}

// SeedRBAC idempotently seeds the 16 closed permissions and 5 built-in system roles without overwriting custom roles or admin edits.
func (s *OrgStore) SeedRBAC(ctx context.Context) error {
	err := s.withTx(ctx, func(q unit2Queries) error {
		for _, code := range org.AllPermissions() {
			desc, ok := permissionCatalogDescriptions[code]
			if !ok {
				return fmt.Errorf("missing bilingual seed description for permission %q", code)
			}
			if _, err := q.UpsertPermission(ctx, dbgen.UpsertPermissionParams{
				Code:          string(code),
				DescriptionJa: desc.ja,
				DescriptionEn: desc.en,
			}); err != nil {
				return fmt.Errorf("seed permission %s: %w", code, err)
			}
		}

		for _, seed := range builtInSystemRoles {
			_, err := q.GetRoleByCode(ctx, seed.code)
			if err == nil {
				// Role already exists: preserve its UUID, display names, descriptions, and admin permission edits.
				continue
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("lookup system role %s: %w", seed.code, err)
			}

			roleID, err := NewUUID()
			if err != nil {
				return err
			}
			created, err := q.CreateRole(ctx, dbgen.CreateRoleParams{
				ID:            roleID,
				Code:          seed.code,
				NameJa:        seed.nameJA,
				NameEn:        seed.nameEN,
				DescriptionJa: seed.descriptionJA,
				DescriptionEn: seed.descriptionEN,
				IsSystem:      true,
			})
			if err != nil {
				return fmt.Errorf("create system role %s: %w", seed.code, err)
			}
			for _, perm := range seed.permissions {
				if err := q.AddRolePermission(ctx, dbgen.AddRolePermissionParams{
					RoleID:         created.ID,
					PermissionCode: string(perm),
				}); err != nil {
					return fmt.Errorf("grant %s to %s: %w", perm, seed.code, err)
				}
			}
		}
		return nil
	})
	return translateUnit2Error(err, false)
}

// GetTierLabelOverrides reads stored admin tier-label overrides from system_meta (empty map when unset).
func (s *OrgStore) GetTierLabelOverrides(ctx context.Context) (map[org.Tier]org.TierLabel, error) {
	raw, err := s.q.GetSystemMetaValue(ctx, TierLabelsMetaKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return map[org.Tier]org.TierLabel{}, nil
	}
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}

	var decoded map[string]tierLabelJSON
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return nil, fmt.Errorf("decode system_meta %s: %w", TierLabelsMetaKey, err)
	}
	out := make(map[org.Tier]org.TierLabel, len(decoded))
	for k, v := range decoded {
		tier := org.Tier(k)
		if !tier.Valid() {
			continue
		}
		out[tier] = org.TierLabel{JA: v.JA, EN: v.EN}
	}
	return out, nil
}

// GetResolvedTierLabels loads stored overrides from system_meta and merges them onto org.DefaultTierLabels.
func (s *OrgStore) GetResolvedTierLabels(ctx context.Context) (map[org.Tier]org.TierLabel, error) {
	overrides, err := s.GetTierLabelOverrides(ctx)
	if err != nil {
		return nil, err
	}
	return org.ResolveTierLabels(overrides), nil
}

// SaveTierLabelOverrides validates and persists admin tier-label overrides in system_meta and logs admin.tier_labels_updated.
func (s *OrgStore) SaveTierLabelOverrides(
	ctx context.Context,
	overrides map[org.Tier]org.TierLabel,
	actorID string,
) (map[org.Tier]org.TierLabel, error) {
	payload := make(map[string]tierLabelJSON, len(overrides))
	for tier, lbl := range overrides {
		if !tier.Valid() {
			return nil, &org.ValidationError{
				Field:   "tier_labels",
				Message: fmt.Sprintf("unknown department tier %q", tier),
			}
		}
		ja := strings.TrimSpace(lbl.JA)
		en := strings.TrimSpace(lbl.EN)
		if ja == "" && en == "" {
			continue
		}
		payload[string(tier)] = tierLabelJSON{JA: ja, EN: en}
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode tier labels: %w", err)
	}

	err = s.withTx(ctx, func(q unit2Queries) error {
		if len(payload) == 0 {
			if _, err := q.DeleteSystemMetaValue(ctx, TierLabelsMetaKey); err != nil {
				return err
			}
		} else {
			if _, err := q.UpsertSystemMetaValue(ctx, dbgen.UpsertSystemMetaValueParams{
				Key:   TierLabelsMetaKey,
				Value: string(encoded),
			}); err != nil {
				return err
			}
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "admin.tier_labels_updated",
			EntityType: "system_config",
			EntityID:   SystemConfigEntityID,
			Metadata: map[string]any{
				"overrides": payload,
			},
		})
	})
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	return org.ResolveTierLabels(overrides), nil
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
		return nil, translateUnit2Error(err, false)
	}
	return snap, nil
}

func loadHierarchyLookupTx(ctx context.Context, q unit2Queries, deptUUID, candidateMgrUUID pgtype.UUID) (DepartmentHierarchySnapshot, error) {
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
		return nil, translateUnit2Error(err, false)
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
		return nil, translateUnit2Error(err, false)
	}
	countRows, err := s.q.CountUsersGroupByDepartment(ctx)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	headRows, err := s.q.ListActiveDepartmentHeads(ctx)
	if err != nil {
		return nil, translateUnit2Error(err, false)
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
	err = s.withTx(ctx, func(q unit2Queries) error {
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
		return AdminDepartmentRecord{}, translateUnit2Error(err, false)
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
	err = s.withTx(ctx, func(q unit2Queries) error {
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
		return AdminDepartmentRecord{}, translateUnit2Error(err, false)
	}
	return out, nil
}

// DeleteDepartment verifies zero assigned members, deletes departmentID, and logs admin.department_deleted atomically.
func (s *OrgStore) DeleteDepartment(ctx context.Context, departmentID, actorID string) error {
	deptUUID, err := ParseUUID(departmentID)
	if err != nil {
		return ErrNotFound
	}
	err = s.withTx(ctx, func(q unit2Queries) error {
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
	return translateUnit2Error(err, true)
}

// ListUserDirectory returns active users for safe directory pickers.
func (s *OrgStore) ListUserDirectory(ctx context.Context) ([]UserDirectoryRecord, error) {
	rows, err := s.q.ListUsersDirectory(ctx)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	out := make([]UserDirectoryRecord, 0, len(rows))
	for _, r := range rows {
		out = append(out, UserDirectoryRecord{
			ID:            r.ID.String(),
			DisplayNameJA: r.DisplayNameJa,
			DisplayNameEN: r.DisplayNameEn,
			DepartmentID:  r.DepartmentID.String(),
			Tier:          org.Tier(r.DepartmentTier),
		})
	}
	return out, nil
}

// ListAdminUsers returns filtered admin user records with role codes and passkey counts without N+1 queries.
func (s *OrgStore) ListAdminUsers(ctx context.Context, filter UserFilter) ([]AdminUserRecord, error) {
	var params dbgen.ListUsersFilteredParams
	if filter.DepartmentID != nil && strings.TrimSpace(*filter.DepartmentID) != "" {
		deptUUID, err := ParseUUID(strings.TrimSpace(*filter.DepartmentID))
		if err != nil {
			return nil, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
		}
		params.DepartmentID = deptUUID
	}
	if filter.Tier != nil {
		if !filter.Tier.Valid() {
			return nil, org.ErrInvalidTier
		}
		params.DepartmentTier = pgtype.Text{String: string(*filter.Tier), Valid: true}
	}
	if filter.IsActive != nil {
		params.IsActive = pgtype.Bool{Bool: *filter.IsActive, Valid: true}
	}
	if filter.RoleCode != nil && strings.TrimSpace(*filter.RoleCode) != "" {
		params.RoleCode = pgtype.Text{String: strings.TrimSpace(*filter.RoleCode), Valid: true}
	}

	rows, err := s.q.ListUsersFiltered(ctx, params)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	if len(rows) == 0 {
		return []AdminUserRecord{}, nil
	}

	userIDs := make([]pgtype.UUID, 0, len(rows))
	for _, r := range rows {
		userIDs = append(userIDs, r.ID)
	}
	rolePairs, err := s.q.ListRoleCodesByUsers(ctx, userIDs)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	passkeyRows, err := s.q.CountWebAuthnCredentialsByUsers(ctx, userIDs)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}

	rolesByUser := make(map[pgtype.UUID][]string, len(rows))
	for _, rp := range rolePairs {
		rolesByUser[rp.UserID] = append(rolesByUser[rp.UserID], rp.Code)
	}
	passkeysByUser := make(map[pgtype.UUID]int, len(passkeyRows))
	for _, pk := range passkeyRows {
		passkeysByUser[pk.UserID] = int(pk.PasskeyCount)
	}

	out := make([]AdminUserRecord, 0, len(rows))
	for _, r := range rows {
		roles := rolesByUser[r.ID]
		if roles == nil {
			roles = []string{}
		}
		out = append(out, AdminUserRecord{
			ID:                r.ID.String(),
			Email:             r.Email,
			DisplayNameJA:     r.DisplayNameJa,
			DisplayNameEN:     r.DisplayNameEn,
			DepartmentID:      r.DepartmentID.String(),
			Tier:              org.Tier(r.DepartmentTier),
			ReportsToID:       uuidStringPtr(r.ReportsToID),
			IsFinanceApprover: r.IsFinanceApprover,
			Locale:            r.Locale,
			IsActive:          r.IsActive,
			Roles:             roles,
			PasskeyCount:      passkeysByUser[r.ID],
			CreatedAt:         r.CreatedAt.Time,
			UpdatedAt:         r.UpdatedAt.Time,
		})
	}
	return out, nil
}

// GetAdminUser returns a single user's admin detail record.
func (s *OrgStore) GetAdminUser(ctx context.Context, userID string) (AdminUserRecord, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return AdminUserRecord{}, ErrNotFound
	}
	return loadAdminUserTx(ctx, s.q, uid)
}

// CreateUser validates department + upward hierarchy, inserts the user, assigns initial roles, and logs admin.user_created atomically.
func (s *OrgStore) CreateUser(ctx context.Context, in CreateUserInput) (AdminUserRecord, error) {
	email := strings.TrimSpace(in.Email)
	nameJA := strings.TrimSpace(in.DisplayNameJA)
	nameEN := strings.TrimSpace(in.DisplayNameEN)
	if email == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "email", Message: "email is required"}
	}
	if strings.TrimSpace(in.PasswordHash) == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "password", Message: "password hash is required"}
	}
	if nameJA == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_ja", Message: "display_name_ja is required"}
	}
	if nameEN == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_en", Message: "display_name_en is required"}
	}
	if !in.Tier.Valid() {
		return AdminUserRecord{}, org.ErrInvalidTier
	}
	locale := in.Locale
	if locale == "" {
		locale = LocaleJA
	}
	if !isValidLocale(locale) {
		return AdminUserRecord{}, &org.ValidationError{Field: "locale", Message: "must be ja or en"}
	}

	deptUUID, err := ParseUUID(strings.TrimSpace(in.DepartmentID))
	if err != nil {
		return AdminUserRecord{}, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
	}
	reportsToUUID, err := parseOptionalPtrUUID(in.ReportsToID, "reports_to_id")
	if err != nil {
		return AdminUserRecord{}, err
	}
	roleUUIDs, err := parseRoleIDList(in.RoleIDs)
	if err != nil {
		return AdminUserRecord{}, err
	}
	assignedByUUID, err := parseOptionalPGUUID(in.ActorID)
	if err != nil {
		return AdminUserRecord{}, &org.ValidationError{Field: "actor_id", Message: "invalid uuid"}
	}

	userUUID, err := NewUUID()
	if err != nil {
		return AdminUserRecord{}, err
	}

	var out AdminUserRecord
	err = s.withTx(ctx, func(q unit2Queries) error {
		if _, err := q.GetDepartmentByID(ctx, deptUUID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidReference
			}
			return err
		}

		lookup, err := loadHierarchyLookupTx(ctx, q, deptUUID, reportsToUUID)
		if err != nil {
			return err
		}
		var reportsToStr string
		if reportsToUUID.Valid {
			reportsToStr = reportsToUUID.String()
		}
		if err := org.ValidateReportsTo(org.UserRef{
			ID:           userUUID.String(),
			DepartmentID: deptUUID.String(),
			Tier:         in.Tier,
			IsActive:     in.IsActive,
			ReportsToID:  reportsToStr,
		}, lookup); err != nil {
			return err
		}

		if _, err := q.CreateUser(ctx, dbgen.CreateUserParams{
			ID:                userUUID,
			Email:             email,
			PasswordHash:      in.PasswordHash,
			DisplayNameJa:     nameJA,
			DisplayNameEn:     nameEN,
			DepartmentID:      deptUUID,
			DepartmentTier:    string(in.Tier),
			ReportsToID:       reportsToUUID,
			IsFinanceApprover: in.IsFinanceApprover,
			Locale:            locale,
			IsActive:          in.IsActive,
		}); err != nil {
			return err
		}

		for _, rid := range roleUUIDs {
			if _, err := q.GetRoleByID(ctx, rid); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrInvalidReference
				}
				return err
			}
			if err := q.AssignUserRole(ctx, dbgen.AssignUserRoleParams{
				UserID:     userUUID,
				RoleID:     rid,
				AssignedBy: assignedByUUID,
			}); err != nil {
				return err
			}
		}

		detail, err := loadAdminUserTx(ctx, q, userUUID)
		if err != nil {
			return err
		}
		out = detail

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      in.ActorID,
			DepartmentID: out.DepartmentID,
			EventType:    "admin.user_created",
			EntityType:   "user",
			EntityID:     out.ID,
			Metadata: map[string]any{
				"department_tier":     string(out.Tier),
				"is_finance_approver": out.IsFinanceApprover,
				"is_active":           out.IsActive,
				"roles":               out.Roles,
			},
		})
	})
	if err != nil {
		return AdminUserRecord{}, translateUnit2Error(err, false)
	}
	return out, nil
}

// UpdateUser validates hierarchy + last-active-admin protection, updates the user, revokes sessions if deactivated, and logs admin.user_updated atomically.
func (s *OrgStore) UpdateUser(ctx context.Context, in UpdateUserInput) (AdminUserRecord, error) {
	userUUID, err := ParseUUID(in.ID)
	if err != nil {
		return AdminUserRecord{}, ErrNotFound
	}
	nameJA := strings.TrimSpace(in.DisplayNameJA)
	nameEN := strings.TrimSpace(in.DisplayNameEN)
	if nameJA == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_ja", Message: "display_name_ja is required"}
	}
	if nameEN == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_en", Message: "display_name_en is required"}
	}
	if !in.Tier.Valid() {
		return AdminUserRecord{}, org.ErrInvalidTier
	}
	deptUUID, err := ParseUUID(strings.TrimSpace(in.DepartmentID))
	if err != nil {
		return AdminUserRecord{}, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
	}
	reportsToUUID, err := parseOptionalPtrUUID(in.ReportsToID, "reports_to_id")
	if err != nil {
		return AdminUserRecord{}, err
	}

	var out AdminUserRecord
	err = s.withTx(ctx, func(q unit2Queries) error {
		existing, err := q.GetUserByID(ctx, userUUID)
		if err != nil {
			return err
		}
		if _, err := q.GetDepartmentByID(ctx, deptUUID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidReference
			}
			return err
		}

		lookup, err := loadHierarchyLookupTx(ctx, q, deptUUID, reportsToUUID)
		if err != nil {
			return err
		}
		var reportsToStr string
		if reportsToUUID.Valid {
			reportsToStr = reportsToUUID.String()
		}
		if err := org.ValidateReportsTo(org.UserRef{
			ID:           userUUID.String(),
			DepartmentID: deptUUID.String(),
			Tier:         in.Tier,
			IsActive:     in.IsActive,
			ReportsToID:  reportsToStr,
		}, lookup); err != nil {
			return err
		}

		var revokedSessions int64
		if existing.IsActive && !in.IsActive {
			if err := checkUserDeactivationAdminGuardTx(ctx, q, existing); err != nil {
				return err
			}
		}

		if _, err := q.UpdateUser(ctx, dbgen.UpdateUserParams{
			ID:                userUUID,
			DisplayNameJa:     nameJA,
			DisplayNameEn:     nameEN,
			DepartmentID:      deptUUID,
			DepartmentTier:    string(in.Tier),
			ReportsToID:       reportsToUUID,
			IsFinanceApprover: in.IsFinanceApprover,
			IsActive:          in.IsActive,
		}); err != nil {
			return err
		}

		if existing.IsActive && !in.IsActive {
			revokedSessions, err = revokeSessionsAndChallengesTx(ctx, q, userUUID)
			if err != nil {
				return err
			}
		}

		detail, err := loadAdminUserTx(ctx, q, userUUID)
		if err != nil {
			return err
		}
		out = detail

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      in.ActorID,
			DepartmentID: out.DepartmentID,
			EventType:    "admin.user_updated",
			EntityType:   "user",
			EntityID:     out.ID,
			Metadata: map[string]any{
				"department_tier":     string(out.Tier),
				"is_finance_approver": out.IsFinanceApprover,
				"is_active":           out.IsActive,
				"revoked_sessions":    revokedSessions,
			},
		})
	})
	if err != nil {
		return AdminUserRecord{}, translateUnit2Error(err, false)
	}
	return out, nil
}

// DeactivateUser enforces last-active-admin protection, marks targetUserID inactive, revokes all active sessions, and logs admin.user_deactivated atomically.
func (s *OrgStore) DeactivateUser(ctx context.Context, targetUserID, actorID string) (int, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return 0, ErrNotFound
	}

	var revoked int
	err = s.withTx(ctx, func(q unit2Queries) error {
		existing, err := q.GetUserByID(ctx, targetUUID)
		if err != nil {
			return err
		}
		if existing.IsActive {
			if err := checkUserDeactivationAdminGuardTx(ctx, q, existing); err != nil {
				return err
			}
			if _, err := q.DeactivateUser(ctx, targetUUID); err != nil {
				return err
			}
		}

		n, err := revokeSessionsAndChallengesTx(ctx, q, targetUUID)
		if err != nil {
			return err
		}
		revoked = int(n)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: existing.DepartmentID.String(),
			EventType:    "admin.user_deactivated",
			EntityType:   "user",
			EntityID:     targetUserID,
			Metadata: map[string]any{
				"revoked_sessions": revoked,
			},
		})
	})
	if err != nil {
		return 0, translateUnit2Error(err, false)
	}
	return revoked, nil
}

// ReplaceUserRoles enforces last-active-admin protection, replaces user_roles, and logs admin.user_roles_updated atomically.
func (s *OrgStore) ReplaceUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) ([]string, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return nil, ErrNotFound
	}
	roleUUIDs, err := parseRoleIDList(roleIDs)
	if err != nil {
		return nil, err
	}
	assignedByUUID, err := parseOptionalPGUUID(actorID)
	if err != nil {
		return nil, &org.ValidationError{Field: "actor_id", Message: "invalid uuid"}
	}

	var assignedCodes []string
	err = s.withTx(ctx, func(q unit2Queries) error {
		targetUser, err := q.GetUserByID(ctx, targetUUID)
		if err != nil {
			return err
		}

		wasActiveAdmin, activeAdminCount, err := inspectActiveAdminStateTx(ctx, q, targetUser)
		if err != nil {
			return err
		}

		remainsActiveAdmin := false
		codes := make([]string, 0, len(roleUUIDs))
		for _, rid := range roleUUIDs {
			r, err := q.GetRoleByID(ctx, rid)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrInvalidReference
				}
				return err
			}
			codes = append(codes, r.Code)
			if targetUser.IsActive && !remainsActiveAdmin {
				perms, err := q.ListPermissionCodesByRole(ctx, rid)
				if err != nil {
					return err
				}
				if slices.Contains(perms, string(org.PermRBACManage)) {
					remainsActiveAdmin = true
				}
			}
		}

		if err := org.ValidateLastActiveAdmin(activeAdminCount, wasActiveAdmin, remainsActiveAdmin); err != nil {
			return err
		}

		if err := q.DeleteUserRolesByUser(ctx, targetUUID); err != nil {
			return err
		}
		for _, rid := range roleUUIDs {
			if err := q.AssignUserRole(ctx, dbgen.AssignUserRoleParams{
				UserID:     targetUUID,
				RoleID:     rid,
				AssignedBy: assignedByUUID,
			}); err != nil {
				return err
			}
		}
		slices.Sort(codes)
		assignedCodes = codes

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: targetUser.DepartmentID.String(),
			EventType:    "admin.user_roles_updated",
			EntityType:   "user",
			EntityID:     targetUserID,
			Metadata: map[string]any{
				"roles": assignedCodes,
			},
		})
	})
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	return assignedCodes, nil
}

// ListPermissions returns all persisted RBAC permissions ordered by code.
func (s *OrgStore) ListPermissions(ctx context.Context) ([]PermissionRecord, error) {
	rows, err := s.q.ListPermissions(ctx)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	out := make([]PermissionRecord, 0, len(rows))
	for _, p := range rows {
		out = append(out, PermissionRecord{
			Code:          org.Permission(p.Code),
			DescriptionJA: p.DescriptionJa,
			DescriptionEN: p.DescriptionEn,
		})
	}
	return out, nil
}

// ListRoles returns all system and custom RBAC roles with permission lists and assigned user counts without N+1 queries.
func (s *OrgStore) ListRoles(ctx context.Context) ([]RoleRecord, error) {
	roles, err := s.q.ListRoles(ctx)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	permPairs, err := s.q.ListAllRolePermissions(ctx)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}
	countRows, err := s.q.CountUsersGroupByRole(ctx)
	if err != nil {
		return nil, translateUnit2Error(err, false)
	}

	permsByRole := make(map[pgtype.UUID][]org.Permission, len(roles))
	for _, pp := range permPairs {
		permsByRole[pp.RoleID] = append(permsByRole[pp.RoleID], org.Permission(pp.PermissionCode))
	}
	countsByRole := make(map[pgtype.UUID]int, len(countRows))
	for _, cr := range countRows {
		countsByRole[cr.RoleID] = int(cr.UserCount)
	}

	out := make([]RoleRecord, 0, len(roles))
	for _, r := range roles {
		perms := permsByRole[r.ID]
		if perms == nil {
			perms = []org.Permission{}
		}
		out = append(out, toRoleRecord(r, perms, countsByRole[r.ID]))
	}
	return out, nil
}

// GetRole returns a single RBAC role detail by ID.
func (s *OrgStore) GetRole(ctx context.Context, roleID string) (RoleRecord, error) {
	rid, err := ParseUUID(roleID)
	if err != nil {
		return RoleRecord{}, ErrNotFound
	}
	return loadRoleTx(ctx, s.q, rid)
}

// CreateRole validates permissions, creates a custom role + role_permissions, and logs admin.role_saved atomically.
func (s *OrgStore) CreateRole(ctx context.Context, in CreateRoleInput) (RoleRecord, error) {
	code := strings.TrimSpace(in.Code)
	nameJA := strings.TrimSpace(in.NameJA)
	nameEN := strings.TrimSpace(in.NameEN)
	if code == "" {
		return RoleRecord{}, &org.ValidationError{Field: "code", Message: "code is required"}
	}
	if nameJA == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if nameEN == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	if err := org.ValidatePermissions(in.Permissions); err != nil {
		return RoleRecord{}, err
	}

	roleUUID, err := NewUUID()
	if err != nil {
		return RoleRecord{}, err
	}
	dedupPerms := normalizePermissions(in.Permissions)

	var out RoleRecord
	err = s.withTx(ctx, func(q unit2Queries) error {
		created, err := q.CreateRole(ctx, dbgen.CreateRoleParams{
			ID:            roleUUID,
			Code:          code,
			NameJa:        nameJA,
			NameEn:        nameEN,
			DescriptionJa: strings.TrimSpace(in.DescriptionJA),
			DescriptionEn: strings.TrimSpace(in.DescriptionEN),
			IsSystem:      false,
		})
		if err != nil {
			return err
		}
		for _, p := range dedupPerms {
			if err := q.AddRolePermission(ctx, dbgen.AddRolePermissionParams{
				RoleID:         created.ID,
				PermissionCode: string(p),
			}); err != nil {
				return err
			}
		}
		out = toRoleRecord(created, dedupPerms, 0)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    in.ActorID,
			EventType:  "admin.role_saved",
			EntityType: "role",
			EntityID:   out.ID,
			Metadata: map[string]any{
				"action":      "created",
				"code":        out.Code,
				"permissions": permissionStrings(out.Permissions),
			},
		})
	})
	if err != nil {
		return RoleRecord{}, translateUnit2Error(err, false)
	}
	return out, nil
}

// UpdateRole validates permissions + system-role code immutability + last-active-admin protection, updates role + role_permissions, and logs admin.role_saved atomically.
func (s *OrgStore) UpdateRole(ctx context.Context, in UpdateRoleInput) (RoleRecord, error) {
	rid, err := ParseUUID(in.ID)
	if err != nil {
		return RoleRecord{}, ErrNotFound
	}
	nameJA := strings.TrimSpace(in.NameJA)
	nameEN := strings.TrimSpace(in.NameEN)
	if nameJA == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if nameEN == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	if err := org.ValidatePermissions(in.Permissions); err != nil {
		return RoleRecord{}, err
	}
	dedupPerms := normalizePermissions(in.Permissions)

	var out RoleRecord
	err = s.withTx(ctx, func(q unit2Queries) error {
		existing, err := q.GetRoleByID(ctx, rid)
		if err != nil {
			return err
		}
		if in.NewCode != "" {
			if err := org.ValidateRenameRoleCode(org.Role{
				ID:       existing.ID.String(),
				Code:     existing.Code,
				IsSystem: existing.IsSystem,
			}, strings.TrimSpace(in.NewCode)); err != nil {
				return err
			}
		}

		beforeAdmins, err := q.CountActiveUsersWithPermission(ctx, string(org.PermRBACManage))
		if err != nil {
			return err
		}

		updated, err := q.UpdateRole(ctx, dbgen.UpdateRoleParams{
			ID:            rid,
			NameJa:        nameJA,
			NameEn:        nameEN,
			DescriptionJa: strings.TrimSpace(in.DescriptionJA),
			DescriptionEn: strings.TrimSpace(in.DescriptionEN),
		})
		if err != nil {
			return err
		}

		if err := q.DeleteRolePermissionsByRole(ctx, rid); err != nil {
			return err
		}
		for _, p := range dedupPerms {
			if err := q.AddRolePermission(ctx, dbgen.AddRolePermissionParams{
				RoleID:         rid,
				PermissionCode: string(p),
			}); err != nil {
				return err
			}
		}

		if beforeAdmins > 0 && !slices.Contains(dedupPerms, org.PermRBACManage) {
			afterAdmins, err := q.CountActiveUsersWithPermission(ctx, string(org.PermRBACManage))
			if err != nil {
				return err
			}
			if afterAdmins == 0 {
				if err := org.ValidateLastActiveAdmin(1, true, false); err != nil {
					return err
				}
			}
		}

		userCount, err := q.CountUsersWithRole(ctx, rid)
		if err != nil {
			return err
		}
		out = toRoleRecord(updated, dedupPerms, int(userCount))

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    in.ActorID,
			EventType:  "admin.role_saved",
			EntityType: "role",
			EntityID:   out.ID,
			Metadata: map[string]any{
				"action":      "updated",
				"code":        out.Code,
				"permissions": permissionStrings(out.Permissions),
			},
		})
	})
	if err != nil {
		return RoleRecord{}, translateUnit2Error(err, false)
	}
	return out, nil
}

// DeleteRole enforces system-role and in-use guards, deletes custom roleID, and logs admin.role_deleted atomically.
func (s *OrgStore) DeleteRole(ctx context.Context, roleID, actorID string) error {
	rid, err := ParseUUID(roleID)
	if err != nil {
		return ErrNotFound
	}
	err = s.withTx(ctx, func(q unit2Queries) error {
		existing, err := q.GetRoleByID(ctx, rid)
		if err != nil {
			return err
		}
		assignedCount, err := q.CountUsersWithRole(ctx, rid)
		if err != nil {
			return err
		}
		if err := org.ValidateDeleteRole(org.Role{
			ID:       existing.ID.String(),
			Code:     existing.Code,
			IsSystem: existing.IsSystem,
		}, assignedCount); err != nil {
			return err
		}
		affected, err := q.DeleteRoleIfCustom(ctx, rid)
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "admin.role_deleted",
			EntityType: "role",
			EntityID:   roleID,
			Metadata: map[string]any{
				"code": existing.Code,
			},
		})
	})
	return translateUnit2Error(err, true)
}

func validateDepartmentLeadersTx(ctx context.Context, q unit2Queries, deptUUID, chiefUUID, headUUID pgtype.UUID) error {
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

func loadAdminDepartmentTx(ctx context.Context, q unit2Queries, deptUUID pgtype.UUID) (AdminDepartmentRecord, error) {
	dept, err := q.GetDepartmentByID(ctx, deptUUID)
	if err != nil {
		return AdminDepartmentRecord{}, translateUnit2Error(err, false)
	}
	memberCount, err := q.CountUsersInDepartment(ctx, deptUUID)
	if err != nil {
		return AdminDepartmentRecord{}, translateUnit2Error(err, false)
	}
	headRows, err := q.ListUsersByDepartmentAndTier(ctx, dbgen.ListUsersByDepartmentAndTierParams{
		DepartmentID:   deptUUID,
		DepartmentTier: string(org.TierDepartmentHead),
	})
	if err != nil {
		return AdminDepartmentRecord{}, translateUnit2Error(err, false)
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

func loadAdminUserTx(ctx context.Context, q unit2Queries, userUUID pgtype.UUID) (AdminUserRecord, error) {
	u, err := q.GetUserByID(ctx, userUUID)
	if err != nil {
		return AdminUserRecord{}, translateUnit2Error(err, false)
	}
	roles, err := q.ListRolesByUser(ctx, userUUID)
	if err != nil {
		return AdminUserRecord{}, translateUnit2Error(err, false)
	}
	passkeys, err := q.CountWebAuthnCredentialsByUser(ctx, userUUID)
	if err != nil {
		return AdminUserRecord{}, translateUnit2Error(err, false)
	}
	roleCodes := make([]string, 0, len(roles))
	for _, r := range roles {
		roleCodes = append(roleCodes, r.Code)
	}
	return AdminUserRecord{
		ID:                u.ID.String(),
		Email:             u.Email,
		DisplayNameJA:     u.DisplayNameJa,
		DisplayNameEN:     u.DisplayNameEn,
		DepartmentID:      u.DepartmentID.String(),
		Tier:              org.Tier(u.DepartmentTier),
		ReportsToID:       uuidStringPtr(u.ReportsToID),
		IsFinanceApprover: u.IsFinanceApprover,
		Locale:            u.Locale,
		IsActive:          u.IsActive,
		Roles:             roleCodes,
		PasskeyCount:      int(passkeys),
		CreatedAt:         u.CreatedAt.Time,
		UpdatedAt:         u.UpdatedAt.Time,
	}, nil
}

func loadRoleTx(ctx context.Context, q unit2Queries, roleUUID pgtype.UUID) (RoleRecord, error) {
	r, err := q.GetRoleByID(ctx, roleUUID)
	if err != nil {
		return RoleRecord{}, translateUnit2Error(err, false)
	}
	codes, err := q.ListPermissionCodesByRole(ctx, roleUUID)
	if err != nil {
		return RoleRecord{}, translateUnit2Error(err, false)
	}
	userCount, err := q.CountUsersWithRole(ctx, roleUUID)
	if err != nil {
		return RoleRecord{}, translateUnit2Error(err, false)
	}
	perms := make([]org.Permission, 0, len(codes))
	for _, c := range codes {
		perms = append(perms, org.Permission(c))
	}
	return toRoleRecord(r, perms, int(userCount)), nil
}

func inspectActiveAdminStateTx(ctx context.Context, q unit2Queries, u dbgen.User) (bool, int64, error) {
	if !u.IsActive {
		return false, 0, nil
	}
	perms, err := q.ListPermissionCodesByUser(ctx, u.ID)
	if err != nil {
		return false, 0, err
	}
	if !slices.Contains(perms, string(org.PermRBACManage)) {
		return false, 0, nil
	}
	activeAdmins, err := q.CountActiveUsersWithPermission(ctx, string(org.PermRBACManage))
	if err != nil {
		return false, 0, err
	}
	return true, activeAdmins, nil
}

func checkUserDeactivationAdminGuardTx(ctx context.Context, q unit2Queries, u dbgen.User) error {
	wasActiveAdmin, activeAdminCount, err := inspectActiveAdminStateTx(ctx, q, u)
	if err != nil {
		return err
	}
	return org.ValidateLastActiveAdmin(activeAdminCount, wasActiveAdmin, false)
}

func revokeSessionsAndChallengesTx(ctx context.Context, q unit2Queries, userUUID pgtype.UUID) (int64, error) {
	revoked, err := q.RevokeAllUserSessions(ctx, userUUID)
	if err != nil {
		return 0, err
	}
	for _, kind := range []auth.ChallengeKind{
		auth.ChallengeKindEmailOTP,
		auth.ChallengeKindWebAuthnLogin,
		auth.ChallengeKindWebAuthnRegister,
	} {
		if _, err := q.ConsumeActiveAuthChallengesForUser(ctx, dbgen.ConsumeActiveAuthChallengesForUserParams{
			UserID: userUUID,
			Kind:   string(kind),
		}); err != nil {
			return 0, err
		}
	}
	return revoked, nil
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

func toRoleRecord(r dbgen.Role, perms []org.Permission, userCount int) RoleRecord {
	return RoleRecord{
		ID:            r.ID.String(),
		Code:          r.Code,
		NameJA:        r.NameJa,
		NameEN:        r.NameEn,
		DescriptionJA: r.DescriptionJa,
		DescriptionEN: r.DescriptionEn,
		IsSystem:      r.IsSystem,
		Permissions:   perms,
		UserCount:     userCount,
		CreatedAt:     r.CreatedAt.Time,
		UpdatedAt:     r.UpdatedAt.Time,
	}
}

func parseRoleIDList(raw []string) ([]pgtype.UUID, error) {
	seen := make(map[pgtype.UUID]struct{}, len(raw))
	out := make([]pgtype.UUID, 0, len(raw))
	for _, idStr := range raw {
		u, err := ParseUUID(strings.TrimSpace(idStr))
		if err != nil {
			return nil, &org.ValidationError{Field: "role_ids", Message: "invalid role uuid"}
		}
		if _, dup := seen[u]; dup {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	return out, nil
}

func normalizePermissions(in []org.Permission) []org.Permission {
	seen := make(map[org.Permission]struct{}, len(in))
	out := make([]org.Permission, 0, len(in))
	for _, p := range in {
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func permissionStrings(perms []org.Permission) []string {
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		out = append(out, string(p))
	}
	return out
}
