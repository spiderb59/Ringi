package testgen

import (
	"context"
	"fmt"
)

// LifecycleJourneySpec describes one canonical QA workflow scenario pattern.
type LifecycleJourneySpec struct {
	Code        string
	Name        string
	Title       string
	AmountYen   int64
	ActionCount int // 0=submitted, 1=first_approved, 2=fully_approved, -1=rejected, -2=returned, -3=returned_and_resubmitted, -4=withdrawn
}

// LifecycleRunner executes a single lifecycle journey using real domain entry points
// and returns the created request ID so the testdata ledger can record it for cleanup.
type LifecycleRunner interface {
	RunLifecycleJourney(ctx context.Context, spec LifecycleJourneySpec) (requestID string, err error)
}

// LifecycleEntityType is the testdata_records entity_type for generated requests.
const LifecycleEntityType = "request"

// DefaultLifecycleJourneys returns the canonical P1-P7 and P10 workflow scenarios.
func DefaultLifecycleJourneys() []LifecycleJourneySpec {
	return []LifecycleJourneySpec{
		{Code: "P1", Name: "Submitted request", Title: "QA P1 Submitted Request", AmountYen: 50_000, ActionCount: 0},
		{Code: "P2", Name: "First approval completed", Title: "QA P2 First Approval", AmountYen: 150_000, ActionCount: 1},
		{Code: "P3", Name: "Fully approved request", Title: "QA P3 Fully Approved", AmountYen: 150_000, ActionCount: 2},
		{Code: "P4", Name: "Rejected request", Title: "QA P4 Rejected", AmountYen: 50_000, ActionCount: -1},
		{Code: "P5", Name: "Returned request", Title: "QA P5 Returned", AmountYen: 150_000, ActionCount: -2},
		{Code: "P6", Name: "Returned and resubmitted request", Title: "QA P6 Returned & Resubmitted", AmountYen: 150_000, ActionCount: -3},
		{Code: "P7", Name: "Withdrawn request", Title: "QA P7 Withdrawn", AmountYen: 50_000, ActionCount: -4},
		{Code: "P10", Name: "Amount-rule threshold request", Title: "QA P10 Amount Rule", AmountYen: 100_000, ActionCount: 0},
	}
}

// RegisterLifecycleJourneys registers P1-P7 and P10 into reg, delegating execution
// to runner and stamping every generated request ID into testdata_records.
func RegisterLifecycleJourneys(reg *Registry, runner LifecycleRunner) {
	if reg == nil || runner == nil {
		return
	}
	for _, spec := range DefaultLifecycleJourneys() {
		sc := spec
		reg.Register(Journey{
			Code: sc.Code,
			Name: sc.Name,
			Run: func(ctx context.Context, jctx JourneyContext) error {
				reqID, err := runner.RunLifecycleJourney(ctx, sc)
				if err != nil {
					return fmt.Errorf("journey %s: %w", sc.Code, err)
				}
				if reqID != "" {
					if err := jctx.Record(ctx, LifecycleEntityType, reqID); err != nil {
						return fmt.Errorf("record journey %s request %s: %w", sc.Code, reqID, err)
					}
				}
				return nil
			},
		})
	}
}
