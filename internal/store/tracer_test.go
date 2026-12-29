package store_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/spiderb59/ringi/internal/reqid"
	"github.com/spiderb59/ringi/internal/store"
)

func TestQueryTracer_CorrelatesRequestIDAndNeverLeaksPIIOrSQLArgs(t *testing.T) {
	t.Parallel()

	const (
		traceReqID      = "11111111-2222-4333-8444-555555555555"
		canaryEmail     = "ceo-private@company.example.jp"
		canaryHash      = "ARGON2_CANARY_DO_NOT_LOG_98765"
		canarySession   = "RSES_CANARY_DO_NOT_LOG_54321"
		canaryInlinePII = "INLINE_PII_LITERAL_DO_NOT_LOG"
	)

	now := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	baseHandler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	logger := slog.New(reqid.NewSlogHandler(baseHandler))

	tracer := store.NewQueryTracer(store.QueryTracerConfig{
		Logger:        logger,
		SlowThreshold: 150 * time.Millisecond,
		Clock:         func() time.Time { return now },
	})

	baseCtx := reqid.WithID(context.Background(), traceReqID)

	// 1. Fast sqlc query -> LevelDebug with db_op="GetLoginUserByEmail", request_id, zero args leaked.
	qCtx := tracer.TraceQueryStart(baseCtx, nil, pgx.TraceQueryStartData{
		SQL:  "-- name: GetLoginUserByEmail :one\nSELECT id, password_hash FROM users WHERE email = $1",
		Args: []any{canaryEmail, canaryHash, canarySession},
	})
	now = now.Add(4 * time.Millisecond)
	tracer.TraceQueryEnd(qCtx, nil, pgx.TraceQueryEndData{})

	// 2. Slow ad-hoc SQL containing an inline literal -> LevelWarn "DB_SLOW_QUERY" with db_op="SELECT", inline literal stripped!
	slowCtx := tracer.TraceQueryStart(baseCtx, nil, pgx.TraceQueryStartData{
		SQL:  "SELECT * FROM users WHERE display_name_ja = '" + canaryInlinePII + "'",
		Args: []any{canaryEmail},
	})
	now = now.Add(250 * time.Millisecond)
	tracer.TraceQueryEnd(slowCtx, nil, pgx.TraceQueryEndData{})

	// 3. Unique constraint PgError whose Detail/Message echoes PII -> LevelError with pg_code="23505" ONLY, zero Detail/Message leak!
	errCtx := tracer.TraceQueryStart(baseCtx, nil, pgx.TraceQueryStartData{
		SQL:  "-- name: CreateUser :one\nINSERT INTO users (email) VALUES ($1)",
		Args: []any{canaryEmail},
	})
	now = now.Add(5 * time.Millisecond)
	tracer.TraceQueryEnd(errCtx, nil, pgx.TraceQueryEndData{
		Err: &pgconn.PgError{
			Code:    "23505",
			Message: "duplicate key value violates unique constraint \"users_email_key\"",
			Detail:  "Key (email)=(" + canaryEmail + ") already exists.",
		},
	})

	// 4. pgx.ErrNoRows -> treated as normal query completion, NOT an error log!
	noRowsCtx := tracer.TraceQueryStart(baseCtx, nil, pgx.TraceQueryStartData{
		SQL: "-- name: GetSessionByHash :one\nSELECT id FROM sessions WHERE token_hash = $1",
	})
	now = now.Add(2 * time.Millisecond)
	tracer.TraceQueryEnd(noRowsCtx, nil, pgx.TraceQueryEndData{Err: pgx.ErrNoRows})

	if got := tracer.QueryCount(); got != 4 {
		t.Fatalf("QueryCount() = %d, want 4", got)
	}

	logs := buf.String()
	for _, canary := range []string{canaryEmail, canaryHash, canarySession, canaryInlinePII, "users_email_key"} {
		if strings.Contains(logs, canary) {
			t.Fatalf("PII / SQL parameter leaked in pgx tracer logs (%q): %s", canary, logs)
		}
	}
	for _, expected := range []string{
		traceReqID,
		`"db_op":"GetLoginUserByEmail"`,
		`"msg":"DB_SLOW_QUERY"`,
		`"db_op":"SELECT"`,
		`"msg":"DB_QUERY_ERROR"`,
		`"db_op":"CreateUser"`,
		`"pg_code":"23505"`,
	} {
		if !strings.Contains(logs, expected) {
			t.Fatalf("expected %s in pgx tracer logs, got:\n%s", expected, logs)
		}
	}
	if strings.Count(logs, `"msg":"DB_QUERY_ERROR"`) != 1 {
		t.Fatalf("expected pgx.ErrNoRows NOT to log DB_QUERY_ERROR, logs:\n%s", logs)
	}
}
