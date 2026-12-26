package reqid_test

import (
	"context"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/reqid"
)

func TestNew_ProducesCanonicalUUIDv4(t *testing.T) {
	t.Parallel()

	seen := make(map[string]struct{}, 64)
	for range 64 {
		id := reqid.New()
		got, ok := reqid.Parse(id)
		if !ok {
			t.Fatalf("New() = %q, failed Parse", id)
		}
		if got != id {
			t.Fatalf("New() = %q is not canonical lowercase %q", id, got)
		}
		if id[14] != '4' {
			t.Fatalf("New() = %q version nibble = %q, want '4'", id, id[14])
		}
		switch id[19] {
		case '8', '9', 'a', 'b':
		default:
			t.Fatalf("New() = %q variant nibble = %q, want one of 8,9,a,b", id, id[19])
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("New() returned duplicate UUID %q", id)
		}
		seen[id] = struct{}{}
	}
}

func TestParse_AcceptsOnlyCanonical36CharHexUUID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		input  string
		want   string
		wantOK bool
	}{
		{
			name:   "lowercase valid",
			input:  "550e8400-e29b-41d4-a716-446655440000",
			want:   "550e8400-e29b-41d4-a716-446655440000",
			wantOK: true,
		},
		{
			name:   "uppercase canonical normalized to lowercase",
			input:  "550E8400-E29B-41D4-A716-446655440000",
			want:   "550e8400-e29b-41d4-a716-446655440000",
			wantOK: true,
		},
		{
			name:   "mixed case normalized to lowercase",
			input:  "550e8400-E29B-41d4-A716-446655440000",
			want:   "550e8400-e29b-41d4-a716-446655440000",
			wantOK: true,
		},
		{
			name:   "empty string",
			input:  "",
			wantOK: false,
		},
		{
			name:   "braced uuid",
			input:  "{550e8400-e29b-41d4-a716-446655440000}",
			wantOK: false,
		},
		{
			name:   "urn prefix",
			input:  "urn:uuid:550e8400-e29b-41d4-a716-446655440000",
			wantOK: false,
		},
		{
			name:   "32 hex without hyphens",
			input:  "550e8400e29b41d4a716446655440000",
			wantOK: false,
		},
		{
			name:   "uppercase with leading and trailing spaces",
			input:  " 550E8400-E29B-41D4-A716-446655440000 ",
			wantOK: false,
		},
		{
			name:   "37 chars trailing char",
			input:  "550e8400-e29b-41d4-a716-446655440000x",
			wantOK: false,
		},
		{
			name:   "non-hex char",
			input:  "550e8400-e29b-41d4-a716-44665544000g",
			wantOK: false,
		},
		{
			name:   "misplaced hyphen",
			input:  "550e8400e-29b-41d4-a716-446655440000",
			wantOK: false,
		},
		{
			name:   "newline injection",
			input:  "550e8400-e29b-41d4-a716-446655440000\n",
			wantOK: false,
		},
		{
			name:   "oversized garbage",
			input:  strings.Repeat("a", 256),
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := reqid.Parse(tc.input)
			if ok != tc.wantOK {
				t.Fatalf("Parse(%q) ok = %v, want %v (got=%q)", tc.input, ok, tc.wantOK, got)
			}
			if got != tc.want {
				t.Fatalf("Parse(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestContextRoundTrip(t *testing.T) {
	t.Parallel()

	if got := reqid.FromContext(context.Background()); got != "" {
		t.Fatalf("FromContext(empty) = %q, want empty", got)
	}

	const id = "550e8400-e29b-41d4-a716-446655440000"
	ctx := reqid.WithID(context.Background(), id)
	if got := reqid.FromContext(ctx); got != id {
		t.Fatalf("FromContext(WithID) = %q, want %q", got, id)
	}
}
