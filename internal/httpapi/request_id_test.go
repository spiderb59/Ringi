package httpapi_test

import (
	"bytes"
	"context"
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

type stubMetaStore struct{}

func (stubMetaStore) Ping(context.Context) error { return nil }
func (stubMetaStore) GetMeta(context.Context) (config.MetaInfo, error) {
	return config.MetaInfo{ProductName: "Ringi", Version: "test", DefaultLocale: "ja"}, nil
}

func TestRequestIDMiddleware_GeneratesValidatesAndPropagates(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		inbound   string
		wantExact string
		rejectRaw string
	}{
		{
			name:    "missing header generates UUIDv4",
			inbound: "",
		},
		{
			name:      "valid uppercase inbound echoed lowercase",
			inbound:   "550E8400-E29B-41D4-A716-446655440000",
			wantExact: "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:      "non-UUID inbound replaced",
			inbound:   "not-a-uuid-at-all",
			rejectRaw: "not-a-uuid-at-all",
		},
		{
			name:      "oversized inbound replaced",
			inbound:   strings.Repeat("x", 512),
			rejectRaw: strings.Repeat("x", 512),
		},
		{
			name:      "newline inbound replaced",
			inbound:   "550e8400-e29b-41d4-a716-446655440000\r\ninjected",
			rejectRaw: "550e8400-e29b-41d4-a716-446655440000\r\ninjected",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var logBuf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

			e := httpapi.NewServer(stubMetaStore{}, nil, httpapi.Config{
				Environment: "development",
				Version:     "test",
			})
			e.Logger = logger

			var ctxID string
			e.GET("/probe-reqid", func(c *echo.Context) error {
				ctxID = reqid.FromContext(c.Request().Context())
				return c.NoContent(http.StatusNoContent)
			})

			req := httptest.NewRequest(http.MethodGet, "/probe-reqid", nil)
			if tc.inbound != "" {
				req.Header.Set(echo.HeaderXRequestID, tc.inbound)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			gotHdr := rec.Header().Get(echo.HeaderXRequestID)
			parsed, ok := reqid.Parse(gotHdr)
			if !ok || parsed != gotHdr {
				t.Fatalf("response X-Request-Id = %q, want canonical UUIDv4", gotHdr)
			}
			if tc.wantExact != "" && gotHdr != tc.wantExact {
				t.Fatalf("response X-Request-Id = %q, want %q", gotHdr, tc.wantExact)
			}
			if tc.rejectRaw != "" && gotHdr == tc.rejectRaw {
				t.Fatalf("invalid inbound X-Request-Id %q was not replaced", tc.rejectRaw)
			}
			if ctxID != gotHdr {
				t.Fatalf("context request ID = %q, want response header %q", ctxID, gotHdr)
			}
			if logLine := logBuf.String(); !strings.Contains(logLine, gotHdr) {
				t.Fatalf("request log %q missing canonical request_id %q", logLine, gotHdr)
			}
		})
	}
}

func TestRequestIDMiddleware_PresentOnErrorAndPanicResponses(t *testing.T) {
	t.Parallel()

	e := httpapi.NewServer(stubMetaStore{}, nil, httpapi.Config{
		Environment: "development",
		Version:     "test",
	})
	e.GET("/probe-401", func(*echo.Context) error {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	})
	e.GET("/probe-panic", func(*echo.Context) error {
		panic("boom")
	})

	cases := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "401 unauthorized", path: "/probe-401", wantStatus: http.StatusUnauthorized},
		{name: "404 not found", path: "/api/v1/does-not-exist", wantStatus: http.StatusNotFound},
		{name: "500 recovered panic", path: "/probe-panic", wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			gotHdr := rec.Header().Get(echo.HeaderXRequestID)
			parsed, ok := reqid.Parse(gotHdr)
			if !ok || parsed != gotHdr {
				t.Fatalf("%s X-Request-Id = %q, want canonical UUIDv4", tc.name, gotHdr)
			}
		})
	}
}
