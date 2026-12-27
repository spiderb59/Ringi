// Package catalog implements request-type configuration and data-driven approval chain resolution.
package catalog

import (
	"slices"
	"strings"
	"unicode/utf8"
)

var validFieldKinds = map[string]bool{
	"text":     true,
	"textarea": true,
	"date":     true,
	"number":   true,
	"select":   true,
}

// ValidateAmountPolicy enforces request-type amount rules and forbids negative Yen.
func ValidateAmountPolicy(policy AmountPolicy, amountYen *int64) error {
	switch policy {
	case AmountPolicyRequired:
		if amountYen == nil {
			return &ValidationError{Field: "amount_yen", Message: "amount is required for this request type"}
		}
		if *amountYen < 0 {
			return &ValidationError{Field: "amount_yen", Message: "amount must be non-negative"}
		}
		return nil
	case AmountPolicyOptional:
		if amountYen != nil && *amountYen < 0 {
			return &ValidationError{Field: "amount_yen", Message: "amount must be non-negative"}
		}
		return nil
	case AmountPolicyNone:
		if amountYen != nil {
			return &ValidationError{Field: "amount_yen", Message: "amount is not allowed for this request type"}
		}
		return nil
	default:
		return &ValidationError{Field: "amount_policy", Message: "must be one of required, optional, none"}
	}
}

// ValidateFieldDefs checks structured request-type field definitions.
func ValidateFieldDefs(defs []FieldDef) error {
	seen := make(map[string]bool, len(defs))
	for _, def := range defs {
		key := strings.TrimSpace(def.Key)
		if key == "" || key != def.Key || utf8.RuneCountInString(key) > MaxFieldKeyRunes {
			return &ValidationError{Field: "field_defs.key", Message: "must be non-empty, trimmed, and at most 64 characters"}
		}
		if seen[key] {
			return &ValidationError{Field: "field_defs.key", Message: "duplicate field key"}
		}
		seen[key] = true
		if strings.TrimSpace(def.LabelJA) == "" {
			return &ValidationError{Field: "field_defs.label_ja", Message: "is required"}
		}
		if strings.TrimSpace(def.LabelEN) == "" {
			return &ValidationError{Field: "field_defs.label_en", Message: "is required"}
		}
		if !validFieldKinds[def.Kind] {
			return &ValidationError{Field: "field_defs.kind", Message: "unsupported field kind"}
		}
		if def.Kind == "select" && len(def.Options) == 0 {
			return &ValidationError{Field: "field_defs.options", Message: "select fields require at least one option"}
		}
	}
	return nil
}

// ValidateStepInputs checks ordered workflow step definitions before atomic replacement.
func ValidateStepInputs(steps []WorkflowStepInput) error {
	if len(steps) > MaxWorkflowSteps {
		return &ValidationError{Field: "steps", Message: "exceeds maximum allowed workflow steps"}
	}
	for _, step := range steps {
		if strings.TrimSpace(step.NameJA) == "" {
			return &ValidationError{Field: "steps.name_ja", Message: "is required"}
		}
		if strings.TrimSpace(step.NameEN) == "" {
			return &ValidationError{Field: "steps.name_en", Message: "is required"}
		}
		if step.MinAmountYen != nil && *step.MinAmountYen < 0 {
			return &ValidationError{Field: "steps.min_amount_yen", Message: "must be non-negative"}
		}
		switch step.TargetKind {
		case TargetKindUser:
			if step.TargetUserID == nil || strings.TrimSpace(*step.TargetUserID) == "" || step.TargetRole != "" {
				return &ValidationError{Field: "steps.target_user_id", Message: "user target requires target_user_id and empty target_role"}
			}
		case TargetKindRole:
			if step.TargetUserID != nil && strings.TrimSpace(*step.TargetUserID) != "" {
				return &ValidationError{Field: "steps.target_user_id", Message: "role target must not specify target_user_id"}
			}
			switch step.TargetRole {
			case TargetRoleSectionChief, TargetRoleDepartmentHead, TargetRoleFinanceApprover:
			default:
				return &ValidationError{Field: "steps.target_role", Message: "unsupported role target"}
			}
		default:
			return &ValidationError{Field: "steps.target_kind", Message: "must be user or role"}
		}
	}
	return nil
}

