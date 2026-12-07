package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/httpapi"
)

type fakeMetaStore struct {
	pingErr error
	meta    httpapi.MetaInfo
	metaErr error
}

func (f fakeMetaStore) Ping(context.Context) error {
	return f.pingErr
}

func (f fakeMetaStore) GetMeta(context.Context) (httpapi.MetaInfo, error) {
	return f.meta, f.metaErr
}

func testSPAFS(t *testing.T) fstest.MapFS {
	t.Helper()
	return fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><html><body>Ringi SPA</body></html>")},
	}
}

func TestNewServer_ProbesAndRouting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		path       string
		store      fakeMetaStore
		wantStatus int
		wantSubstr string
	}{
		{
			name:       "healthz returns 200 without checking db",
			method:     http.MethodGet,
			path:       "/healthz",
			store:      fakeMetaStore{pingErr: errors.New("db down")},
			wantStatus: http.StatusOK,
			wantSubstr: `"ok"`,
		},
		{
			name:       "readyz returns 200 when db is healthy",
			method:     http.MethodGet,
			path:       "/readyz",
			store:      fakeMetaStore{},
			wantStatus: http.StatusOK,
			wantSubstr: `"ok"`,
		},
		{
			name:       "readyz returns 503 when db ping fails",
			method:     http.MethodGet,
			path:       "/readyz",
			store:      fakeMetaStore{pingErr: errors.New("connection refused")},
			wantStatus: http.StatusServiceUnavailable,
			wantSubstr: `"unready"`,
		},
		{
			name:   "meta returns product_name from store",
			method: http.MethodGet,
			path:   "/api/v1/meta",
			store: fakeMetaStore{
				meta: httpapi.MetaInfo{ProductName: "Ringi", Version: "0.1.0", DefaultLocale: "ja"},
			},
			wantStatus: http.StatusOK,
			wantSubstr: `"Ringi"`,
		},
		{
			name:       "unknown api route returns JSON 404 not index.html",
			method:     http.MethodGet,
			path:       "/api/v1/does-not-exist",
			store:      fakeMetaStore{},
			wantStatus: http.StatusNotFound,
			wantSubstr: `"not_found"`,
		},
		{
			name:       "non-api route falls back to embedded SPA index.html",
			method:     http.MethodGet,
			path:       "/requests/123",
			store:      fakeMetaStore{},
			wantStatus: http.StatusOK,
			wantSubstr: "Ringi SPA",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httpapi.NewServer(tc.store, testSPAFS(t), httpapi.Config{
				Version:        "0.1.0",
				RequestTimeout: 5 * time.Second,
			})
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if rec.Header().Get("X-Request-Id") == "" {
				t.Fatal("expected X-Request-Id response header from RequestID middleware")
			}
			if !strings.Contains(rec.Body.String(), tc.wantSubstr) {
				t.Fatalf("body = %q, want substring %q", rec.Body.String(), tc.wantSubstr)
			}
		})
	}
}

func TestNewServer_MetaJSONShape(t *testing.T) {
	t.Parallel()

	srv := httpapi.NewServer(fakeMetaStore{
		meta: httpapi.MetaInfo{ProductName: "Ringi", Version: "0.1.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{Version: "0.1.0"})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/meta", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var got httpapi.MetaInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := httpapi.MetaInfo{ProductName: "Ringi", Version: "0.1.0", DefaultLocale: "ja"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("MetaInfo mismatch (-want +got):\n%s", diff)
	}
}

func TestNewServer_BodyLimitRejectsOversizedPayload(t *testing.T) {
	t.Parallel()

	srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{Version: "0.1.0"})
	oversized := bytes.Repeat([]byte("a"), (1<<20)+64)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/does-not-exist", bytes.NewReader(oversized))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d (413 Payload Too Large)", rec.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestNewServer_DevCORSPolicy(t *testing.T) {
	t.Parallel()

	t.Run("no CORS headers emitted when DevCORSOrigin is empty", func(t *testing.T) {
		t.Parallel()
		srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{Version: "0.1.0"})
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Header.Set("Origin", "http://localhost:8081")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want empty in same-origin mode", got)
		}
	})

	t.Run("explicit Swagger UI origin allowed in local dev", func(t *testing.T) {
		t.Parallel()
		srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{
			Version:       "0.1.0",
			DevCORSOrigin: "http://localhost:8081",
		})
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Header.Set("Origin", "http://localhost:8081")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:8081" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want http://localhost:8081", got)
		}
	})
}
