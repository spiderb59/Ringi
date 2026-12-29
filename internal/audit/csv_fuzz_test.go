package audit

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"unicode/utf8"
)

func hasUnescapedFormulaPrefix(cell string) bool {
	if cell == "" {
		return false
	}
	switch cell[0] {
	case '=', '+', '-', '@', '\t', '\r', '\n', '\v', '\f':
		return true
	}
	trimmed := strings.TrimLeft(cell, " \t\r\n\v\f")
	if trimmed == "" {
		return false
	}
	switch trimmed[0] {
	case '=', '+', '-', '@':
		return true
	default:
		return false
	}
}

func FuzzSanitizeCSVCell(f *testing.F) {
	seeds := []string{
		"",
		"normal text",
		"日本語の監査イベント証跡",
		"=SUM(A1:A2)",
		"+cmd|' /C calc'!A0",
		"-2+3+cmd",
		"@SUM(1,1)",
		"\t=1+1",
		"\r=1+1",
		"\n=1+1",
		"\v=1+1",
		"\f=1+1",
		"   =HYPERLINK(\"https://evil.example\",\"click\")",
		" \t\n+cmd",
		"  -100",
		"  @IMPORTXML(A1,B1)",
		"'=already-escaped",
		"\"=quoted\"",
		"{\"formula\":\"=1+1\"}",
		"line1\nline2,with\"quotes",
		"\x00\xff\xfe=rawbytes",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, in string) {
		got := SanitizeCSVCell(in)

		if in == "" {
			if got != "" {
				t.Fatalf("SanitizeCSVCell(\"\") = %q, want empty", got)
			}
			return
		}
		if got != in && got != "'"+in {
			t.Fatalf("SanitizeCSVCell(%q) = %q, must be either unchanged or single-quote prefixed", in, got)
		}
		if hasUnescapedFormulaPrefix(got) {
			t.Fatalf("SanitizeCSVCell(%q) = %q left unescaped formula/control prefix", in, got)
		}

		// Verify end-to-end RFC 4180 CSV streaming when input is valid UTF-8 without bare \r
		// (encoding/csv normalizes \r\n -> \n per RFC 4180).
		if utf8.ValidString(in) && !strings.ContainsRune(in, '\r') {
			var buf bytes.Buffer
			err := WriteCSV(&buf, []EventRow{{
				PublicID:     "00000000-0000-4000-8000-000000000001",
				OccurredAt:   "2026-12-28T00:00:00Z",
				ActorKind:    "user",
				EventType:    in,
				EntityType:   "request",
				EntityID:     "00000000-0000-4000-8000-000000000002",
				MetadataJSON: in,
			}})
			if err != nil {
				t.Fatalf("WriteCSV(%q) unexpected error: %v", in, err)
			}
			raw := buf.Bytes()
			if !bytes.HasPrefix(raw, UTF8BOM) {
				t.Fatal("WriteCSV output missing UTF-8 BOM")
			}
			records, err := csv.NewReader(bytes.NewReader(raw[len(UTF8BOM):])).ReadAll()
			if err != nil {
				t.Fatalf("csv.Reader failed on WriteCSV(%q): %v", in, err)
			}
			if len(records) != 2 || len(records[1]) != 11 {
				t.Fatalf("unexpected CSV dimensions: rows=%d", len(records))
			}
			for colIdx, cell := range records[1] {
				if hasUnescapedFormulaPrefix(cell) {
					t.Fatalf("parsed CSV column %d (%q) retained dangerous formula prefix for input %q", colIdx, cell, in)
				}
			}
		}
	})
}
