// Package org enforces multi-department hierarchy rules, renamable tier labels, and managed RBAC invariants.
package org

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spiderb59/ringi/internal/reason"
)

// Tier represents a closed user hierarchy tier inside a department (ADR-004).
// Mirrors users.department_tier CHECK constraint and OpenAPI DepartmentTier enum.
type Tier string

// Closed hierarchy tier constants (employee < manager < department_head).
const (
	TierEmployee       Tier = "employee"
	TierManager        Tier = "manager"
	TierDepartmentHead Tier = "department_head"
)

// Valid reports whether t is a recognised hierarchy tier.
func (t Tier) Valid() bool {
	return t.Rank() > 0
}

// Rank returns the strictly ordered numeric rank of t (0 if invalid).
func (t Tier) Rank() int {
	switch t {
	case TierEmployee:
		return 1
	case TierManager:
		return 2
	case TierDepartmentHead:
		return 3
	default:
		return 0
	}
}

// IsAbove reports whether t ranks strictly higher than other.
// Returns false if either tier is invalid.
func (t Tier) IsAbove(other Tier) bool {
	tr, or := t.Rank(), other.Rank()
	if tr == 0 || or == 0 {
		return false
	}
	return tr > or
}

// TierLabel holds bilingual display labels for a hierarchy tier.
// Labels are purely presentational and never affect Valid, Rank, or IsAbove.
type TierLabel struct {
	JA string
	EN string
}

// TierLabelsConflictError reports a stale optimistic-concurrency version on PUT /api/v1/admin/tier-labels.
type TierLabelsConflictError struct {
	CurrentVersion int
}

func (e *TierLabelsConflictError) Error() string {
	return fmt.Sprintf("tier labels version conflict (current version: %d)", e.CurrentVersion)
}

// DefaultTierLabels returns a fresh copy of the default JA/EN display labels for every tier.
func DefaultTierLabels() map[Tier]TierLabel {
	return map[Tier]TierLabel{
		TierEmployee:       {JA: "一般社員", EN: "Employee"},
		TierManager:        {JA: "課長", EN: "Manager"},
		TierDepartmentHead: {JA: "部長", EN: "Department Head"},
	}
}

// MaxTierLabelRunes is the maximum allowed rune length for a trimmed tier display label.
const MaxTierLabelRunes = 40

// ValidateTierLabelOverrides validates admin display-label overrides before persistence.
// Each override key must be a valid Tier; each trimmed JA/EN value must be at most 40 runes
// and must not contain Unicode control (Cc), format (Cf), or line/paragraph separator (Zl, Zp) characters.
func ValidateTierLabelOverrides(overrides map[Tier]TierLabel) error {
	for tier, ov := range overrides {
		if !tier.Valid() {
			return &ValidationError{
				Field:   "tier_labels",
				Reason:  reason.InvalidTier,
				Message: fmt.Sprintf("unknown department tier %q", tier),
			}
		}
		if err := validateTierLabelValue(string(tier)+".ja", ov.JA); err != nil {
			return err
		}
		if err := validateTierLabelValue(string(tier)+".en", ov.EN); err != nil {
			return err
		}
	}
	return nil
}

func validateTierLabelValue(field, raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if utf8.RuneCountInString(trimmed) > MaxTierLabelRunes {
		return &ValidationError{
			Field:   field,
			Reason:  reason.TooLong,
			Params:  reason.Params{"max": MaxTierLabelRunes},
			Message: fmt.Sprintf("must be at most %d characters", MaxTierLabelRunes),
		}
	}
	for _, r := range trimmed {
		if unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return &ValidationError{
				Field:   field,
				Reason:  reason.InvalidFormat,
				Message: "must not contain control, format, or line/paragraph separator characters",
			}
		}
	}
	return nil
}

