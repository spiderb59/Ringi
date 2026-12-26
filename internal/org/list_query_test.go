package org_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/org"
)

func TestParseListParams(t *testing.T) {
	t.Parallel()
	allowed := []string{"email", "-email", "name", "-name"}

	cases := []struct {
		name      string
		limit     string
		offset    string
		search    string
		sort      string
		wantLimit int
		wantOff   int
		wantSrch  string
		wantSort  string
		wantField string
	}{
		{
			name:      "defaults when empty",
			wantLimit: org.DefaultListLimit,
			wantOff:   0,
			wantSort:  "email",
		},
		{
			name:      "valid explicit params",
			limit:     "50",
			offset:    "20",
			search:    "  Alice  ",
			sort:      "-name",
			wantLimit: 50,
			wantOff:   20,
			wantSrch:  "Alice",
			wantSort:  "-name",
		},
		{
			name:      "max limit 100 accepted",
			limit:     "100",
			wantLimit: 100,
			wantSort:  "email",
		},
		{
			name:      "limit zero rejected",
			limit:     "0",
			wantField: "limit",
		},
		{
			name:      "limit 101 rejected",
			limit:     "101",
			wantField: "limit",
		},
		{
			name:      "limit non-numeric rejected",
			limit:     "abc",
			wantField: "limit",
		},
		{
			name:      "offset negative rejected",
			offset:    "-1",
			wantField: "offset",
		},
		{
			name:      "offset non-numeric rejected",
			offset:    "xyz",
			wantField: "offset",
		},
		{
			name:      "search 100 Japanese runes accepted",
			search:    strings.Repeat("あ", 100),
			wantLimit: org.DefaultListLimit,
			wantSrch:  strings.Repeat("あ", 100),
			wantSort:  "email",
		},
		{
			name:      "search 101 runes rejected",
			search:    strings.Repeat("a", 101),
			wantField: "search",
		},
		{
			name:      "invalid sort rejected",
			sort:      "password_hash",
			wantField: "sort",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := org.ParseListParams(tc.limit, tc.offset, tc.search, tc.sort, allowed, "email")
			if tc.wantField != "" {
				var valErr *org.ValidationError
				if !errors.As(err, &valErr) {
					t.Fatalf("ParseListParams() error = %v, want *org.ValidationError", err)
				}
				if valErr.Field != tc.wantField {
					t.Fatalf("ValidationError.Field = %q, want %q", valErr.Field, tc.wantField)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseListParams() unexpected error = %v", err)
			}
			if got.Limit != tc.wantLimit || got.Offset != tc.wantOff || got.Search != tc.wantSrch || got.Sort != tc.wantSort {
				t.Fatalf("ParseListParams() = %+v, want limit=%d offset=%d search=%q sort=%q", got, tc.wantLimit, tc.wantOff, tc.wantSrch, tc.wantSort)
			}
		})
	}
}

func TestEscapeILIKE(t *testing.T) {
	t.Parallel()
	if got := org.EscapeILIKE(`100%_a\b`); got != `100\%\_a\\b` {
		t.Fatalf("EscapeILIKE() = %q, want %q", got, `100\%\_a\\b`)
	}
}
