// Package workflow implements the Ringi approval lifecycle state machine, Q1=B direct-resume,
// substantive comment validation, applicant withdrawal, and department/chain/watcher IDOR policies.
package workflow

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MinSubstantiveCommentRunes is the minimum trimmed UTF-8 rune count required for
// return (差し戻し), reject (却下), and withdraw (取り下げ) reasons.
const MinSubstantiveCommentRunes = 10

// ValidateSubstantiveComment validates UTF-8 encoding, rejects control characters (except \t, \n, \r),
// trims surrounding whitespace and invisible format characters, and enforces at least 10 non-format runes.
func ValidateSubstantiveComment(field, raw string) (string, error) {
	if !utf8.ValidString(raw) {
		return "", &ValidationError{
			Field:   field,
			Message: "must be valid UTF-8 text",
		}
	}
	for _, r := range raw {
		if r == 0 || (unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t') {
			return "", &ValidationError{
				Field:   field,
				Message: "must not contain control characters",
			}
		}
	}

	trimmed := strings.TrimFunc(raw, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r)
	})
	visibleRunes := 0
	for _, r := range trimmed {
		if unicode.Is(unicode.Cf, r) {
			continue
		}
		visibleRunes++
	}
	if visibleRunes < MinSubstantiveCommentRunes {
		return "", &ValidationError{
			Field:   field,
			Message: fmt.Sprintf("must contain at least %d characters", MinSubstantiveCommentRunes),
		}
	}
	return trimmed, nil
}
