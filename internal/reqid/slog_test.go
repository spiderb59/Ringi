package reqid_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/reqid"
)

func TestSlogHandler_AttachesRequestIDWithoutDuplication(t *testing.T) {
	t.Parallel()

	const sampleID = "550e8400-e29b-41d4-a716-446655440000"

	t.Run("injects request_id from context", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		logger := slog.New(reqid.NewSlogHandler(slog.NewJSONHandler(&buf, nil)))

		ctx := reqid.WithID(context.Background(), sampleID)
		logger.InfoContext(ctx, "order approved", slog.String("step", "finance"))

		var line map[string]any
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Fatalf("unmarshal log json: %v (raw=%s)", err, buf.String())
		}
		if got := line[reqid.AttrKey]; got != sampleID {
			t.Fatalf("request_id = %v, want %q", got, sampleID)
		}
		if got := line["step"]; got != "finance" {
			t.Fatalf("step = %v, want finance", got)
		}
	})

	t.Run("omits request_id when absent from context", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		logger := slog.New(reqid.NewSlogHandler(slog.NewJSONHandler(&buf, nil)))

		logger.InfoContext(context.Background(), "background sweep")

		var line map[string]any
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Fatalf("unmarshal log json: %v", err)
		}
		if _, exists := line[reqid.AttrKey]; exists {
			t.Fatalf("unexpected request_id in unassociated log: %v", line)
		}
	})

	t.Run("does not duplicate request_id when already provided on record or WithAttrs", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		logger := slog.New(reqid.NewSlogHandler(slog.NewJSONHandler(&buf, nil)))
		ctx := reqid.WithID(context.Background(), sampleID)

		logger.InfoContext(ctx, "REQUEST", slog.String(reqid.AttrKey, sampleID))
		if count := strings.Count(buf.String(), `"request_id"`); count != 1 {
			t.Fatalf("expected 1 request_id key on explicit attr log, got %d: %s", count, buf.String())
		}

		buf.Reset()
		child := logger.With(slog.String(reqid.AttrKey, sampleID))
		child.InfoContext(ctx, "child log")
		if count := strings.Count(buf.String(), `"request_id"`); count != 1 {
			t.Fatalf("expected 1 request_id key on pre-bound WithAttrs log, got %d: %s", count, buf.String())
		}
	})

	t.Run("keeps request_id at top level even when child logger uses WithGroup", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		logger := slog.New(reqid.NewSlogHandler(slog.NewJSONHandler(&buf, nil))).WithGroup("db")
		ctx := reqid.WithID(context.Background(), sampleID)

		logger.InfoContext(ctx, "query complete", slog.String("op", "GetRequestByID"))

		var line map[string]any
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Fatalf("unmarshal grouped log json: %v (raw=%s)", err, buf.String())
		}
		if got := line[reqid.AttrKey]; got != sampleID {
			t.Fatalf("top-level request_id = %v, want %q (raw=%s)", got, sampleID, buf.String())
		}
	})
}
