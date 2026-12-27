// Package workflow implements the Ringi approval lifecycle state machine, Q1=B direct-resume,
// substantive comment validation, applicant withdrawal, and department/chain/watcher IDOR policies.
package workflow

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// MinSubstantiveCommentRunes is the minimum trimmed UTF-8 rune count required for
// return (差し戻し), reject (却下), and withdraw (取り下げ) reasons.
const MinSubstantiveCommentRunes = 10

// ValidateSubstantiveComment trims surrounding whitespace and enforces at least 10 UTF-8 runes.
func ValidateSubstantiveComment(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) < MinSubstantiveCommentRunes {
		return "", &ValidationError{
			Field:   field,
			Message: fmt.Sprintf("must contain at least %d characters", MinSubstantiveCommentRunes),
		}
	}
	return trimmed, nil
}
