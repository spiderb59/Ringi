package mail_test

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/mail"
)

func TestPaletteMatchesTokensCSS(t *testing.T) {
	t.Parallel()

	cssBytes, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "styles", "tokens.css"))
	if err != nil {
		t.Fatalf("read tokens.css: %v", err)
	}
	re := regexp.MustCompile(`(--primitive-[a-z-]+):\s*(#[0-9A-Fa-f]{6})\s*;`)
	tokens := make(map[string]string)
	for _, m := range re.FindAllStringSubmatch(string(cssBytes), -1) {
		tokens[m[1]] = strings.ToUpper(m[2])
	}

	checks := map[string]string{
		"--primitive-paper":      mail.ColorPaper,
		"--primitive-ink":        mail.ColorInk,
		"--primitive-pine":       mail.ColorPine,
		"--primitive-moss":       mail.ColorMoss,
		"--primitive-vermillion": mail.ColorVermillion,
		"--primitive-sand":       mail.ColorSand,
		"--primitive-white":      mail.ColorWhite,
	}
	for token, got := range checks {
		want, ok := tokens[token]
		if !ok {
			t.Fatalf("token %s missing from web/src/styles/tokens.css", token)
		}
		if strings.ToUpper(got) != want {
			t.Fatalf("palette drift for %s: got %s, tokens.css has %s", token, got, want)
		}
	}
}

func TestEmailTextContrast(t *testing.T) {
	t.Parallel()

	pairs := []struct {
		name string
		fg   string
		bg   string
	}{
		{name: "ink on white", fg: mail.ColorInk, bg: mail.ColorWhite},
		{name: "ink on paper", fg: mail.ColorInk, bg: mail.ColorPaper},
		{name: "ink on sand", fg: mail.ColorInk, bg: mail.ColorSand},
		{name: "pine on white", fg: mail.ColorPine, bg: mail.ColorWhite},
		{name: "pine on paper", fg: mail.ColorPine, bg: mail.ColorPaper},
		{name: "pine on sand", fg: mail.ColorPine, bg: mail.ColorSand},
		{name: "dark mode paper on ink", fg: mail.ColorPaper, bg: mail.ColorInk},
		{name: "dark mode muted sand on ink", fg: mail.ColorSand, bg: mail.ColorInk},
	}

	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			t.Parallel()
			ratio := contrastRatio(t, p.fg, p.bg)
			if ratio < 4.5 {
				t.Fatalf("contrast %s (%s on %s) = %.2f:1, want >= 4.5:1", p.name, p.fg, p.bg, ratio)
			}
		})
	}
}

func relativeLuminance(t *testing.T, hexColor string) float64 {
	t.Helper()
	h := strings.TrimPrefix(hexColor, "#")
	if len(h) != 6 {
		t.Fatalf("invalid hex color %q", hexColor)
	}
	parse := func(s string) float64 {
		v, err := strconv.ParseUint(s, 16, 8)
		if err != nil {
			t.Fatalf("parse hex %q: %v", hexColor, err)
		}
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*parse(h[0:2]) + 0.7152*parse(h[2:4]) + 0.0722*parse(h[4:6])
}

func contrastRatio(t *testing.T, a, b string) float64 {
	t.Helper()
	la := relativeLuminance(t, a)
	lb := relativeLuminance(t, b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}
