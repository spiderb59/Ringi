package org

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spiderb59/ringi/internal/reason"
)

const (
	// DefaultListLimit is the default page size for all growing list endpoints.
	DefaultListLimit = 20
	// MaxListLimit is the maximum permitted page size for all growing list endpoints.
	MaxListLimit = 100
	// MaxSearchRunes is the maximum permitted trimmed rune length for search queries.
	MaxSearchRunes = 100
)

// ListParams carries validated pagination, search, and whitelisted sort parameters.
type ListParams struct {
	Limit  int
	Offset int
	Search string
	Sort   string
}

// ParseListParams validates limit, offset, search, and sort query strings against allowedSorts.
// Empty values fall back to DefaultListLimit, 0, "", and defaultSort respectively.
func ParseListParams(
	limitRaw, offsetRaw, searchRaw, sortRaw string,
	allowedSorts []string,
	defaultSort string,
) (ListParams, error) {
	limit := DefaultListLimit
	if s := strings.TrimSpace(limitRaw); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > MaxListLimit {
			return ListParams{}, &ValidationError{
				Field:   "limit",
				Reason:  reason.OutOfRange,
				Params:  reason.Params{"min": 1, "max": MaxListLimit},
				Message: fmt.Sprintf("must be an integer between 1 and %d", MaxListLimit),
			}
		}
		limit = n
	}

	offset := 0
	if s := strings.TrimSpace(offsetRaw); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return ListParams{}, &ValidationError{
				Field:   "offset",
				Reason:  reason.OutOfRange,
				Params:  reason.Params{"min": 0},
				Message: "must be a non-negative integer",
			}
		}
		offset = n
	}

	search := strings.TrimSpace(searchRaw)
	if utf8.RuneCountInString(search) > MaxSearchRunes {
		return ListParams{}, &ValidationError{
			Field:   "search",
			Reason:  reason.TooLong,
			Params:  reason.Params{"max": MaxSearchRunes},
			Message: fmt.Sprintf("must be at most %d characters", MaxSearchRunes),
		}
	}

	sort := strings.TrimSpace(sortRaw)
	if sort == "" {
		sort = defaultSort
	} else if !slices.Contains(allowedSorts, sort) {
		return ListParams{}, &ValidationError{
			Field:   "sort",
			Reason:  reason.InvalidChoice,
			Message: fmt.Sprintf("invalid sort value %q", sort),
		}
	}

	return ListParams{
		Limit:  limit,
		Offset: offset,
		Search: search,
		Sort:   sort,
	}, nil
}

// EscapeILIKE escapes SQL LIKE wildcards (\, %, _) so user search strings match literally
// when paired with `ESCAPE '\'`.
func EscapeILIKE(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// ILIKEPattern returns a wrapped substring pattern ("%<escaped>%") or nil when search is empty.
func ILIKEPattern(search string) *string {
	trimmed := strings.TrimSpace(search)
	if trimmed == "" {
		return nil
	}
	pat := "%" + EscapeILIKE(trimmed) + "%"
	return &pat
}
