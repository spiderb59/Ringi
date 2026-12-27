package testgen

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeJobProcessor struct {
	calls atomic.Int32
	done  chan struct{}
}

func (p *fakeJobProcessor) ProcessNext(context.Context) (bool, error) {
	n := p.calls.Add(1)
	if n == 1 {
		return false, errors.New("transient db timeout")
	}
	if n == 2 {
		close(p.done)
		return false, nil
	}
	return false, nil
}

func TestWorker_RetriesAndLogsOnProcessNextError(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	proc := &fakeJobProcessor{done: make(chan struct{})}
	w := NewWorker(proc, 10*time.Millisecond)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	stopped := w.Start(ctx)
	select {
	case <-proc.done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not retry ProcessNext after transient error")
	}
	cancel()
	<-stopped

	if got := proc.calls.Load(); got < 2 {
		t.Fatalf("ProcessNext calls = %d, want >= 2", got)
	}
	logged := buf.String()
	if !strings.Contains(logged, "testdata worker failed processing job") || !strings.Contains(logged, "transient db timeout") {
		t.Fatalf("expected structured error log with cause, got: %s", logged)
	}
	if !strings.Contains(logged, `"consecutive_errors":1`) {
		t.Fatalf("expected consecutive_errors=1 in log, got: %s", logged)
	}
}
