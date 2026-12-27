package audit

import (
	"bytes"
	"strings"
	"testing"
)

func TestSanitizeCSVCell(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"normal text", "normal text"},
		{"=SUM(A1:A2)", "'=SUM(A1:A2)"},
		{"+1+1", "'+1+1"},
		{"-cmd", "'-cmd"},
		{"@exec", "'@exec"},
		{"\tleading tab", "'\tleading tab"},
		{"\rleading cr", "'\rleading cr"},
		{"日本語テキスト", "日本語テキスト"},
	}
	for _, tc := range cases {
		if got := SanitizeCSVCell(tc.in); got != tc.want {
			t.Fatalf("SanitizeCSVCell(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWriteCSV_HasUTF8BOMAndSanitizes(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := WriteCSV(&buf, []EventRow{{
		PublicID:     "pub-1",
		OccurredAt:   "2026-12-28T00:00:00Z",
		ActorKind:    "user",
		EventType:    "request.submitted",
		EntityType:   "request",
		EntityID:     "req-1",
		MetadataJSON: `=cmd|' /C calc'!A0`,
	}})
	if err != nil {
		t.Fatalf("WriteCSV error: %v", err)
	}
	out := buf.Bytes()
	if !bytes.HasPrefix(out, UTF8BOM) {
		t.Fatal("expected UTF-8 BOM prefix")
	}
	if !strings.Contains(string(out), "'=cmd|") {
		t.Fatalf("expected sanitized formula cell, got: %s", string(out))
	}
}
