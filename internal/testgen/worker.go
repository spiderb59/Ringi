package testgen

import (
	"context"
	"log/slog"
	"time"
)

// JobProcessor claims and executes the next queued generation job from persistent storage.
type JobProcessor interface {
	ProcessNext(ctx context.Context) (processed bool, err error)
}

const maxWorkerBackoff = 5 * time.Second

// Worker polls and processes queued test-data generation jobs until its context is cancelled.
type Worker struct {
	processor         JobProcessor
	pollInterval      time.Duration
	consecutiveErrors int
	// Size 1 coalesces wake signals without blocking HTTP/CLI callers when the worker is busy.
	wakeCh chan struct{}
}

// NewWorker constructs a bounded background Worker for testdata.generate jobs.
func NewWorker(processor JobProcessor, pollInterval time.Duration) *Worker {
	if pollInterval <= 0 {
		pollInterval = 250 * time.Millisecond
	}
	return &Worker{
		processor:    processor,
		pollInterval: pollInterval,
		wakeCh:       make(chan struct{}, 1),
	}
}

// Notify nudges the worker to check for queued jobs immediately without blocking.
func (w *Worker) Notify() {
	select {
	case w.wakeCh <- struct{}{}:
	default:
	}
}

// Start runs the worker goroutine until ctx is cancelled; callers must wait on the returned channel before closing DB pools.
func (w *Worker) Start(ctx context.Context) <-chan struct{} {
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(w.pollInterval)
		defer ticker.Stop()

		w.drain(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-w.wakeCh:
				w.drain(ctx)
			case <-ticker.C:
				w.drain(ctx)
			}
		}
	}()
	return stopped
}

func (w *Worker) retryBackoff() time.Duration {
	delay := w.pollInterval
	for i := 1; i < w.consecutiveErrors && delay < maxWorkerBackoff; i++ {
		delay *= 2
	}
	if delay > maxWorkerBackoff {
		return maxWorkerBackoff
	}
	return delay
}

func (w *Worker) drain(ctx context.Context) {
	for ctx.Err() == nil {
		processed, err := w.processor.ProcessNext(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			w.consecutiveErrors++
			backoff := w.retryBackoff()
			slog.ErrorContext(ctx, "testdata worker failed processing job",
				slog.Int("consecutive_errors", w.consecutiveErrors),
				slog.Duration("retry_backoff", backoff),
				slog.Any("err", err),
			)
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
			case <-timer.C:
			}
			return
		}
		w.consecutiveErrors = 0
		if !processed {
			return
		}
	}
}
