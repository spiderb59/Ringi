package workflow

import (
	"slices"
	"strings"

	"github.com/spiderb59/ringi/internal/catalog"
)

// ValidateFieldValues checks submitted request field_values against the request type's field_defs.
func ValidateFieldValues(defs []catalog.FieldDef, values map[string]any) error {
	for _, def := range defs {
		raw, exists := values[def.Key]
		if !exists || raw == nil {
			if def.Required {
				return &ValidationError{Field: "field_values." + def.Key, Message: "is required"}
			}
			continue
		}
		switch def.Kind {
		case "text", "textarea", "date":
			s, ok := raw.(string)
			if !ok {
				return &ValidationError{Field: "field_values." + def.Key, Message: "must be a string"}
			}
			if def.Required && strings.TrimSpace(s) == "" {
				return &ValidationError{Field: "field_values." + def.Key, Message: "is required"}
			}
		case "number":
			switch raw.(type) {
			case float64, int, int64:
			default:
				return &ValidationError{Field: "field_values." + def.Key, Message: "must be a number"}
			}
		case "select":
			s, ok := raw.(string)
			if !ok {
				return &ValidationError{Field: "field_values." + def.Key, Message: "must be a string"}
			}
			if !slices.Contains(def.Options, s) {
				return &ValidationError{Field: "field_values." + def.Key, Message: "must match one of the allowed options"}
			}
		}
	}
	return nil
}

// PlanResubmitStatuses computes the initial step statuses and active step index for a resubmission.
// Per Q1=B: when the newly resolved chain has the exact same structure (same length, positions, and
// assignees) as the previous cycle, already-approved steps prior to the returning step stay approved
// and review resumes directly at the returning step. Otherwise, review restarts at step 1.
func PlanResubmitStatuses(prevCycleSteps []StepInstance, nextResolved []catalog.ResolvedStep) ([]StepStatus, int) {
	statuses := make([]StepStatus, len(nextResolved))
	for i := range statuses {
		statuses[i] = StepStatusPending
	}
	if len(nextResolved) == 0 {
		return statuses, -1
	}

	returnIdx := -1
	if len(prevCycleSteps) == len(nextResolved) {
		sameStructure := true
		for i := range nextResolved {
			if prevCycleSteps[i].Position != nextResolved[i].Position ||
				prevCycleSteps[i].AssigneeUserID != nextResolved[i].ApproverUserID {
				sameStructure = false
				break
			}
			if prevCycleSteps[i].Status == StepStatusReturned {
				returnIdx = i
			}
		}
		if sameStructure && returnIdx >= 0 {
			for i := 0; i < returnIdx; i++ {
				statuses[i] = StepStatusApproved
			}
			statuses[returnIdx] = StepStatusActive
			return statuses, returnIdx
		}
	}

	statuses[0] = StepStatusActive
	return statuses, 0
}

// NormalizeListParams validates pagination limits for workflow list endpoints (Rule #9).
func NormalizeListParams(raw ListParams) (ListParams, error) {
	limit := raw.Limit
	if limit == 0 {
		limit = DefaultListLimit
	}
	if limit < 1 || limit > MaxListLimit {
		return ListParams{}, &ValidationError{Field: "limit", Message: "must be between 1 and 100"}
	}
	if raw.Offset < 0 {
		return ListParams{}, &ValidationError{Field: "offset", Message: "must be non-negative"}
	}
	status := strings.TrimSpace(raw.Status)
	if status != "" {
		switch RequestStatus(status) {
		case StatusDraft, StatusInReview, StatusReturned, StatusApproved, StatusRejected, StatusWithdrawn:
		default:
			return ListParams{}, &ValidationError{Field: "status", Message: "invalid request status"}
		}
	}
	return ListParams{
		Status:        status,
		RequestTypeID: strings.TrimSpace(raw.RequestTypeID),
		Limit:         limit,
		Offset:        raw.Offset,
	}, nil
}
