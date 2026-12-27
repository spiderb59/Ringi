// Package notify implements delegation rules, notification fan-out types, and the stale-step reminder worker.
package notify

import (
	"errors"
	"strings"
	"time"
)

// Domain errors for delegation and notification operations.
var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
	ErrConflict  = errors.New("conflict")
)

// StaleStepThreshold defines how long an active step may wait before a reminder is sent.
const StaleStepThreshold = 72 * time.Hour

// Audit event names emitted by Unit 6 delegation/reminder operations.
const (
	EventTypeDelegationCreated = "delegation.created"
	EventTypeDelegationUpdated = "delegation.updated"
	EventTypeDelegationRevoked = "delegation.revoked"
	EventTypeStaleStepReminded = "step.stale_reminded"
)

// ValidationError describes a field-level validation failure.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// Delegation represents a time-bounded proxy-approval grant from PrincipalID to DelegateID.
type Delegation struct {
	ID          string
	PrincipalID string
	DelegateID  string
	StartsAt    time.Time
	EndsAt      time.Time
	Reason      string
	RevokedAt   *time.Time
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// IsActiveAt reports whether d is active at instant now.
// Window semantics: [starts_at, ends_at) — inclusive start, exclusive end.
func (d Delegation) IsActiveAt(now time.Time) bool {
	if d.RevokedAt != nil {
		return false
	}
	return !now.Before(d.StartsAt) && now.Before(d.EndsAt)
}

// ValidateDelegationInput enforces self-delegation ban and non-empty window (ends_at > starts_at).
func ValidateDelegationInput(principalID, delegateID string, startsAt, endsAt time.Time, reason string) error {
	if strings.TrimSpace(principalID) == "" {
		return &ValidationError{Field: "principal_id", Message: "required"}
	}
	if strings.TrimSpace(delegateID) == "" {
		return &ValidationError{Field: "delegate_id", Message: "required"}
	}
	if principalID == delegateID {
		return &ValidationError{Field: "delegate_id", Message: "cannot delegate to yourself"}
	}
	if !endsAt.After(startsAt) {
		return &ValidationError{Field: "ends_at", Message: "must be after starts_at"}
	}
	if len(strings.TrimSpace(reason)) > 500 {
		return &ValidationError{Field: "reason", Message: "must be 500 characters or fewer"}
	}
	return nil
}

// CanActAsDelegate reports whether actorID may act on behalf of assigneeID for a request
// submitted by applicantID at instant now.
// Blocks proxy self-approval (actorID == applicantID) even when a delegation is active.
func CanActAsDelegate(
	actorID string,
	assigneeID string,
	applicantID string,
	delegations []Delegation,
	now time.Time,
) (onBehalfOf string, err error) {
	if actorID == assigneeID {
		return "", nil
	}
	if actorID == applicantID {
		return "", ErrForbidden
	}
	for _, d := range delegations {
		if d.PrincipalID == assigneeID && d.DelegateID == actorID && d.IsActiveAt(now) {
			return assigneeID, nil
		}
	}
	return "", ErrNotFound
}

// Notification represents an in-app notification row for one recipient user.
type Notification struct {
	ID        string
	UserID    string
	EventType string
	RequestID *string
	TitleJA   string
	TitleEN   string
	BodyJA    string
	BodyEN    string
	ReadAt    *time.Time
	CreatedAt time.Time
}

// DelegationPage holds a paginated slice of delegations.
type DelegationPage struct {
	Delegations []Delegation
	Total       int64
	Limit       int
	Offset      int
}

// NotificationPage holds a paginated slice of notifications.
type NotificationPage struct {
	Notifications []Notification
	Total         int64
	Limit         int
	Offset        int
}
