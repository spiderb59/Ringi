package notify

import (
	"context"
	"log/slog"
	"time"
)

// StaleStepSweeper executes one idempotent sweep over active steps waiting >= threshold.
type StaleStepSweeper interface {
	SweepStaleSteps(ctx context.Context, cutoff time.Time, now time.Time) (int, error)
}

// ReminderWorker periodically triggers StaleStepSweeper until ctx is cancelled.
// Goroutine lifetime: exits cleanly when ctx.Done() closes.
type ReminderWorker struct {
	sweeper   StaleStepSweeper
	interval  time.Duration
	threshold time.Duration
	clock     func() time.Time
	logger    *slog.Logger
}

// NewReminderWorker constructs a ReminderWorker with sensible defaults.
func NewReminderWorker(
	sweeper StaleStepSweeper,
	interval time.Duration,
	threshold time.Duration,
	clock func() time.Time,
	logger *slog.Logger,
) *ReminderWorker {
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	if threshold <= 0 {
		threshold = StaleStepThreshold
	}
	if clock == nil {
		clock = time.Now
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &ReminderWorker{
		sweeper:   sweeper,
		interval:  interval,
		threshold: threshold,
		clock:     clock,
		logger:    logger,
	}
}

// Run ticks every interval and stops immediately when ctx is cancelled.
func (w *ReminderWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = w.RunOnce(ctx)
		}
	}
}

// RunOnce executes a single sweep using the configured clock and threshold.
func (w *ReminderWorker) RunOnce(ctx context.Context) (int, error) {
	now := w.clock()
	cutoff := now.Add(-w.threshold)
	count, err := w.sweeper.SweepStaleSteps(ctx, cutoff, now)
	if err != nil {
		w.logger.ErrorContext(ctx, "stale step reminder sweep failed", slog.Any("error", err))
		return 0, err
	}
	if count > 0 {
		w.logger.InfoContext(ctx, "stale step reminders dispatched", slog.Int("count", count))
	}
	return count, nil
}
