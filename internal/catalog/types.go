package catalog

import (
	"errors"
	"fmt"
	"time"
)

// Permission codes used by the catalog domain.
const (
	PermCatalogManage  = "catalog:manage"
	PermRequestsCreate = "requests:create"
)

// AmountPolicy controls whether a request type requires, permits, or forbids amount_yen.
type AmountPolicy string

// Supported amount policies for request types.
const (
	AmountPolicyRequired AmountPolicy = "required"
	AmountPolicyOptional AmountPolicy = "optional"
	AmountPolicyNone     AmountPolicy = "none"
)

// TargetKind indicates whether a workflow step targets a specific user or an organisational role.
type TargetKind string

// Supported workflow step target kinds.
const (
	TargetKindUser TargetKind = "user"
	TargetKindRole TargetKind = "role"
)

// TargetRole is the closed set of built-in organisational role targets locked by Q3=A.
type TargetRole string

// Built-in organisational role target identifiers (Q3=A).
const (
	TargetRoleSectionChief    TargetRole = "applicant_section_chief"
	TargetRoleDepartmentHead  TargetRole = "applicant_department_head"
	TargetRoleFinanceApprover TargetRole = "finance_approver"
)

// Pagination bounds shared across all growing list endpoints (Rule #9).
const (
	DefaultListLimit  = 20
	MaxListLimit      = 100
	MaxSearchRunes    = 100
	MaxCodeRunes      = 64
	MaxFieldKeyRunes  = 64
	MaxWorkflowSteps  = 20
	EventTypeCreated  = "catalog.request_type_created"
	EventTypeUpdated  = "catalog.request_type_updated"
	EventTypeDeleted  = "catalog.request_type_deleted"
	EventTypeStepsSet = "catalog.workflow_steps_replaced"
)

// Sentinel errors returned by the catalog package and mapped at the HTTP boundary.
var (
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrRequestTypeInUse   = errors.New("request type in use")
	ErrForbidden          = errors.New("forbidden")
	ErrSelfApproval       = errors.New("resolved approver matches applicant")
	ErrNoEligibleApprover = errors.New("no eligible active approver found")
)

// ValidationError identifies a specific invalid input field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// FieldDef describes one structured form field defined on a request type.
type FieldDef struct {
	Key      string   `json:"key"`
	LabelJA  string   `json:"label_ja"`
	LabelEN  string   `json:"label_en"`
	Kind     string   `json:"kind"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
}

// RequestType represents a configurable request type catalog entry.
type RequestType struct {
	ID            string
	Code          string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	AmountPolicy  AmountPolicy
	FieldDefs     []FieldDef
	IsActive      bool
	StepCount     int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// RequestTypeDetail pairs a request type with its ordered workflow steps.
type RequestTypeDetail struct {
	RequestType
	Steps []WorkflowStep
}

// WorkflowStep represents a persisted ordered approval step.
type WorkflowStep struct {
	ID            string
	RequestTypeID string
	Position      int
	NameJA        string
	NameEN        string
	TargetKind    TargetKind
	TargetUserID  *string
	TargetRole    TargetRole
	MinAmountYen  *int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// WorkflowStepInput represents a single step submitted to replace a request type's chain.
type WorkflowStepInput struct {
	NameJA       string
	NameEN       string
	TargetKind   TargetKind
	TargetUserID *string
	TargetRole   TargetRole
	MinAmountYen *int64
}

// Approver is the minimal active user projection used when resolving workflow steps.
type Approver struct {
	ID            string
	DisplayNameJA string
	DisplayNameEN string
	IsActive      bool
}

// Applicant identifies the requester for chain resolution and Q2=B self-approval checks.
type Applicant struct {
	ID           string
	DepartmentID string
}

// DepartmentLeaders supplies the candidate section chiefs and department heads for one department.
type DepartmentLeaders struct {
	PrimarySectionChiefID   string
	SectionChiefs           []Approver
	PrimaryDepartmentHeadID string
	DepartmentHeads         []Approver
}

// ResolvedStep is a workflow step resolved to a concrete active approver.
type ResolvedStep struct {
	Position       int
	NameJA         string
	NameEN         string
	TargetKind     TargetKind
	TargetRole     TargetRole
	MinAmountYen   *int64
	ApproverUserID string
	ApproverNameJA string
	ApproverNameEN string
}

// PreviewChainResult is returned by PreviewChain.
type PreviewChainResult struct {
	RequestTypeID string
	AmountYen     *int64
	Steps         []ResolvedStep
}

// ListParams controls server-side pagination, search, and whitelisted sorting.
type ListParams struct {
	Search string
	Sort   string
	Limit  int
	Offset int
}

// RequestTypePage holds a paginated slice of request types with total count.
type RequestTypePage struct {
	RequestTypes []RequestType
	Total        int
	Limit        int
	Offset       int
}

// CreateRequestTypeInput defines validated input for creating a request type.
type CreateRequestTypeInput struct {
	Code          string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	AmountPolicy  AmountPolicy
	FieldDefs     []FieldDef
	IsActive      bool
}

// UpdateRequestTypeInput defines validated input for updating a request type.
type UpdateRequestTypeInput struct {
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	AmountPolicy  AmountPolicy
	FieldDefs     []FieldDef
	IsActive      bool
}

// Actor identifies the authenticated caller invoking a catalog service operation.
type Actor struct {
	UserID       string
	DepartmentID string
}

// AuditEntry describes an append-only audit event emitted by catalog mutations.
type AuditEntry struct {
	ActorID      string
	DepartmentID string
	EventType    string
	EntityType   string
	EntityID     string
	Metadata     map[string]any
}
