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

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/testgen"
)

type fakeMetaStore struct {
	pingErr error
	meta    config.MetaInfo
	metaErr error
}

func (f fakeMetaStore) Ping(context.Context) error {
	return f.pingErr
}

func (f fakeMetaStore) GetMeta(context.Context) (config.MetaInfo, error) {
	return f.meta, f.metaErr
}

type fakeDevToolsService struct {
	enqueuedReq testgen.GenerateTestdataInput
	enqueueResp testgen.GenerateTestdataOutput
	enqueueErr  error
	jobResp     testgen.TestdataJobView
	jobErr      error
	batchesResp []testgen.TestdataBatchView
	deleteCount int
	deleteErr   error
}

func (f *fakeDevToolsService) EnqueueGenerate(_ context.Context, in testgen.GenerateTestdataInput) (testgen.GenerateTestdataOutput, error) {
	f.enqueuedReq = in
	if f.enqueueErr != nil {
		return testgen.GenerateTestdataOutput{}, f.enqueueErr
	}
	return f.enqueueResp, nil
}

func (f *fakeDevToolsService) GetJob(context.Context, string) (testgen.TestdataJobView, error) {
	if f.jobErr != nil {
		return testgen.TestdataJobView{}, f.jobErr
	}
	return f.jobResp, nil
}

func (f *fakeDevToolsService) ListBatches(context.Context) ([]testgen.TestdataBatchView, error) {
	return f.batchesResp, nil
}

func (f *fakeDevToolsService) DeleteBatch(context.Context, string, string) (int, error) {
	if f.deleteErr != nil {
		return 0, f.deleteErr
	}
	return f.deleteCount, nil
}

const testDevToolsCSRF = "devtools-test-csrf-token"

type headerTestAuth struct{}

func (headerTestAuth) Authenticate(r *http.Request) (auth.Principal, error) {
	role := r.Header.Get("X-Test-Role")
	if role == "" {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	return auth.Principal{
		UserID:        "00000000-0000-4000-8000-000000000001",
		CSRFTokenHash: auth.HashCSRFToken(testDevToolsCSRF),
		Roles:         []string{role},
	}, nil
}

func testSPAFS(t *testing.T) fstest.MapFS {
	t.Helper()
	return fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><html><body>Ringi SPA</body></html>")},
	}
}

func TestNewServer_ProbesMetaAndOpenAPI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		env        string
		method     string
		path       string
		store      fakeMetaStore
		wantStatus int
		wantSubstr string
	}{
		{
			name:       "healthz returns 200 without checking db",
			env:        "development",
			method:     http.MethodGet,
			path:       "/healthz",
			store:      fakeMetaStore{pingErr: errors.New("db down")},
			wantStatus: http.StatusOK,
			wantSubstr: `"ok"`,
		},
		{
			name:       "readyz returns 503 when db ping fails",
			env:        "development",
			method:     http.MethodGet,
			path:       "/readyz",
			store:      fakeMetaStore{pingErr: errors.New("connection refused")},
			wantStatus: http.StatusServiceUnavailable,
			wantSubstr: `"unready"`,
		},
		{
			name:       "openapi yaml served directly by binary",
			env:        "qa",
			method:     http.MethodGet,
			path:       "/api/openapi.yaml",
			store:      fakeMetaStore{},
			wantStatus: http.StatusOK,
			wantSubstr: "openapi: 3.1.0",
		},
		{
			name:   "meta reflects configured qa environment",
			env:    "qa",
			method: http.MethodGet,
			path:   "/api/v1/meta",
			store: fakeMetaStore{
				meta: config.MetaInfo{ProductName: "Ringi", Version: "0.1.0", DefaultLocale: "ja"},
			},
			wantStatus: http.StatusOK,
			wantSubstr: `"environment":"qa"`,
		},
		{
			name:       "unknown api route returns JSON 404 not index.html",
			env:        "development",
			method:     http.MethodGet,
			path:       "/api/v1/does-not-exist",
			store:      fakeMetaStore{},
			wantStatus: http.StatusNotFound,
			wantSubstr: `"not_found"`,
		},
		{
			name:       "non-api route falls back to embedded SPA index.html",
			env:        "development",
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
				Environment:    tc.env,
				Version:        "0.1.0",
				RequestTimeout: 5 * time.Second,
			})
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.wantStatus, rec.Body.String())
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
		meta: config.MetaInfo{ProductName: "Ringi", Version: "0.1.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{Environment: "qa", Version: "0.1.0"})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/meta", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := map[string]string{
		"product_name":   "Ringi",
		"version":        "0.1.0",
		"default_locale": "ja",
		"environment":    "qa",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("meta JSON mismatch (-want +got):\n%s", diff)
	}
}

func TestNewServer_DevToolsGatedOffReturns404(t *testing.T) {
	t.Parallel()

	devSvc := &fakeDevToolsService{}
	srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{
		Environment:     "development",
		Version:         "0.1.0",
		TestdataEnabled: false,
		DevTools:        devSvc,
		Authenticator:   headerTestAuth{},
	})

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate"},
		{http.MethodGet, "/api/v1/admin/dev-tools/testdata/jobs/00000000-0000-4000-8000-000000000001"},
		{http.MethodGet, "/api/v1/admin/dev-tools/testdata/batches"},
		{http.MethodDelete, "/api/v1/admin/dev-tools/testdata/batches/00000000-0000-4000-8000-000000000001"},
	}

	for _, rt := range routes {
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(rt.method, rt.path, strings.NewReader(`{"pattern":"all"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Test-Role", "admin")
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 when TESTDATA_ENABLED is off; body = %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestNewServer_DevToolsGatedOnEnforcesAdminAndValidation(t *testing.T) {
	t.Parallel()

	devSvc := &fakeDevToolsService{
		enqueueResp: testgen.GenerateTestdataOutput{
			JobID:   "00000000-0000-4000-8000-000000000011",
			BatchID: "00000000-0000-4000-8000-000000000022",
			Status:  "queued",
		},
	}
	srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{
		Environment:     "qa",
		Version:         "0.1.0",
		TestdataEnabled: true,
		DevTools:        devSvc,
		Authenticator:   headerTestAuth{},
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", strings.NewReader(`{"pattern":"all"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("non-admin returns 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", strings.NewReader(`{"pattern":"all"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Role", "applicant")
		req.Header.Set(httpapi.CSRFHeaderName, testDevToolsCSRF)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("admin without CSRF returns 403 csrf_invalid", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", strings.NewReader(`{"pattern":"all"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Role", "admin")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"csrf_invalid"`) {
			t.Fatalf("expected csrf_invalid error code, got %s", rec.Body.String())
		}
	})

	t.Run("admin with invalid body returns 422", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", strings.NewReader(`{"pattern":""}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Role", "admin")
		req.Header.Set(httpapi.CSRFHeaderName, testDevToolsCSRF)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 422; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("admin with valid body returns 202 and job_id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", strings.NewReader(`{"pattern":"all","count":2,"seed":99}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Role", "admin")
		req.Header.Set(httpapi.CSRFHeaderName, testDevToolsCSRF)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202; body = %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"job_id":"00000000-0000-4000-8000-000000000011"`) {
			t.Fatalf("unexpected 202 body: %s", rec.Body.String())
		}
	})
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
