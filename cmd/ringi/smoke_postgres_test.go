package main_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestEntrypointSmoke_MigrateServeAndQASystemMeta(t *testing.T) {
	if testing.Short() || os.Getenv("TESTCONTAINERS_SKIP") != "" {
		t.Skip("skipping real-Postgres entrypoint smoke test in -short mode")
	}

	ctx := t.Context()
	pgCtr, err := postgres.Run(
		ctx,
		"postgres:17-alpine",
		postgres.WithDatabase("ringi_smoke"),
		postgres.WithUsername("ringi"),
		postgres.WithPassword("ringi"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres testcontainer: %v", err)
	}
	t.Cleanup(func() {
		_ = pgCtr.Terminate(context.Background())
	})

	dbURL, err := pgCtr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres connection string: %v", err)
	}

	binPath := filepath.Join(t.TempDir(), "ringi")
	//nolint:gosec // G204: test builds its own ephemeral binary from the local package.
	buildCmd := exec.CommandContext(ctx, "go", "build", "-ldflags=-X main.version=0.2.0-smoke", "-o", binPath, ".")
	if out, buildErr := buildCmd.CombinedOutput(); buildErr != nil {
		t.Fatalf("go build cmd/ringi: %v\n%s", buildErr, string(out))
	}

	httpAddr := reserveLocalAddr(t)
	metricsAddr := reserveLocalAddr(t)
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		t.Fatalf("generate ephemeral SESSION_SECRET: %v", err)
	}
	childEnv := []string{
		"PATH=" + os.Getenv("PATH"),
		"APP_ENV=qa",
		"HTTP_ADDR=" + httpAddr,
		"METRICS_ADDR=" + metricsAddr,
		"DATABASE_URL=" + dbURL,
		"SESSION_SECRET=" + hex.EncodeToString(secretBytes),
		"TESTDATA_ENABLED=on",
	}

	// 1. `ringi migrate` applies embedded goose migrations and seeds RBAC against real PostgreSQL.
	migCtx, cancelMig := context.WithTimeout(ctx, 20*time.Second)
	defer cancelMig()
	//nolint:gosec // G204: test runs the ephemeral binary built above.
	migCmd := exec.CommandContext(migCtx, binPath, "migrate")
	migCmd.Env = childEnv
	if out, migErr := migCmd.CombinedOutput(); migErr != nil {
		t.Fatalf("ringi migrate failed: %v\n%s", migErr, string(out))
	}

	// 2. `ringi serve` boots HTTP server + QA worker and answers /readyz and GET /api/v1/meta.
	serveCtx, cancelServe := context.WithCancel(ctx)
	defer cancelServe()
	//nolint:gosec // G204: test runs the ephemeral binary built above.
	serveCmd := exec.CommandContext(serveCtx, binPath, "serve")
	serveCmd.Env = childEnv
	var serveLogs bytes.Buffer
	serveCmd.Stdout = &serveLogs
	serveCmd.Stderr = &serveLogs
	if startErr := serveCmd.Start(); startErr != nil {
		t.Fatalf("start ringi serve: %v", startErr)
	}

	baseURL := "http://" + httpAddr
	waitForReadyz(ctx, t, baseURL+"/readyz", &serveLogs)

	const inboundReqID = "33333333-4444-4555-8666-777777777777"
	metaReq, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/meta", nil)
	if err != nil {
		t.Fatalf("new meta request: %v", err)
	}
	metaReq.Header.Set("X-Request-Id", inboundReqID)
	client := &http.Client{Timeout: 3 * time.Second}
	metaResp, err := client.Do(metaReq)
	if err != nil {
		t.Fatalf("GET /api/v1/meta: %v\nlogs:\n%s", err, serveLogs.String())
	}
	defer func() {
		_ = metaResp.Body.Close()
	}()

	if metaResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/meta status = %d, want 200\nlogs:\n%s", metaResp.StatusCode, serveLogs.String())
	}
	if gotReqID := metaResp.Header.Get("X-Request-Id"); gotReqID != inboundReqID {
		t.Fatalf("GET /api/v1/meta X-Request-Id = %q, want %q", gotReqID, inboundReqID)
	}

	var got map[string]any
	if err := json.NewDecoder(metaResp.Body).Decode(&got); err != nil {
		t.Fatalf("decode /api/v1/meta JSON: %v", err)
	}
	want := map[string]any{
		"product_name":   "Ringi",
		"version":        "0.2.0-smoke",
		"default_locale": "ja",
		"environment":    "qa",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("GET /api/v1/meta mismatch (-want +got):\n%s", diff)
	}

	// 2b. Public /metrics MUST return 404, while internal METRICS_ADDR/metrics returns 200 RED metrics.
	pubMetricsReq, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/metrics", nil)
	if err != nil {
		t.Fatalf("new public metrics request: %v", err)
	}
	pubMetricsResp, err := client.Do(pubMetricsReq)
	if err != nil {
		t.Fatalf("GET public /metrics: %v", err)
	}
	_ = pubMetricsResp.Body.Close()
	if pubMetricsResp.StatusCode != http.StatusNotFound {
		t.Fatalf("public GET /metrics status = %d, want 404", pubMetricsResp.StatusCode)
	}

	intMetricsReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+metricsAddr+"/metrics", nil)
	if err != nil {
		t.Fatalf("new internal metrics request: %v", err)
	}
	intMetricsResp, err := client.Do(intMetricsReq)
	if err != nil {
		t.Fatalf("GET internal /metrics: %v\nlogs:\n%s", err, serveLogs.String())
	}
	metricsBytes, readErr := io.ReadAll(intMetricsResp.Body)
	_ = intMetricsResp.Body.Close()
	if readErr != nil {
		t.Fatalf("read internal /metrics body: %v", readErr)
	}
	if intMetricsResp.StatusCode != http.StatusOK {
		t.Fatalf("internal GET /metrics status = %d, want 200\nbody:\n%s", intMetricsResp.StatusCode, string(metricsBytes))
	}
	const wantMetaSeries = `http_requests_total{method="GET",route="/api/v1/meta",status_class="2xx"} 1`
	if !strings.Contains(string(metricsBytes), wantMetaSeries) {
		t.Fatalf("internal /metrics missing %q\nfull output:\n%s", wantMetaSeries, string(metricsBytes))
	}

	// 3. Graceful SIGTERM drain exits cleanly with code 0.
	if sigErr := serveCmd.Process.Signal(syscall.SIGTERM); sigErr != nil {
		t.Fatalf("signal SIGTERM: %v", sigErr)
	}
	waitDone := make(chan error, 1)
	go func() {
		waitDone <- serveCmd.Wait()
	}()

	select {
	case waitErr := <-waitDone:
		if waitErr != nil {
			t.Fatalf("ringi serve exit after SIGTERM: %v\nlogs:\n%s", waitErr, serveLogs.String())
		}
	case <-time.After(10 * time.Second):
		_ = serveCmd.Process.Kill()
		t.Fatalf("timed out waiting for ringi serve graceful shutdown\nlogs:\n%s", serveLogs.String())
	}

	if !strings.Contains(serveLogs.String(), `"request_id":"`+inboundReqID+`"`) {
		t.Fatalf("expected structured serve logs to correlate request_id %q\nlogs:\n%s", inboundReqID, serveLogs.String())
	}
}

func reserveLocalAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve local tcp port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func waitForReadyz(ctx context.Context, t *testing.T, url string, logs *bytes.Buffer) {
	t.Helper()
	client := &http.Client{Timeout: 500 * time.Millisecond}
	deadline := time.Now().Add(15 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			t.Fatalf("new readyz request: %v", err)
		}
		resp, err := client.Do(req)
		if err == nil {
			code := resp.StatusCode
			_ = resp.Body.Close()
			if code == http.StatusOK {
				return
			}
			lastErr = fmt.Errorf("readyz status %d", code)
		} else {
			lastErr = err
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("readyz did not return 200 within 15s (last err: %v)\nlogs:\n%s", lastErr, logs.String())
}
