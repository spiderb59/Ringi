package mail

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	htmltmpl "html/template"
	"math"
	"strings"
	texttmpl "text/template"
	"time"
)

//go:embed templates/*
var templatesFS embed.FS

// jstZone formats email clock times in JST without relying on host tzdata.
var jstZone = time.FixedZone("JST", 9*60*60)

// RendererConfig configures shared email chrome (brand name, environment label, copyright year).
type RendererConfig struct {
	ProductName string
	Environment string
	Year        int
}

// LoginOTPData carries typed data for the login 2FA verification-code email.
type LoginOTPData struct {
	DisplayName string
	Code        string
	ValidFor    time.Duration
	ExpiresAt   time.Time
}

type chromeStrings struct {
	AutomatedNotice string
	IgnoreNotice    string
	ContactAdmin    string
	PreheaderOTP    string
	Copyright       string
}

type emailBundle struct {
	subject *texttmpl.Template
	text    *texttmpl.Template
	html    *htmltmpl.Template
}

// Renderer parses embedded HTML and plain-text email templates once at startup.
type Renderer struct {
	productName string
	environment string
	year        int
	loginOTP    map[string]emailBundle
}

// NewRenderer parses and validates all embedded email templates at startup (bad templates fail boot).
func NewRenderer(cfg RendererConfig) (*Renderer, error) {
	product := strings.TrimSpace(cfg.ProductName)
	if product == "" {
		return nil, errors.New("mail renderer requires non-empty product name")
	}
	year := cfg.Year
	if year <= 0 {
		year = time.Now().UTC().Year()
	}
	env := strings.ToLower(strings.TrimSpace(cfg.Environment))

	loginOTP := make(map[string]emailBundle, 2)
	for _, loc := range []string{"ja", "en"} {
		bundle, err := parseEmailBundle("login_otp", loc)
		if err != nil {
			return nil, fmt.Errorf("parse login_otp/%s templates: %w", loc, err)
		}
		loginOTP[loc] = bundle
	}

	return &Renderer{
		productName: product,
		environment: env,
		year:        year,
		loginOTP:    loginOTP,
	}, nil
}

func parseEmailBundle(kind, loc string) (emailBundle, error) {
	subjBytes, err := templatesFS.ReadFile(fmt.Sprintf("templates/%s/%s.subject.tmpl", kind, loc))
	if err != nil {
		return emailBundle{}, err
	}
	subj, err := texttmpl.New(kind + "_" + loc + "_subject").Parse(string(subjBytes))
	if err != nil {
		return emailBundle{}, err
	}

	txt, err := texttmpl.ParseFS(
		templatesFS,
		"templates/layout.txt.tmpl",
		fmt.Sprintf("templates/%s/%s.txt.tmpl", kind, loc),
	)
	if err != nil {
		return emailBundle{}, err
	}

	html, err := htmltmpl.ParseFS(
		templatesFS,
		"templates/layout.html.tmpl",
		fmt.Sprintf("templates/%s/%s.html.tmpl", kind, loc),
	)
	if err != nil {
		return emailBundle{}, err
	}

	return emailBundle{
		subject: subj,
		text:    txt,
		html:    html,
	}, nil
}

type layoutPalette struct {
	Paper      string
	Ink        string
	Pine       string
	Moss       string
	Vermillion string
	Sand       string
	White      string
}

type loginOTPTemplateData struct {
	Lang        string
	ProductName string
	EnvLabel    string
	Preheader   string
	DisplayName string
	Code        string
	ValidMins   int
	ExpiresAt   string
	Footer      chromeStrings
	Palette     layoutPalette
}

// RenderLoginOTP renders the login verification-code email in subject, text, and HTML formats.
// Unknown locales fall back to Japanese ("ja").
func (r *Renderer) RenderLoginOTP(loc string, data LoginOTPData) (Message, error) {
	resolved := normalizeLocale(loc)
	bundle, ok := r.loginOTP[resolved]
	if !ok {
		return Message{}, fmt.Errorf("missing login_otp template bundle for locale %q", resolved)
	}

	validMins := formatValidMinutes(data.ValidFor)
	expiresClock := data.ExpiresAt.In(jstZone).Format("15:04 JST")
	envLabel := r.envLabel()
	footer := r.footerStrings(resolved)

	td := loginOTPTemplateData{
		Lang:        resolved,
		ProductName: r.productName,
		EnvLabel:    envLabel,
		Preheader:   fmt.Sprintf(footer.PreheaderOTP, r.productName, validMins),
		DisplayName: strings.TrimSpace(data.DisplayName),
		Code:        data.Code,
		ValidMins:   validMins,
		ExpiresAt:   expiresClock,
		Footer:      footer,
		Palette: layoutPalette{
			Paper:      ColorPaper,
			Ink:        ColorInk,
			Pine:       ColorPine,
			Moss:       ColorMoss,
			Vermillion: ColorVermillion,
			Sand:       ColorSand,
			White:      ColorWhite,
		},
	}

	var subjBuf bytes.Buffer
	if err := bundle.subject.Execute(&subjBuf, td); err != nil {
		return Message{}, fmt.Errorf("execute subject template: %w", err)
	}
	subject := strings.TrimSpace(subjBuf.String())
	if r.environment == "qa" {
		subject = "[QA] " + subject
	}

	var txtBuf bytes.Buffer
	if err := bundle.text.ExecuteTemplate(&txtBuf, "layout", td); err != nil {
		return Message{}, fmt.Errorf("execute text template: %w", err)
	}

	var htmlBuf bytes.Buffer
	if err := bundle.html.ExecuteTemplate(&htmlBuf, "layout", td); err != nil {
		return Message{}, fmt.Errorf("execute html template: %w", err)
	}

	return Message{
		Subject: subject,
		Text:    txtBuf.String(),
		HTML:    htmlBuf.String(),
	}, nil
}

func (r *Renderer) envLabel() string {
	switch r.environment {
	case "production", "":
		return ""
	case "qa":
		return "QA"
	case "development":
		return "DEVELOPMENT"
	default:
		return strings.ToUpper(r.environment)
	}
}

func (r *Renderer) footerStrings(loc string) chromeStrings {
	if loc == "en" {
		return chromeStrings{
			AutomatedNotice: "This is an automated message. Please do not reply.",
			IgnoreNotice:    "If you did not request this code, you can safely ignore this email.",
			ContactAdmin:    "If you suspect unauthorized access, please contact your system administrator.",
			PreheaderOTP:    "Your %s verification code is valid for %d minutes.",
			Copyright:       fmt.Sprintf("© %d %s", r.year, r.productName),
		}
	}
	return chromeStrings{
		AutomatedNotice: "このメールは自動送信されています。返信はできません。",
		IgnoreNotice:    "お心当たりがない場合は、このメールを破棄してください。",
		ContactAdmin:    "不正アクセスの恐れがある場合は、システム管理者へご連絡ください。",
		PreheaderOTP:    "%s のログイン確認コード（有効期限 %d 分）です。",
		Copyright:       fmt.Sprintf("© %d %s", r.year, r.productName),
	}
}

func normalizeLocale(raw string) string {
	if raw == "en" {
		return "en"
	}
	return "ja"
}

func formatValidMinutes(d time.Duration) int {
	if d <= 0 {
		return 5
	}
	mins := int(math.Ceil(d.Minutes()))
	if mins < 1 {
		return 1
	}
	return mins
}