// ResolveTierLabels merges admin display-label overrides onto DefaultTierLabels.
// Partial or whitespace-only overrides fall back to defaults per locale; unknown tiers are ignored.
func ResolveTierLabels(overrides map[Tier]TierLabel) map[Tier]TierLabel {
	resolved := DefaultTierLabels()
	for tier, ov := range overrides {
		base, ok := resolved[tier]
		if !ok {
			continue
		}
		if ja := strings.TrimSpace(ov.JA); ja != "" {
			base.JA = ja
		}
		if en := strings.TrimSpace(ov.EN); en != "" {
			base.EN = en
		}
		resolved[tier] = base
	}
	return resolved
}

// Domain sentinel errors for organisation hierarchy validation (mapped by HTTP layer in U2-C7).
var (
	ErrInvalidTier            = errors.New("invalid department tier")
	ErrSelfReport             = errors.New("user cannot report to themselves")
	ErrManagerNotFound        = errors.New("manager not found")
	ErrInactiveManager        = errors.New("manager must be active")
	ErrCrossDepartmentManager = errors.New("manager must belong to the same department")
	ErrInvalidTierOrder       = errors.New("manager tier must rank strictly above user tier")
	ErrHierarchyCycle         = errors.New("reports_to relationship creates a cycle")
	ErrInvalidPrimaryLeader   = errors.New("primary leader must be an active member of the department with the required tier")
	ErrDepartmentInUse        = errors.New("department cannot be deleted while users belong to it")
)

// ValidationError represents a structured domain validation failure without HTTP coupling.
type ValidationError struct {
	Field   string
	Reason  reason.Reason
	Params  reason.Params
	Message string
}

// EffectiveReason returns Reason when set, otherwise reason.InvalidValue.
func (e *ValidationError) EffectiveReason() reason.Reason {
	if e.Reason != "" {
		return e.Reason
	}
	return reason.InvalidValue
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// UserRef is the minimal user projection required for hierarchy and leader validation.
type UserRef struct {
	ID           string
	DepartmentID string
	Tier         Tier
	IsActive     bool
	ReportsToID  string
}

// ParentLookup resolves existing users when walking upward reports_to chains for cycle detection.
type ParentLookup interface {
	GetUserRef(id string) (UserRef, bool)
}

// ValidateReportsTo checks that user.ReportsToID respects same-department, active, tier-order,
// self-reporting, and cycle-freedom invariants (ADR-004).
func ValidateReportsTo(user UserRef, lookup ParentLookup) error {
	if !user.Tier.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidTier, user.Tier)
	}
	if user.ReportsToID == "" {
		return nil
	}
	if user.ReportsToID == user.ID {
		return ErrSelfReport
	}
	if lookup == nil {
		return ErrManagerNotFound
	}

	mgr, ok := lookup.GetUserRef(user.ReportsToID)
	if !ok {
		return ErrManagerNotFound
	}
	if !mgr.IsActive {
		return ErrInactiveManager
	}
	if mgr.DepartmentID != user.DepartmentID {
		return ErrCrossDepartmentManager
	}
	if !mgr.Tier.IsAbove(user.Tier) {
		return ErrInvalidTierOrder
	}

	// Walk upward from mgr to ensure no cycle reaches user.ID or loops within existing data.
	visited := map[string]struct{}{user.ID: {}}
	currID := mgr.ID
	for currID != "" {
		if _, seen := visited[currID]; seen {
			return ErrHierarchyCycle
		}
		visited[currID] = struct{}{}
		curr, exists := lookup.GetUserRef(currID)
		if !exists {
			break
		}
		currID = curr.ReportsToID
	}
	return nil
}

// ValidatePrimaryLeader verifies that a department's primary_section_chief_id or
// primary_department_head_id refers to an active user in departmentID holding requiredTier.
func ValidatePrimaryLeader(departmentID string, requiredTier Tier, leader UserRef) error {
	if !requiredTier.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidTier, requiredTier)
	}
	if !leader.IsActive || leader.DepartmentID != departmentID || leader.Tier != requiredTier {
		return ErrInvalidPrimaryLeader
	}
	return nil
}

// ValidateDeleteDepartment enforces that departments with assigned users cannot be deleted.
func ValidateDeleteDepartment(memberCount int64) error {
	if memberCount > 0 {
		return ErrDepartmentInUse
	}
	return nil
}
