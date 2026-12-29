package store

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DefaultSlowQueryThreshold is the execution duration above which pgx queries emit WARN logs.
const DefaultSlowQueryThreshold = 200 * time.Millisecond

// QueryTracerConfig configures the sanitized pgx.QueryTracer hook.
type QueryTracerConfig struct {
	Logger        *slog.Logger
	SlowThreshold time.Duration
	Clock         func() time.Time
}

type queryTraceSpanKey struct{}

type queryTraceSpan struct {
	op    string
	start time.Time
}

// QueryTracer implements pgx.QueryTracer with request_id correlation and strict PII/SQL-parameter redaction.
// Neither SQL bind arguments (data.Args), raw ad-hoc SQL literals, nor PgError Detail/Message strings
// are ever retained or logged.
type QueryTracer struct {
	logger        *slog.Logger
	slowThreshold time.Duration
	clock         func() time.Time
	queryCount    atomic.Int64
}

var _ pgx.QueryTracer = (*QueryTracer)(nil)

// NewQueryTracer constructs a sanitized pgx.QueryTracer.
func NewQueryTracer(cfg QueryTracerConfig) *QueryTracer {
	slow := cfg.SlowThreshold
	if slow <= 0 {
		slow = DefaultSlowQueryThreshold
	}
	clk := cfg.Clock
	if clk == nil {
		clk = time.Now
	}
	return &QueryTracer{
		logger:        cfg.Logger,
		slowThreshold: slow,
		clock:         clk,
	}
}

// QueryCount returns the total number of completed queries observed by this tracer.
func (t *QueryTracer) QueryCount() int64 {
	if t == nil {
		return 0
	}
	return t.queryCount.Load()
}

func (t *QueryTracer) resolveLogger() *slog.Logger {
	if t != nil && t.logger != nil {
		return t.logger
	}
	return slog.Default()
}

// TraceQueryStart records the sanitized SQL operation identifier and start timestamp in ctx.
// data.Args is intentionally ignored so credentials, hashes, and PII never enter trace state.
func (t *QueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if t == nil {
		return ctx
	}
	span := queryTraceSpan{
		op:    classifySQLOperation(data.SQL),
		start: t.clock(),
	}
	return context.WithValue(ctx, queryTraceSpanKey{}, span)
}

// TraceQueryEnd emits structured slog records correlated via ctx (reqid.NewSlogHandler).
func (t *QueryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	if t == nil {
		return
	}
	t.queryCount.Add(1)

	span, ok := ctx.Value(queryTraceSpanKey{}).(queryTraceSpan)
	if !ok {
		return
	}
	dur := t.clock().Sub(span.start)
	if dur < 0 {
		dur = 0
	}
	durMS := float64(dur.Microseconds()) / 1000.0
	logger := t.resolveLogger()

	if data.Err != nil && !errors.Is(data.Err, pgx.ErrNoRows) {
		level := slog.LevelError
		errClass := "db_error"
		if errors.Is(data.Err, context.Canceled) || errors.Is(data.Err, context.DeadlineExceeded) {
			level = slog.LevelWarn
			errClass = "context_cancelled"
		}
		attrs := []slog.Attr{
			slog.String("db_op", span.op),
			slog.Float64("duration_ms", durMS),
			slog.String("error_class", errClass),
		}
		var pgErr *pgconn.PgError
		if errors.As(data.Err, &pgErr) && pgErr.Code != "" {
			// Log only the 5-character SQLSTATE code — never PgError.Detail or PgError.Message,
			// which can echo unique-constraint column values such as user email addresses.
			attrs = append(attrs, slog.String("pg_code", pgErr.Code))
		}
		logger.LogAttrs(ctx, level, "DB_QUERY_ERROR", attrs...)
		return
	}

	if dur >= t.slowThreshold {
		logger.LogAttrs(ctx, slog.LevelWarn, "DB_SLOW_QUERY",
			slog.String("db_op", span.op),
			slog.Float64("duration_ms", durMS),
		)
		return
	}

	if logger.Enabled(ctx, slog.LevelDebug) {
		logger.LogAttrs(ctx, slog.LevelDebug, "DB_QUERY",
			slog.String("db_op", span.op),
			slog.Float64("duration_ms", durMS),
		)
	}
}

// classifySQLOperation extracts either the sqlc query identifier (`-- name: Foo :one`) or
// the uppercase leading SQL command verb, stripping any raw SQL text or inline literals.
func classifySQLOperation(rawSQL string) string {
	s := strings.TrimSpace(rawSQL)
	if strings.HasPrefix(s, "-- name:") {
		rest := strings.TrimSpace(strings.TrimPrefix(s, "-- name:"))
		if idx := strings.IndexAny(rest, " \t\r\n:"); idx > 0 {
			candidate := rest[:idx]
			if isSafeSQLIdentifier(candidate) {
				return candidate
			}
		}
	}

	// Strip leading line/block comments before reading the leading SQL verb.
	for {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "--") {
			if nl := strings.IndexByte(s, '\n'); nl >= 0 {
				s = s[nl+1:]
				continue
			}
			return "SQL"
		}
		if strings.HasPrefix(s, "/*") {
			if end := strings.Index(s, "*/"); end >= 0 {
				s = s[end+2:]
				continue
			}
			return "SQL"
		}
		break
	}

	end := 0
	for end < len(s) && ((s[end] >= 'a' && s[end] <= 'z') || (s[end] >= 'A' && s[end] <= 'Z')) {
		end++
	}
	if end == 0 {
		return "SQL"
	}
	switch verb := strings.ToUpper(s[:end]); verb {
	case "SELECT", "INSERT", "UPDATE", "DELETE", "WITH", "BEGIN", "COMMIT", "ROLLBACK",
		"SAVEPOINT", "RELEASE", "CREATE", "ALTER", "DROP", "SET":
		return verb
	default:
		return "SQL"
	}
}

func isSafeSQLIdentifier(s string) bool {
	if s == "" || len(s) > 96 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isAlpha && !isDigit && c != '_' {
			return false
		}
	}
	return true
}
