package mail_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/mail"
)

var updateGolden = flag.Bool("update", false, "update golden files in testdata/")

func TestRenderer_LoginOTP_GoldenAndInvariants(t *testing.T) {
	t.Parallel()

	expires := time.Date(2026, 12, 27, 1, 30, 0, 0, time.UTC) // 10:30 JST
	data := mail.LoginOTPData{
		DisplayName: "山田 太郎",
		Code:        "482910",
		ValidFor:    5 * time.Minute,
		ExpiresAt:   expires,
	}

	r, err := mail.NewRenderer(mail.RendererConfig{
		ProductName: "Ringi",
		Environment: "development",
		Year:        2026,
	})
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	for _, loc := range []string{"ja", "en"} {
		t.Run(loc, func(t *testing.T) {
			t.Parallel()
			msg, err := r.RenderLoginOTP(loc, data)
			if err != nil {
				t.Fatalf("RenderLoginOTP(%q) error = %v", loc, err)
			}

			assertGolden(t, "login_otp."+loc+".subject.golden", msg.Subject+"\n")
			assertGolden(t, "login_otp."+loc+".txt.golden", msg.Text)
			assertGolden(t, "login_otp."+loc+".html.golden", msg.HTML)

			// Invariants: lang, preheader, code, validity, no RFC3339, no links/images/external URLs, <100KB.
			if !strings.Contains(msg.HTML, `<html lang="`+loc+`">`) {
				t.Fatalf("HTML missing lang=%q", loc)
			}
			if !strings.Contains(msg.HTML, "<!DOCTYPE html>") {
				t.Fatal("HTML missing doctype")
			}
			if !strings.Contains(msg.HTML, `role="presentation"`) {
				t.Fatal("HTML missing role=presentation table layout")
			}
			if !strings.Contains(msg.HTML, "display:none;max-height:0;overflow:hidden") {
				t.Fatal("HTML missing hidden preheader")
			}
			if !strings.Contains(msg.HTML, data.Code) || !strings.Contains(msg.Text, data.Code) {
				t.Fatal("OTP code missing from rendered output")
			}
			if !strings.Contains(msg.HTML, "10:30 JST") || !strings.Contains(msg.Text, "10:30 JST") {
				t.Fatal("clock expiry time missing")
			}
			if strings.Contains(msg.HTML, "T01:30:00Z") || strings.Contains(msg.Text, "T01:30:00Z") {
				t.Fatal("RFC3339 timestamp must not appear in email body")
			}
			for _, forbidden := range []string{"http://", "https://", "data:", "<a ", "<img "} {
				if strings.Contains(strings.ToLower(msg.HTML), forbidden) {
					t.Fatalf("HTML contains forbidden substring %q", forbidden)
				}
				if strings.Contains(strings.ToLower(msg.Text), forbidden) {
					t.Fatalf("Text contains forbidden substring %q", forbidden)
				}
			}
			if len(msg.HTML) >= 100*1024 {
				t.Fatalf("HTML size %d exceeds 100KB limit", len(msg.HTML))
			}
			if !strings.Contains(msg.HTML, "© 2026 Ringi") || !strings.Contains(msg.Text, "© 2026 Ringi") {
				t.Fatal("copyright footer missing")
			}
			if !strings.Contains(msg.HTML, "DEVELOPMENT") || !strings.Contains(msg.Text, "DEVELOPMENT") {
				t.Fatal("non-production environment label missing")
			}
			// Dark-mode block must override inline body paragraph colors with light palette text.
			if !strings.Contains(msg.HTML, ".email-text, .email-text p, .email-text strong { color: "+mail.ColorPaper+" !important; }") {
				t.Fatal("dark-mode CSS missing light text color override for body paragraphs")
			}
			if !strings.Contains(msg.HTML, `<p class="email-text"`) {
				t.Fatal("body paragraph missing email-text class for dark-mode override")
			}
			if !strings.Contains(msg.HTML, `.email-muted { color: `+mail.ColorSand+` !important; }`) {
				t.Fatal("dark-mode CSS missing muted text color override")
			}
		})
	}
}

func TestRenderer_EscapingAndFallbacks(t *testing.T) {
	t.Parallel()

	r, err := mail.NewRenderer(mail.RendererConfig{
		ProductName: "Ringi",
		Environment: "qa",
		Year:        2026,
	})
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	msg, err := r.RenderLoginOTP("fr", mail.LoginOTPData{
		DisplayName: `<script>alert("xss")</script>`,
		Code:        "111222",
		ValidFor:    5 * time.Minute,
		ExpiresAt:   time.Date(2026, 12, 27, 2, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("RenderLoginOTP() error = %v", err)
	}
	if !strings.HasPrefix(msg.Subject, "[QA] ") {
		t.Fatalf("QA subject %q missing [QA] prefix", msg.Subject)
	}
	if !strings.Contains(msg.HTML, `<html lang="ja">`) {
		t.Fatalf("unknown locale did not fall back to ja")
	}
	if strings.Contains(msg.HTML, "<script>") {
		t.Fatal("unescaped <script> tag leaked into HTML email")
	}
	if strings.Contains(msg.Subject, "script") {
		t.Fatal("untrusted display name leaked into Subject header")
	}
}

func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *updateGolden {
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatalf("mkdir testdata: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatalf("write golden %s: %v", path, err)
		}
		return
	}
	//nolint:gosec // G304: golden test path is constructed from static test names under testdata/.
	wantBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s (run with -update to create): %v", path, err)
	}
	if got != string(wantBytes) {
		t.Fatalf("golden mismatch for %s", name)
	}
}