// ResolveChain evaluates ordered workflow steps against the caller's department leadership,
// finance approvers, and amount_yen threshold rules, enforcing strict Q2=B self-approval ban.
func ResolveChain(
	applicant Applicant,
	leaders DepartmentLeaders,
	financeApprovers []Approver,
	usersByID map[string]Approver,
	steps []WorkflowStep,
	policy AmountPolicy,
	amountYen *int64,
) ([]ResolvedStep, error) {
	if err := ValidateAmountPolicy(policy, amountYen); err != nil {
		return nil, err
	}

	ordered := slices.Clone(steps)
	slices.SortFunc(ordered, func(a, b WorkflowStep) int {
		return a.Position - b.Position
	})

	resolved := make([]ResolvedStep, 0, len(ordered))
	for _, step := range ordered {
		if step.MinAmountYen != nil {
			if amountYen == nil || *amountYen < *step.MinAmountYen {
				continue
			}
		}

		approver, err := resolveStepApprover(step, leaders, financeApprovers, usersByID)
		if err != nil {
			return nil, err
		}
		if approver.ID == applicant.ID {
			return nil, ErrSelfApproval
		}

		var minCopy *int64
		if step.MinAmountYen != nil {
			v := *step.MinAmountYen
			minCopy = &v
		}
		resolved = append(resolved, ResolvedStep{
			Position:       step.Position,
			NameJA:         step.NameJA,
			NameEN:         step.NameEN,
			TargetKind:     step.TargetKind,
			TargetRole:     step.TargetRole,
			MinAmountYen:   minCopy,
			ApproverUserID: approver.ID,
			ApproverNameJA: approver.DisplayNameJA,
			ApproverNameEN: approver.DisplayNameEN,
		})
	}
	return resolved, nil
}

func resolveStepApprover(
	step WorkflowStep,
	leaders DepartmentLeaders,
	financeApprovers []Approver,
	usersByID map[string]Approver,
) (Approver, error) {
	switch step.TargetKind {
	case TargetKindUser:
		if step.TargetUserID == nil {
			return Approver{}, ErrNoEligibleApprover
		}
		u, ok := usersByID[*step.TargetUserID]
		if !ok || !u.IsActive {
			return Approver{}, ErrNoEligibleApprover
		}
		return u, nil
	case TargetKindRole:
		switch step.TargetRole {
		case TargetRoleSectionChief:
			return pickLeader(leaders.PrimarySectionChiefID, leaders.SectionChiefs, usersByID)
		case TargetRoleDepartmentHead:
			return pickLeader(leaders.PrimaryDepartmentHeadID, leaders.DepartmentHeads, usersByID)
		case TargetRoleFinanceApprover:
			return pickDeterministicActive(financeApprovers)
		default:
			return Approver{}, ErrNoEligibleApprover
		}
	default:
		return Approver{}, ErrNoEligibleApprover
	}
}

func pickLeader(primaryID string, candidates []Approver, usersByID map[string]Approver) (Approver, error) {
	if primaryID != "" {
		if u, ok := usersByID[primaryID]; ok && u.IsActive {
			return u, nil
		}
		for _, c := range candidates {
			if c.ID == primaryID && c.IsActive {
				return c, nil
			}
		}
	}
	return pickDeterministicActive(candidates)
}

func pickDeterministicActive(candidates []Approver) (Approver, error) {
	active := make([]Approver, 0, len(candidates))
	for _, c := range candidates {
		if c.IsActive {
			active = append(active, c)
		}
	}
	if len(active) == 0 {
		return Approver{}, ErrNoEligibleApprover
	}
	slices.SortFunc(active, func(a, b Approver) int {
		return strings.Compare(a.ID, b.ID)
	})
	return active[0], nil
}
