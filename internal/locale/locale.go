// Package locale defines the closed set of supported UI and notification locales.
package locale

import (
	"fmt"
	"strings"
)

// Locale represents a supported language code matching the users.locale CHECK constraint and OpenAPI Locale enum.
type Locale string

const (
	// JA is the Japanese locale.
	JA Locale = "ja"
	// EN is the English locale.
	EN Locale = "en"
	// Default is the fallback locale when none is specified or recognized.
	Default Locale = JA
)

// Supported returns a fresh slice of all supported locales in canonical order.
func Supported() []Locale {
	return []Locale{JA, EN}
}

// ValidationMessage returns a human-readable validation error message built from Supported().
func ValidationMessage() string {
	all := Supported()
	names := make([]string, len(all))
	for i, l := range all {
		names[i] = string(l)
	}
	return fmt.Sprintf("must be %s", strings.Join(names, " or "))
}

// Parse validates and converts a raw string to a Locale.
func Parse(raw string) (Locale, error) {
	loc := Locale(raw)
	if !loc.Valid() {
		return "", fmt.Errorf("locale %s", ValidationMessage())
	}
	return loc, nil
}

// String returns the string form of the locale.
func (l Locale) String() string {
	return string(l)
}

// Valid reports whether l is a supported locale.
func (l Locale) Valid() bool {
	return l == JA || l == EN
}

// Pick selects en only when l is EN and en is non-empty; otherwise it returns ja.
func Pick(l Locale, ja, en string) string {
	if l == EN && en != "" {
		return en
	}
	return ja
}
