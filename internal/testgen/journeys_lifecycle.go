package testgen

import (
	"context"
	"fmt"
)

// LifecycleJourneySpec describes one canonical QA workflow scenario pattern (P1-P10).
type LifecycleJourneySpec struct {
	Code        string
	Name        string
	Title       string
	AmountYen   int64
	ActionCount int // 0=submitted, 1=first_approved, 2=fully_approved, -1=rejected, -2=returned, -3=returned_and_resubmitted, -4=withdrawn, 8=delegated_proxy, 9=stale_step
}

// LifecycleRunner executes a single lifecycle journey using real domain entry points
// and returns the created request ID so the testdata ledger can record it for cleanup.
type LifecycleRunner interface {
	RunLifecycleJourney(ctx context.Context, spec LifecycleJourneySpec) (requestID string, err error)
}

// Ledger entity_type constants recorded in testdata_records for children-first batch cleanup.
const (
	EntityTypeDelegation  = "delegation"
	LifecycleEntityType   = "request"
	EntityTypeRequestType = "request_type"
	EntityTypeUser        = "user"
	EntityTypeRole        = "role"
	EntityTypeDepartment  = "department"
)

// DefaultLifecycleJourneys returns the canonical P1-P10 workflow scenarios in deterministic order.
func DefaultLifecycleJourneys() []LifecycleJourneySpec {
	return []LifecycleJourneySpec{
		{Code: string(PatternP1), Name: "Submitted request", Title: "[DEMO-P1] 大阪顧客訪問 新幹線・宿泊費精算", AmountYen: 48_000, ActionCount: 0},
		{Code: string(PatternP2), Name: "First approval completed", Title: "[DEMO-P2] 営業支援CRM年間ライセンス契約", AmountYen: 180_000, ActionCount: 1},
		{Code: string(PatternP3), Name: "Fully approved request", Title: "[DEMO-P3] 検証環境クラウドGPUインスタンス調達", AmountYen: 240_000, ActionCount: 2},
		{Code: string(PatternP4), Name: "Rejected request", Title: "[DEMO-P4] 懇親会飲食費精算（事前承認なし）", AmountYen: 65_000, ActionCount: -1},
		{Code: string(PatternP5), Name: "Returned request", Title: "[DEMO-P5] 展示会ブース設営業務委託", AmountYen: 150_000, ActionCount: -2},
		{Code: string(PatternP6), Name: "Returned and resubmitted request", Title: "[DEMO-P6] 法人向け提案資料デザイン外注", AmountYen: 160_000, ActionCount: -3},
		{Code: string(PatternP7), Name: "Withdrawn request", Title: "[DEMO-P7] 夏季有給休暇申請（日程変更前）", AmountYen: 0, ActionCount: -4},
		{Code: string(PatternP8), Name: "Delegated proxy approval step", Title: "[DEMO-P8] 名古屋支社出張交通費精算（代理承認）", AmountYen: 55_000, ActionCount: 8},
		{Code: string(PatternP9), Name: "Stale step (> 72h reminder)", Title: "[DEMO-P9] カスタマーサポートシフト調整休暇申請（滞留）", AmountYen: 0, ActionCount: 9},
		{Code: string(PatternP10), Name: "Amount-rule threshold request", Title: "[DEMO-P10] 四半期顧客セミナー会場費（10万円閾値）", AmountYen: 100_000, ActionCount: 0},
	}
}

// RegisterLifecycleJourneys registers P1-P10 into reg, delegating execution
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
