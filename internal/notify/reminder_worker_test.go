package notify

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type fakeStaleStep struct {
	id          string
	activatedAt time.Time
	remindedAt  *time.Time
}

type fakeSweeper struct {
	mu    sync.Mutex
	steps []fakeStaleStep
	runs  int
}

func (f *fakeSweeper) SweepStaleSteps(_ context.Context, cutoff time.Time, now time.Time) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs++
	count := 0
	for i := range f.steps {
		if f.steps[i].remindedAt != nil {
			continue
		}
		if !f.steps[i].activatedAt.After(cutoff) {
			t := now
			f.steps[i].remindedAt = &t
			count++
		}
	}
	return count, nil
}

func TestReminderWorker_Exact72HourBoundaryAndShutdown(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		base := time.Now().UTC()
		sw := &fakeSweeper{
			steps: []fakeStaleStep{
				{id: "just-under", activatedAt: base.Add(-(72*time.Hour - time.Second))},
				{id: "exact-72h", activatedAt: base.Add(-72 * time.Hour)},
			},
		}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		w := NewReminderWorker(sw, 10*time.Minute, StaleStepThreshold, time.Now, nil)
		done := make(chan struct{})
		go func() {
			defer close(done)
			w.Run(ctx)
		}()

		// Advance one tick: exact-72h is reminded, just-under (71h59m59s) is untouched.
		time.Sleep(10 * time.Minute)
		synctest.Wait()

		sw.mu.Lock()
		runs := sw.runs
		sw.mu.Unlock()
		if runs != 1 {
			t.Fatalf("expected 1 sweep after one 10m tick, got %d", runs)
		}

		cancel()
		synctest.Wait()
		<-done
	})
}

func TestReminderWorker_BoundaryIdempotentAtFixedClock(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	sw := &fakeSweeper{
		steps: []fakeStaleStep{
			{id: "71h59m59s", activatedAt: now.Add(-(72*time.Hour - time.Second))},
			{id: "72h00m00s", activatedAt: now.Add(-72 * time.Hour)},
		},
	}
	w := NewReminderWorker(sw, 15*time.Minute, StaleStepThreshold, func() time.Time { return now }, nil)

	n, err := w.RunOnce(t.Context())
	if err != nil {
		t.Fatalf("RunOnce #1 error: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected 1 reminder sent at 72h boundary, got %d", n)
	}
	if sw.steps[0].remindedAt != nil {
		t.Fatal("71h59m59s step must NOT be reminded")
	}
	if sw.steps[1].remindedAt == nil {
		t.Fatal("72h00m00s step MUST be reminded")
	}

	// Second run is idempotent.
	n2, err := w.RunOnce(t.Context())
	if err != nil {
		t.Fatalf("RunOnce #2 error: %v", err)
	}
	if n2 != 0 {
		t.Fatalf("expected 0 reminders on idempotent repeat, got %d", n2)
	}
}
