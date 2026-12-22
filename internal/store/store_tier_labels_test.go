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

	// 2. Partial override saves trimmed persisted overrides under TierLabelsMetaKey and increments version.
	persisted, version, err := orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.TierManager: {JA: " マネージャー "},
	}, 1, "")
	if err != nil {
		t.Fatalf("SaveTierLabelOverrides() error = %v", err)
	}
	if version != 2 {
		t.Fatalf("version = %d, want 2", version)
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
	loadedOverrides, loadedVersion, err := orgSt.GetTierLabelOverrides(ctx)
	if err != nil {
		t.Fatalf("GetTierLabelOverrides(after save) error = %v", err)
	}
	if loadedVersion != 2 {
		t.Fatalf("loadedVersion = %d, want 2", loadedVersion)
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

	// 3. Stale version returns TierLabelsConflictError with no DB or audit write.
	auditBefore := len(db.audits)
	metaBefore := db.meta[TierLabelsMetaKey]
	var conflictErr *org.TierLabelsConflictError
	if _, _, err = orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.TierManager: {EN: "Stale"},
	}, 1, ""); !errors.As(err, &conflictErr) || conflictErr.CurrentVersion != 2 {
		t.Fatalf("stale SaveTierLabelOverrides() error = %v, want *org.TierLabelsConflictError(current=2)", err)
	}
	if len(db.audits) != auditBefore || db.meta[TierLabelsMetaKey] != metaBefore {
		t.Fatalf("stale SaveTierLabelOverrides mutated state (audits %d->%d)", auditBefore, len(db.audits))
	}

	// 4. Invalid override (unknown tier or control char) fails validation without mutating system_meta or audit log.
	var valErr *org.ValidationError
	_, _, err = orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.Tier("executive"): {JA: "役員", EN: "Executive"},
	}, 2, "")
	if !errors.As(err, &valErr) {
		t.Fatalf("SaveTierLabelOverrides(invalid tier) error = %v, want *org.ValidationError", err)
	}
	if _, _, err = orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.TierManager: {EN: "Bad\nLabel"},
	}, 2, ""); !errors.As(err, &valErr) {
		t.Fatalf("SaveTierLabelOverrides(newline) error = %v, want *org.ValidationError", err)
	}
	if len(db.audits) != auditBefore || db.meta[TierLabelsMetaKey] != metaBefore {
		t.Fatalf("rejected SaveTierLabelOverrides mutated state (audits %d->%d)", auditBefore, len(db.audits))
	}
}
