package workflow

import "github.com/spiderb59/ringi/internal/org"

// CanView enforces the Ringi IDOR visibility policy across drafts, department chains,
// explicit step chains, watchers/CC, and auditor read-all permissions.
func CanView(actor Actor, req Request, applicantTier org.Tier, steps []StepInstance, watchers []Watcher) bool {
	if req.Status == StatusDraft {
		return actor.UserID == req.ApplicantID
	}
	if actor.UserID == req.ApplicantID {
		return true
	}
	if actor.HasPermission(PermRequestsReadAllSubmitted) {
		return true
	}
	if isStepAssignee(actor.UserID, steps) {
		return true
	}
	if isWatcher(actor.UserID, watchers) {
		return true
	}
	if actor.DepartmentID == req.DepartmentID && actor.Tier.Rank() > applicantTier.Rank() {
		return true
	}
	return false
}

// CanActOnStep validates that actor is permitted to approve, return, or reject step
// (either directly as AssigneeUserID or via a verified active delegation when proxyAllowed is true).
func CanActOnStep(actor Actor, req Request, step StepInstance, proxyAllowed bool) error {
	if req.Status != StatusInReview || step.Status != StepStatusActive {
		return ErrConflict
	}
	if !actor.HasPermission(PermStepsActAssigned) {
		return ErrForbidden
	}
	if actor.UserID == req.ApplicantID {
		return ErrForbidden
	}
	if actor.UserID != step.AssigneeUserID && !proxyAllowed {
		return ErrForbidden
	}
	return nil
}

// CanManageWatchers reports whether the actor may add or remove watchers on the request.
func CanManageWatchers(actor Actor, req Request, applicantTier org.Tier, steps []StepInstance) bool {
	if actor.UserID == req.ApplicantID {
		return true
	}
	if req.Status == StatusDraft {
		return false
	}
	if isStepAssignee(actor.UserID, steps) {
		return true
	}
	return actor.DepartmentID == req.DepartmentID && actor.Tier.Rank() > applicantTier.Rank()
}

// CanComment reports whether the actor may post a discussion comment on a submitted request.
// Pure auditors (requests:read_all_submitted only) remain read-only.
func CanComment(actor Actor, req Request, applicantTier org.Tier, steps []StepInstance, watchers []Watcher) bool {
	if req.Status == StatusDraft {
		return false
	}
	if actor.UserID == req.ApplicantID ||
		isStepAssignee(actor.UserID, steps) ||
		isWatcher(actor.UserID, watchers) ||
		(actor.DepartmentID == req.DepartmentID && actor.Tier.Rank() > applicantTier.Rank()) {
		return true
	}
	return false
}

func isStepAssignee(userID string, steps []StepInstance) bool {
	for _, st := range steps {
		if st.AssigneeUserID == userID {
			return true
		}
		if st.ActedByUserID != nil && *st.ActedByUserID == userID {
			return true
		}
	}
	return false
}

func isWatcher(userID string, watchers []Watcher) bool {
	for _, w := range watchers {
		if w.UserID == userID {
			return true
		}
	}
	return false
}
