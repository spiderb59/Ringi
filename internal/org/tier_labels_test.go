package org_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/org"
)

func TestValidateTierLabelOverrides(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		overrides map[org.Tier]org.TierLabel
		wantField string
	}{
		{
			name:      "empty map accepted",
			overrides: map[org.Tier]org.TierLabel{},
		},
		{
			name: "both languages empty accepted",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {JA: "  ", EN: ""},
			},
		},
		{
			name: "40 Japanese characters accepted (120 UTF-8 bytes)",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {JA: strings.Repeat("あ", 40), EN: "Team Lead"},
			},
		},
		{
			name: "41 Japanese characters rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {JA: strings.Repeat("あ", 41), EN: "Team Lead"},
			},
			wantField: "manager.ja",
		},
		{
			name: "41 ASCII characters rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierEmployee: {EN: strings.Repeat("a", 41)},
			},
			wantField: "employee.en",
		},
		{
			name: "embedded newline rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {EN: "Team\nLead"},
			},
			wantField: "manager.en",
		},
		{
			name: "embedded tab rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {EN: "Team\tLead"},
			},
			wantField: "manager.en",
		},
		{
			name: "NUL byte rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierDepartmentHead: {JA: "部\x00長"},
			},
			wantField: "department_head.ja",
		},
		{
			name: "bidi override U+202E rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {EN: "Lead\u202eOverride"},
			},
			wantField: "manager.en",
		},
		{
			name: "zero-width space U+200B rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierEmployee: {JA: "社員\u200b"},
			},
			wantField: "employee.ja",
		},
		{
			name: "line separator U+2028 rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {EN: "Lead\u2028Line"},
			},
			wantField: "manager.en",
		},
		{
			name: "paragraph separator U+2029 rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.TierDepartmentHead: {JA: "部長\u2029段落"},
			},
			wantField: "department_head.ja",
		},
		{
			name: "unknown tier rejected",
			overrides: map[org.Tier]org.TierLabel{
				org.Tier("executive"): {JA: "役員", EN: "Executive"},
			},
			wantField: "tier_labels",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := org.ValidateTierLabelOverrides(tc.overrides)
			if tc.wantField == "" {
				if err != nil {
					t.Fatalf("ValidateTierLabelOverrides() unexpected error = %v", err)
				}
				return
			}
			var valErr *org.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("ValidateTierLabelOverrides() error = %v, want *org.ValidationError", err)
			}
			if valErr.Field != tc.wantField {
				t.Fatalf("ValidationError.Field = %q, want %q (msg=%q)", valErr.Field, tc.wantField, valErr.Message)
			}
		})
	}
}
