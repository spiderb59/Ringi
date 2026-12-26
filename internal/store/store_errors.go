package store

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

// Typed store-boundary sentinels translated from PostgreSQL unique/FK/check constraints.
var (
	ErrDuplicateEmail             = auth.ErrDuplicateEmail
	ErrDuplicateDepartmentCode    = org.ErrDuplicateDepartmentCode
	ErrDuplicateRoleCode          = org.ErrDuplicateRoleCode
	ErrDuplicatePasskeyCredential = auth.ErrDuplicatePasskeyCredential
	ErrCheckViolation             = errors.New("database check constraint violated")
)

func translateConstraintError(err error, deleting bool) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			switch pgErr.ConstraintName {
			case "uq_users_email_lower":
				return fmt.Errorf("%w: %w", ErrDuplicateEmail, ErrConflict)
			case "departments_code_key":
				return fmt.Errorf("%w: %w", ErrDuplicateDepartmentCode, ErrConflict)
			case "roles_code_key":
				return fmt.Errorf("%w: %w", ErrDuplicateRoleCode, ErrConflict)
			case "webauthn_credentials_credential_id_key":
				return fmt.Errorf("%w: %w", ErrDuplicatePasskeyCredential, ErrConflict)
			default:
				return ErrConflict
			}
		case "23503":
			switch pgErr.ConstraintName {
			case "users_department_id_fkey":
				if deleting {
					return org.ErrDepartmentInUse
				}
				return ErrInvalidReference
			case "user_roles_role_id_fkey":
				if deleting {
					return org.ErrRoleInUse
				}
				return ErrInvalidReference
			case "users_reports_to_id_fkey":
				return org.ErrManagerNotFound
			case "fk_departments_primary_section_chief", "fk_departments_primary_department_head":
				return org.ErrInvalidPrimaryLeader
			default:
				return ErrInvalidReference
			}
		case "23514":
			switch pgErr.ConstraintName {
			case "users_check":
				return org.ErrSelfReport
			case "users_department_tier_check":
				return org.ErrInvalidTier
			default:
				return fmt.Errorf("%w: %w", ErrCheckViolation, ErrInvalidReference)
			}
		}
	}
	return err
}
