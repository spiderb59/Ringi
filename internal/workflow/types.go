package workflow

import (
	"errors"
	"fmt"
	"time"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/org"
)

// Permission codes enforced by the workflow domain.
const (
	PermRequestsCreate                = "requests:create"
	PermRequestsReadOwn               = "requests:read_own"
	PermRequestsReadDeptSubordinates  = "requests:read_department_subordinates"
	PermRequestsReadAllSubmitted      = "requests:read_all_submitted"
	PermStepsActAssigned              = "steps:act_assigned"
	DefaultListLimit                  = 20
	MaxListLimit                      = 100
	EventTypeDraftCreated             = "request.draft_created"
	EventTypeDraftUpdated             = "request.draft_updated"
	EventTypeDraftDeleted             = "request.draft_deleted"
	EventTypeSubmitted                = "request.submitted"
	EventTypeResubmitted              = "request.resubmitted"
	EventTypeWithdrawn                = "request.withdrawn"
	EventTypeStepApproved             = "step.approved"
	EventTypeStepReturned             = "step.returned"
	EventTypeStepRejected             = "step.rejected"
	EventTypeRequestApproved          = "request.approved"
	EventTypeRequestRejected          = "request.rejected"
	EventTypeWatcherAdded             = "watcher.added"
	EventTypeWatcherRemoved           = "watcher.removed"
	EventTypeCommentCreated           = "comment.created"
)

// RequestStatus represents the lifecycle state of a Ringi request.
type RequestStatus string

// Supported request lifecycle states.
const (
	StatusDraft     RequestStatus = "draft"
	StatusInReview  RequestStatus = "in_review"
	StatusReturned  RequestStatus = "returned"
	StatusApproved  RequestStatus = "approved"
	StatusRejected  RequestStatus = "rejected"
	StatusWithdrawn RequestStatus = "withdrawn"
)

// StepStatus represents the lifecycle state of a snapshotted workflow step instance.
type StepStatus string

// Supported step instance states.
const (
	StepStatusPending   StepStatus = "pending"
	StepStatusActive    StepStatus = "active"
	StepStatusApproved  StepStatus = "approved"
	StepStatusReturned  StepStatus = "returned"
	StepStatusRejected  StepStatus = "rejected"
	StepStatusCancelled StepStatus = "cancelled"
)

// Sentinel errors returned by the workflow package and mapped at the HTTP boundary.
var (
	ErrNotFound          = errors.New("not found")
	ErrForbidden         = errors.New("forbidden")
	ErrConflict          = errors.New("conflict")
	ErrInvalidTransition = errors.New("invalid workflow transition")
	ErrNotDecided        = errors.New("request is not decided")
	ErrNotActiveAssignee = errors.New("caller is not the active step assignee")
)

// ValidationError identifies a specific invalid input field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Actor identifies the authenticated principal calling a workflow operation.
type Actor struct {
	UserID       string
	DepartmentID string
	Tier         org.Tier
	Permissions  []string
}

// HasPermission reports whether the actor holds the given permission code.
func (a Actor) HasPermission(perm string) bool {
	for _, p := range a.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

// Request represents a persisted approval request.
type Request struct {
	ID             string
	RequestNumber  int64
	RequestTypeID  string
	ApplicantID    string
	DepartmentID   string
	Title          string
	AmountYen      *int64
	Details        string
	FieldValues    map[string]any
	Status         RequestStatus
	Cycle          int
	ActiveStepID   *string
	WithdrawReason *string
	SubmittedAt    *time.Time
	DecidedAt      *time.Time
	WithdrawnAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// StepInstance represents a persisted step snapshot for one request cycle.
type StepInstance struct {
	ID             string
	RequestID      string
	Cycle          int
	Position       int
	NameJA         string
	NameEN         string
	TargetKind     catalog.TargetKind
	TargetRole     string
	AssigneeUserID string
	ActedByUserID  *string
	Status         StepStatus
	Comment        *string
	ActivatedAt    *time.Time
	DecidedAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Watcher represents a read-only watcher/CC attached to a request.
type Watcher struct {
	RequestID      string
	UserID         string
	AddedBy        string
	DisplayNameJA  string
	DisplayNameEN  string
	DepartmentID   string
	DepartmentTier string
	CreatedAt      time.Time
}

// Comment represents an immutable discussion comment on a request.
type Comment struct {
	ID           string
	RequestID    string
	AuthorID     string
	AuthorNameJA string
	AuthorNameEN string
	Body         string
	CreatedAt    time.Time
}

// RequestDetail bundles a request with its full multi-cycle timeline, watchers, and comments.
type RequestDetail struct {
	Request
	Steps    []StepInstance
	Watchers []Watcher
	Comments []Comment
}

// PendingRequestItem augments a request summary with its active waiting step metadata.
type PendingRequestItem struct {
	Request
	PendingStepID       string
	PendingStepPosition int
	PendingActivatedAt  time.Time
}

// ListParams controls server-side pagination and optional filters.
type ListParams struct {
	Status        string
	RequestTypeID string
	Limit         int
	Offset        int
}

// RequestPage holds a paginated slice of requests.
type RequestPage struct {
	Requests []Request
	Total    int
	Limit    int
	Offset   int
}

// PendingPage holds a paginated slice of oldest-first pending approvals.
type PendingPage struct {
	Requests []PendingRequestItem
	Total    int
	Limit    int
	Offset   int
}

// CreateDraftInput defines input for creating a new draft request.
type CreateDraftInput struct {
	RequestTypeID string
	Title         string
	AmountYen     *int64
	Details       string
	FieldValues   map[string]any
}

// UpdateDraftInput defines input for updating a draft or returned request.
type UpdateDraftInput struct {
	Title       string
	AmountYen   *int64
	Details     string
	FieldValues map[string]any
}

// AuditEntry describes an append-only audit event emitted by workflow transitions.
type AuditEntry struct {
	ActorID      string
	DepartmentID string
	EventType    string
	EntityType   string
	EntityID     string
	Metadata     map[string]any
}
