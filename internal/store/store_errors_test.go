package store

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/spiderb59/ringi/internal/org"
)

func TestTranslateConstraintError_ConstraintMapping(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		err         error
		deleting    bool
		wantTargets []error
	}{
		{
			name:        "no_rows",
			err:         pgx.ErrNoRows,
			wantTargets: []error{ErrNotFound},
		},
		{
			name:        "unique_email",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "uq_users_email_lower"},
			wantTargets: []error{ErrDuplicateEmail, ErrConflict},
		},
		{
			name:        "unique_department_code",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "departments_code_key"},
			wantTargets: []error{ErrDuplicateDepartmentCode, ErrConflict},
		},
		{
			name:        "unique_role_code",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "roles_code_key"},
			wantTargets: []error{ErrDuplicateRoleCode, ErrConflict},
		},
		{
			name:        "unique_passkey_credential_id",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "webauthn_credentials_credential_id_key"},
			wantTargets: []error{ErrDuplicatePasskeyCredential, ErrConflict},
		},
		{
			name:        "fk_restrict_delete_department",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "users_department_id_fkey"},
			deleting:    true,
			wantTargets: []error{org.ErrDepartmentInUse},
		},
		{
			name:        "fk_missing_department_on_user_write",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "users_department_id_fkey"},
			deleting:    false,
			wantTargets: []error{ErrInvalidReference},
		},
		{
			name:        "fk_restrict_delete_role",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "user_roles_role_id_fkey"},
			deleting:    true,
			wantTargets: []error{org.ErrRoleInUse},
		},
		{
			name:        "fk_missing_manager",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "users_reports_to_id_fkey"},
			wantTargets: []error{org.ErrManagerNotFound},
		},
		{
			name:        "check_self_report",
			err:         &pgconn.PgError{Code: "23514", ConstraintName: "users_check"},
			wantTargets: []error{org.ErrSelfReport},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := translateConstraintError(tc.err, tc.deleting)
			for _, want := range tc.wantTargets {
				if !errors.Is(got, want) {
					t.Fatalf("translateConstraintError(%v, deleting=%v) = %v, want errors.Is(_, %v)", tc.err, tc.deleting, got, want)
				}
			}
			var leaked *pgconn.PgError
			if errors.As(got, &leaked) {
				t.Fatalf("raw *pgconn.PgError leaked through translateConstraintError: %v", got)
			}
		})
	}
}
