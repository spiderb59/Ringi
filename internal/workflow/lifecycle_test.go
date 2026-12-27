package workflow_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/workflow"
)

func TestValidateSubstantiveComment_UTF8Runes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "empty", input: "", wantErr: true},
		{name: "whitespace only", input: "   \t\n  ", wantErr: true},
		{name: "9 ascii chars", input: "123456789", wantErr: true},
		{name: "10 ascii chars", input: "1234567890", want: "1234567890"},
		{name: "9 japanese runes (27 bytes!)", input: "あいうえおかきくけ", wantErr: true},
		{name: "10 japanese runes", input: "あいうえおかきくけこ", want: "あいうえおかきくけこ"},
		{name: "9 runes with surrounding spaces", input: "  あいうえおかきくけ  ", wantErr: true},
		{name: "10 runes with surrounding spaces", input: "  あいうえおかきくけこ  ", want: "あいうえおかきくけこ"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := workflow.ValidateSubstantiveComment("comment", tc.input)
			if tc.wantErr {
				var ve *workflow.ValidationError
				if !errors.As(err, &ve) {
					t.Fatalf("expected ValidationError, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPlanResubmit_DirectResumeVsStructureChange(t *testing.T) {
	t.Parallel()

	prev := []workflow.StepInstance{
		{Position: 1, AssigneeUserID: "u-chief", Status: workflow.StepStatusApproved},
		{Position: 2, AssigneeUserID: "u-head", Status: workflow.StepStatusReturned},
		{Position: 3, AssigneeUserID: "u-fin", Status: workflow.StepStatusCancelled},
	}

	sameChain := []catalog.ResolvedStep{
		{Position: 1, NameJA: "課長", NameEN: "Chief", TargetKind: catalog.TargetKindRole, ApproverUserID: "u-chief"},
		{Position: 2, NameJA: "部長", NameEN: "Head", TargetKind: catalog.TargetKindRole, ApproverUserID: "u-head"},
		{Position: 3, NameJA: "経理", NameEN: "Finance", TargetKind: catalog.TargetKindRole, ApproverUserID: "u-fin"},
	}

	escalatedChain := []catalog.ResolvedStep{
		{Position: 1, NameJA: "課長", NameEN: "Chief", TargetKind: catalog.TargetKindRole, ApproverUserID: "u-chief"},
		{Position: 2, NameJA: "部長", NameEN: "Head", TargetKind: catalog.TargetKindRole, ApproverUserID: "u-head"},
		{Position: 3, NameJA: "経理", NameEN: "Finance", TargetKind: catalog.TargetKindRole, ApproverUserID: "u-fin"},
		{Position: 4, NameJA: "役員", NameEN: "Exec", TargetKind: catalog.TargetKindUser, ApproverUserID: "u-exec"},
	}

	t.Run("same chain structure resumes directly at returning step (Q1=B)", func(t *testing.T) {
		t.Parallel()
		statuses, activeIdx := workflow.PlanResubmitStatuses(prev, sameChain)
		want := []workflow.StepStatus{
			workflow.StepStatusApproved,
			workflow.StepStatusActive,
			workflow.StepStatusPending,
		}
		if diff := cmp.Diff(want, statuses); diff != "" {
			t.Fatalf("statuses mismatch (-want +got):\n%s", diff)
		}
		if activeIdx != 1 {
			t.Fatalf("activeIdx = %d, want 1", activeIdx)
		}
	})

	t.Run("changed chain structure restarts at step 1", func(t *testing.T) {
		t.Parallel()
		statuses, activeIdx := workflow.PlanResubmitStatuses(prev, escalatedChain)
		want := []workflow.StepStatus{
			workflow.StepStatusActive,
			workflow.StepStatusPending,
			workflow.StepStatusPending,
			workflow.StepStatusPending,
		}
		if diff := cmp.Diff(want, statuses); diff != "" {
			t.Fatalf("statuses mismatch (-want +got):\n%s", diff)
		}
		if activeIdx != 0 {
			t.Fatalf("activeIdx = %d, want 0", activeIdx)
		}
	})
}

func TestValidateFieldValues(t *testing.T) {
	t.Parallel()

	defs := []catalog.FieldDef{
		{Key: "purpose", LabelJA: "用途", LabelEN: "Purpose", Kind: "text", Required: true},
		{Key: "category", LabelJA: "分類", LabelEN: "Category", Kind: "select", Required: true, Options: []string{"travel", "software"}},
		{Key: "notes", LabelJA: "備考", LabelEN: "Notes", Kind: "textarea", Required: false},
	}

	tests := []struct {
		name    string
		values  map[string]any
		wantErr bool
	}{
		{name: "valid values", values: map[string]any{"purpose": "conference", "category": "travel"}},
		{name: "missing required text", values: map[string]any{"category": "travel"}, wantErr: true},
		{name: "empty required text", values: map[string]any{"purpose": "   ", "category": "travel"}, wantErr: true},
		{name: "disallowed select option", values: map[string]any{"purpose": "laptop", "category": "hardware"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := workflow.ValidateFieldValues(defs, tc.values)
			if tc.wantErr {
				var ve *workflow.ValidationError
				if !errors.As(err, &ve) {
					t.Fatalf("expected ValidationError, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
