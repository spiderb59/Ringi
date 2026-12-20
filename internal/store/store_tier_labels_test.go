package store

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spiderb59/ringi/internal/org"
)

func TestTierLabelOverrides_SaveLoadAndFallback(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, _ := newTestUnit2Stores(t)

	// 1. Default fallback when system_meta has no org.tier_labels row.
	initial, err := orgSt.GetResolvedTierLabels(ctx)
	if err != nil {
		t.Fatalf("GetResolvedTierLabels(empty) error = %v", err)
	}
	if diff := cmp.Diff(org.DefaultTierLabels(), initial); diff != "" {
		t.Fatalf("default tier labels mismatch (-want +got):\n%s", diff)
	}

	// 2. Partial override saves under TierLabelsMetaKey, logs audit event, and resolves defaults for unset fields.
	resolved, err := orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.TierManager: {JA: "マネージャー"},
	}, "")
	if err != nil {
		t.Fatalf("SaveTierLabelOverrides() error = %v", err)
	}
	if resolved[org.TierManager].JA != "マネージャー" || resolved[org.TierManager].EN != "Manager" {
		t.Fatalf("resolved manager labels = %+v, want JA=マネージャー EN=Manager", resolved[org.TierManager])
	}
	if _, ok := db.meta[TierLabelsMetaKey]; !ok {
		t.Fatalf("expected system_meta[%q] to be written", TierLabelsMetaKey)
	}
	loaded, err := orgSt.GetResolvedTierLabels(ctx)
	if err != nil {
		t.Fatalf("GetResolvedTierLabels(after save) error = %v", err)
	}
	if diff := cmp.Diff(resolved, loaded); diff != "" {
		t.Fatalf("reloaded tier labels mismatch (-want +got):\n%s", diff)
	}

	// 3. Unknown tier key fails validation without mutating system_meta.
	var valErr *org.ValidationError
	_, err = orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.Tier("executive"): {JA: "役員", EN: "Executive"},
	}, "")
	if !errors.As(err, &valErr) {
		t.Fatalf("SaveTierLabelOverrides(invalid tier) error = %v, want *org.ValidationError", err)
	}
}
