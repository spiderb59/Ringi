package locale_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/locale"
)

func TestSupported_ReturnsDefensiveCopy(t *testing.T) {
	t.Parallel()

	got := locale.Supported()
	want := []locale.Locale{locale.JA, locale.EN}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("Supported() mismatch (-want +got):\n%s", diff)
	}

	got[0] = locale.Locale("xx")
	if diff := cmp.Diff(want, locale.Supported()); diff != "" {
		t.Fatalf("Supported() was mutated by caller (-want +got):\n%s", diff)
	}
}

func TestDefault(t *testing.T) {
	t.Parallel()

	if locale.Default != locale.JA {
		t.Fatalf("Default = %q, want %q", locale.Default, locale.JA)
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    locale.Locale
		wantErr bool
	}{
		{name: "japanese", input: "ja", want: locale.JA},
		{name: "english", input: "en", want: locale.EN},
		{name: "empty rejected", input: "", wantErr: true},
		{name: "uppercase rejected", input: "EN", wantErr: true},
		{name: "whitespace rejected", input: " ja ", wantErr: true},
		{name: "unsupported rejected", input: "fr", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := locale.Parse(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr = %v", tc.input, err, tc.wantErr)
			}
			if tc.wantErr {
				msg := err.Error()
				if !strings.Contains(msg, "ja") || !strings.Contains(msg, "en") {
					t.Fatalf("Parse(%q) error %q does not list supported locales", tc.input, msg)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("Parse(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestPick(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		loc  locale.Locale
		ja   string
		en   string
		want string
	}{
		{name: "ja returns ja", loc: locale.JA, ja: "太郎", en: "Taro", want: "太郎"},
		{name: "en returns en when non-empty", loc: locale.EN, ja: "太郎", en: "Taro", want: "Taro"},
		{name: "en falls back to ja when en empty", loc: locale.EN, ja: "太郎", en: "", want: "太郎"},
		{name: "unknown locale falls back to ja", loc: locale.Locale("fr"), ja: "太郎", en: "Taro", want: "太郎"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := locale.Pick(tc.loc, tc.ja, tc.en); got != tc.want {
				t.Fatalf("Pick(%q, %q, %q) = %q, want %q", tc.loc, tc.ja, tc.en, got, tc.want)
			}
		})
	}
}

func TestValidationMessage(t *testing.T) {
	t.Parallel()

	if got := locale.ValidationMessage(); got != "must be ja or en" {
		t.Fatalf("ValidationMessage() = %q, want %q", got, "must be ja or en")
	}
}
