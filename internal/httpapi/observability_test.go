package httpapi_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/reqid"
)

func TestMetricsCollector_REDCardinalityAndPublicSurfaceIsolation(t *testing.T) {
	t.Parallel()

	collector := httpapi.NewMetricsCollector()
	srv := httpapi.NewServer(fakeMetaStore{
		meta: config.MetaInfo{ProductName: "Ringi", Version: "1.0.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{
		Environment: "qa",
		Version:     "1.0.0",
		Metrics:     collector,
		Handler:     httpapi.NewHandler(validHandlerDeps(t)),
	})

	// 1. Public server MUST NOT expose /metrics (404 JSON, never 200 or SPA index.html).
	for _, probe := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/metrics"},
		{http.MethodPost, "/metrics"},
		{http.MethodGet, "/metrics/pprof"},
	} {
		req := httptest.NewRequest(probe.method, probe.path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("public server %s %s = %d, want 404; body=%s", probe.method, probe.path, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "http_requests_total") || strings.Contains(rec.Body.String(), "Ringi SPA") {
			t.Fatalf("public server %s %s leaked metrics or SPA HTML: %s", probe.method, probe.path, rec.Body.String())
		}
	}

	// 2. Spray 250 distinct UUIDs against /api/v1/requests/:requestId (401) + 250 distinct 404 API paths + 50 /api/v1/meta (200).
	for i := range 250 {
		uuidPath := fmt.Sprintf("/api/v1/requests/00000000-0000-4000-8000-%012d", i)
		req := httptest.NewRequest(http.MethodGet, uuidPath, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s = %d, want 401", uuidPath, rec.Code)
		}

		unknownPath := fmt.Sprintf("/api/v1/unknown-scan-%06d", i)
		req404 := httptest.NewRequest(http.MethodGet, unknownPath, nil)
		rec404 := httptest.NewRecorder()
		srv.ServeHTTP(rec404, req404)
		if rec404.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", unknownPath, rec404.Code)
		}
	}
	for range 10 {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/meta", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/v1/meta = %d, want 200", rec.Code)
		}
	}

	// Also verify a recovered panic records status_class="5xx".
	srv.GET("/api/v1/test-panic", func(*echo.Context) error {
		panic("synthetic panic for RED 5xx test")
	})
	panicRec := httptest.NewRecorder()
	srv.ServeHTTP(panicRec, httptest.NewRequest(http.MethodGet, "/api/v1/test-panic", nil))
	if panicRec.Code != http.StatusInternalServerError {
		t.Fatalf("panic probe status = %d, want 500", panicRec.Code)
	}

	// 3. Scrape gated internal metrics mux: strict low cardinality, zero raw UUIDs, valid Prometheus 0.0.4 output.
	metricsMux := httpapi.NewMetricsMux(collector)

	postRec := httptest.NewRecorder()
	metricsMux.ServeHTTP(postRec, httptest.NewRequest(http.MethodPost, "/metrics", nil))
	if postRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("internal metrics mux POST /metrics = %d, want 405", postRec.Code)
	}

	otherRec := httptest.NewRecorder()
	metricsMux.ServeHTTP(otherRec, httptest.NewRequest(http.MethodGet, "/debug/pprof", nil))
	if otherRec.Code != http.StatusNotFound {
		t.Fatalf("internal metrics mux GET /debug/pprof = %d, want 404", otherRec.Code)
	}

	scrapeRec := httptest.NewRecorder()
	metricsMux.ServeHTTP(scrapeRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if scrapeRec.Code != http.StatusOK {
		t.Fatalf("internal metrics mux GET /metrics = %d, want 200", scrapeRec.Code)
	}
	if ct := scrapeRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain; version=0.0.4") {
		t.Fatalf("Content-Type = %q, want Prometheus 0.0.4 text/plain", ct)
	}

	output := scrapeRec.Body.String()
	if strings.Contains(output, "00000000-0000-4000-8000-") || strings.Contains(output, "unknown-scan-") {
		t.Fatalf("HIGH-CARDINALITY LEAK in /metrics output:\n%s", output)
	}
	if collector.SeriesCount() > 8 {
		t.Fatalf("SeriesCount() = %d after 514 distinct URLs, want <= 8 bounded route templates", collector.SeriesCount())
	}

	for _, wantLine := range []string{
		`# TYPE http_requests_total counter`,
		`# TYPE http_request_duration_seconds histogram`,
		`# TYPE http_requests_in_flight gauge`,
		`http_requests_total{method="GET",route="/api/v1/meta",status_class="2xx"} 10`,
		`http_requests_total{method="GET",route="/api/v1/requests/:requestId",status_class="4xx"} 250`,
		`http_requests_total{method="GET",route="/api/v1/test-panic",status_class="5xx"} 1`,
		`http_requests_in_flight 0`,
	} {
		if !strings.Contains(output, wantLine) {
			t.Fatalf("missing expected Prometheus metric line %q in:\n%s", wantLine, output)
		}
	}
}

func TestRequestLogger_RedactsSensitiveQueryParamsAndCorrelatesInternalErrors(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(reqid.NewSlogHandler(slog.NewJSONHandler(&logBuf, nil)))

	srv := httpapi.NewServer(fakeMetaStore{
		metaErr: fmt.Errorf("db timeout"),
	}, nil, httpapi.Config{
		Environment: "qa",
		Version:     "1.0.0",
	})
	srv.Logger = logger
	prevDefault := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(prevDefault) })

	const inboundReqID = "22222222-3333-4444-8555-666666666666"
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/meta?token=leak_tok_999&code=654321&email=ceo@company.jp&limit=20",
		nil,
	)
	req.Header.Set(echo.HeaderXRequestID, inboundReqID)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}

	logs := logBuf.String()
	for _, secret := range []string{"leak_tok_999", "654321", "ceo@company.jp"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("sensitive query parameter %q leaked into HTTP logs:\n%s", secret, logs)
		}
	}
	if !strings.Contains(logs, "limit=20") {
		t.Fatalf("expected non-sensitive query param limit=20 preserved in logs:\n%s", logs)
	}
	// Both centralErrorHandler ("http internal error") and requestLoggerMiddleware ("REQUEST_ERROR")
	// must carry the exact same request_id!
	if count := strings.Count(logs, `"request_id":"`+inboundReqID+`"`); count < 2 {
		t.Fatalf("expected both internal error log and access log to share request_id %s (count=%d):\n%s", inboundReqID, count, logs)
	}
}
