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
	db, orgSt, _ := newTestStores(t)

	// 1. Default fallback when system_meta has no org.tier_labels row.
	initial, err := orgSt.GetResolvedTierLabels(ctx)
	if err != nil {
		t.Fatalf("GetResolvedTierLabels(empty) error = %v", err)
	}
	if diff := cmp.Diff(org.DefaultTierLabels(), initial); diff != "" {
		t.Fatalf("default tier labels mismatch (-want +got):\n%s", diff)
	}

	// 2. Partial override saves trimmed persisted overrides under TierLabelsMetaKey and logs audit event.
	persisted, err := orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.TierManager: {JA: " マネージャー "},
	}, "")
	if err != nil {
		t.Fatalf("SaveTierLabelOverrides() error = %v", err)
	}
	wantPersisted := map[org.Tier]org.TierLabel{
		org.TierManager: {JA: "マネージャー", EN: ""},
	}
	if diff := cmp.Diff(wantPersisted, persisted); diff != "" {
		t.Fatalf("persisted overrides mismatch (-want +got):\n%s", diff)
	}
	if _, ok := db.meta[TierLabelsMetaKey]; !ok {
		t.Fatalf("expected system_meta[%q] to be written", TierLabelsMetaKey)
	}
	loadedOverrides, err := orgSt.GetTierLabelOverrides(ctx)
	if err != nil {
		t.Fatalf("GetTierLabelOverrides(after save) error = %v", err)
	}
	if diff := cmp.Diff(wantPersisted, loadedOverrides); diff != "" {
		t.Fatalf("reloaded overrides mismatch (-want +got):\n%s", diff)
	}
	loaded, err := orgSt.GetResolvedTierLabels(ctx)
	if err != nil {
		t.Fatalf("GetResolvedTierLabels(after save) error = %v", err)
	}
	if loaded[org.TierManager].JA != "マネージャー" || loaded[org.TierManager].EN != "Manager" {
		t.Fatalf("resolved manager labels = %+v, want JA=マネージャー EN=Manager", loaded[org.TierManager])
	}

	// 3. Invalid override (unknown tier or control char) fails validation without mutating system_meta or audit log.
	auditBefore := len(db.audits)
	metaBefore := db.meta[TierLabelsMetaKey]
	var valErr *org.ValidationError
	_, err = orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.Tier("executive"): {JA: "役員", EN: "Executive"},
	}, "")
	if !errors.As(err, &valErr) {
		t.Fatalf("SaveTierLabelOverrides(invalid tier) error = %v, want *org.ValidationError", err)
	}
	if _, err = orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.TierManager: {EN: "Bad\nLabel"},
	}, ""); !errors.As(err, &valErr) {
		t.Fatalf("SaveTierLabelOverrides(newline) error = %v, want *org.ValidationError", err)
	}
	if len(db.audits) != auditBefore || db.meta[TierLabelsMetaKey] != metaBefore {
		t.Fatalf("rejected SaveTierLabelOverrides mutated state (audits %d->%d)", auditBefore, len(db.audits))
	}
}
