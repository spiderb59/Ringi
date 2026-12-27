// Package reason defines the closed set of machine-readable API error reasons
// shared across domain packages, HTTP error mapping, and OpenAPI schema generation.
package reason

// Reason is a stable, locale-independent error reason code returned by the API.
type Reason string

// Params carries typed interpolation parameters (string or numeric values) for a Reason.
type Params map[string]any

// Closed catalog of machine-readable error reasons mirrored in api/openapi.yaml ErrorReason.
const (
	// Input validation reasons.
	Required      Reason = "required"
	TooLong       Reason = "too_long"
	TooShort      Reason = "too_short"
	OutOfRange    Reason = "out_of_range"
	InvalidFormat Reason = "invalid_format"
	InvalidChoice Reason = "invalid_choice"
	InvalidValue  Reason = "invalid_value"

	// Organization and hierarchy validation reasons.
	InvalidTier            Reason = "invalid_tier"
	SelfReport             Reason = "self_report"
	ManagerNotFound        Reason = "manager_not_found"
	ManagerInactive        Reason = "manager_inactive"
	ManagerOtherDepartment Reason = "manager_other_department"
	ManagerTierTooLow      Reason = "manager_tier_too_low"
	ReportsToCycle         Reason = "reports_to_cycle"
	InvalidPrimaryLeader   Reason = "invalid_primary_leader"
	InvalidReference       Reason = "invalid_reference"

	// Conflict reasons (HTTP 409).
	EmailTaken               Reason = "email_taken"
	DepartmentCodeTaken      Reason = "department_code_taken"
	RoleCodeTaken            Reason = "role_code_taken"
	PasskeyAlreadyRegistered Reason = "passkey_already_registered"
	DepartmentInUse          Reason = "department_in_use"
	RoleInUse                Reason = "role_in_use"
	SystemRoleProtected      Reason = "system_role_protected"
	LastActiveAdmin          Reason = "last_active_admin"
	NoPasskeysEnrolled       Reason = "no_passkeys_enrolled" //nolint:gosec // G101: error reason identifier, not a credential.
	Conflict                 Reason = "conflict"

	// Authentication and OTP reasons.
	InvalidCredentials Reason = "invalid_credentials" //nolint:gosec // G101: error reason identifier, not a credential.
	InvalidCode        Reason = "invalid_code"
	ChallengeExpired   Reason = "challenge_expired"
	TooManyAttempts    Reason = "too_many_attempts"
	ResendCooldown     Reason = "resend_cooldown"
	ResendLimitReached Reason = "resend_limit_reached"

	// HTTP / generic reasons.
	NotFound        Reason = "not_found"
	Forbidden       Reason = "forbidden"
	Unauthenticated Reason = "unauthenticated"
	RateLimited     Reason = "rate_limited"
	PayloadTooLarge Reason = "payload_too_large"
	InternalError   Reason = "internal_error"
)

var allReasons = []Reason{
	Required,
	TooLong,
	TooShort,
	OutOfRange,
	InvalidFormat,
	InvalidChoice,
	InvalidValue,
	InvalidTier,
	SelfReport,
	ManagerNotFound,
	ManagerInactive,
	ManagerOtherDepartment,
	ManagerTierTooLow,
	ReportsToCycle,
	InvalidPrimaryLeader,
	InvalidReference,
	EmailTaken,
	DepartmentCodeTaken,
	RoleCodeTaken,
	PasskeyAlreadyRegistered,
	DepartmentInUse,
	RoleInUse,
	SystemRoleProtected,
	LastActiveAdmin,
	NoPasskeysEnrolled,
	Conflict,
	InvalidCredentials,
	InvalidCode,
	ChallengeExpired,
	TooManyAttempts,
	ResendCooldown,
	ResendLimitReached,
	NotFound,
	Forbidden,
	Unauthenticated,
	RateLimited,
	PayloadTooLarge,
	InternalError,
}

// All returns a fresh copy of every valid Reason constant.
func All() []Reason {
	out := make([]Reason, len(allReasons))
	copy(out, allReasons)
	return out
}

// String returns the string value of r.
func (r Reason) String() string {
	return string(r)
}

// Valid reports whether r is a member of the closed ErrorReason catalog.
func (r Reason) Valid() bool {
	for _, candidate := range allReasons {
		if r == candidate {
			return true
		}
	}
	return false
}
