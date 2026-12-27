package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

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
		code:          org.RoleCodeAdmin,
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

// SeedRBAC idempotently seeds the 16 closed permissions and 5 built-in system roles without overwriting custom roles or admin edits.
func (s *OrgStore) SeedRBAC(ctx context.Context) error {
	err := s.withTx(ctx, func(q storeQueries) error {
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
	return translateConstraintError(err, false)
}
