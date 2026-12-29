package workflow_test

import (
	"errors"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/spiderb59/ringi/internal/workflow"
)

func isDisallowedControlRune(r rune) bool {
	if r == 0 {
		return true
	}
	if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
		return true
	}
	return false
}

func countVisibleSubstantiveRunes(s string) int {
	n := 0
	for _, r := range s {
		if unicode.Is(unicode.Cf, r) {
			continue
		}
		n++
	}
	return n
}

func FuzzValidateSubstantiveComment(f *testing.F) {
	seeds := []string{
		"",
		"   \t\r\n  ",
		"123456789",
		"1234567890",
		"Budget cut",
		"あいうえおかきくけ",
		"あいうえおかきくけこ",
		"  見積明細と納期を追記して再申請してください  ",
		"\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00",
		"1234567890\x00",
		"123456789\x07bell",
		"\xff\xfe\xfd\xfc\xfb\xfa\xf9\xf8\xf7\xf6\xf5\xf4",
		"\u200b\u200b\u200b\u200b\u200b\u200b\u200b\u200b\u200b\u200b",
		"short\u200b\u200b\u200b\u200b\u200b\u200b",
		"\ufeff\ufeff123456789\ufeff",
		"line one\nline two",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		got, err := workflow.ValidateSubstantiveComment("comment", raw)
		if err != nil {
			var ve *workflow.ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("ValidateSubstantiveComment(%q) returned non-ValidationError: %T %v", raw, err, err)
			}
			if ve.Field != "comment" {
				t.Fatalf("ValidationError.Field = %q, want \"comment\"", ve.Field)
			}
			if got != "" {
				t.Fatalf("expected empty result on error, got %q", got)
			}
			return
		}

		// Invariants required for every accepted substantive comment:
		if !utf8.ValidString(got) {
			t.Fatalf("accepted invalid UTF-8 string: %q", got)
		}
		for _, r := range got {
			if isDisallowedControlRune(r) {
				t.Fatalf("accepted disallowed control rune %U in %q", r, got)
			}
		}
		if strings.TrimSpace(got) != got {
			t.Fatalf("accepted untrimmed comment %q", got)
		}
		if countVisibleSubstantiveRunes(got) < workflow.MinSubstantiveCommentRunes {
			t.Fatalf("accepted comment %q with fewer than %d non-format runes (%d)",
				got, workflow.MinSubstantiveCommentRunes, countVisibleSubstantiveRunes(got))
		}
	})
}
