package testgen_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/testgen"
)

func TestEngine_ZeroPatternsCompletesTruthfully(t *testing.T) {
	t.Parallel()

	reg := testgen.NewRegistry()
	eng := testgen.NewEngine(reg, time.Now)

	var recorded []testgen.RecordedEntity
	res, err := eng.Execute(context.Background(), testgen.RunRequest{
		BatchID: "00000000-0000-4000-8000-000000000001",
		Pattern: "all",
		Count:   2,
		Seed:    42,
	}, func(_ context.Context, rec testgen.RecordedEntity) error {
		recorded = append(recorded, rec)
		return nil
	})
	if err != nil {
		t.Fatalf("Execute(all) error = %v, want nil", err)
	}

	want := testgen.RunResult{
		RegisteredPatterns: 0,
		ExecutedPatterns:   0,
		GeneratedRecords:   0,
		CountsByPattern:    map[string]int{},
	}
	if diff := cmp.Diff(want, res); diff != "" {
		t.Fatalf("RunResult mismatch (-want +got):\n%s", diff)
	}
	if len(recorded) != 0 {
		t.Fatalf("recorded = %d, want 0", len(recorded))
	}
}

func TestEngine_SpecificUnregisteredPatternFailsTruthfully(t *testing.T) {
	t.Parallel()

	reg := testgen.NewRegistry()
	eng := testgen.NewEngine(reg, time.Now)

	_, err := eng.Execute(context.Background(), testgen.RunRequest{
		BatchID: "00000000-0000-4000-8000-000000000001",
		Pattern: "P1",
		Count:   1,
		Seed:    1,
	}, func(context.Context, testgen.RecordedEntity) error { return nil })
	if !errors.Is(err, testgen.ErrUnknownPattern) {
		t.Fatalf("Execute(P1) error = %v, want ErrUnknownPattern", err)
	}
}

func TestEngine_InjectedClockAndLedgerRecording(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	reg := testgen.NewRegistry()

	var observedTimes []time.Time
	reg.Register(testgen.Journey{
		Code: "P9",
		Name: "Stale step",
		Run: func(ctx context.Context, jctx testgen.JourneyContext) error {
			// Backdate 4 days using the injected Clock.
			backdated := jctx.Clock().Add(-96 * time.Hour)
			observedTimes = append(observedTimes, backdated)
			return jctx.Record(ctx, "request", "00000000-0000-4000-8000-000000000099")
		},
	})

	eng := testgen.NewEngine(reg, func() time.Time { return fixedNow })
	var ledger []testgen.RecordedEntity
	res, err := eng.Execute(context.Background(), testgen.RunRequest{
		BatchID: "00000000-0000-4000-8000-000000000010",
		Pattern: "P9",
		Count:   1,
		Seed:    99,
	}, func(_ context.Context, rec testgen.RecordedEntity) error {
		ledger = append(ledger, rec)
		return nil
	})
	if err != nil {
		t.Fatalf("Execute(P9) error = %v", err)
	}
	if res.GeneratedRecords != 1 || res.CountsByPattern["P9"] != 1 {
		t.Fatalf("unexpected RunResult: %+v", res)
	}
	wantBackdated := fixedNow.Add(-96 * time.Hour)
	if len(observedTimes) != 1 || !observedTimes[0].Equal(wantBackdated) {
		t.Fatalf("observedTimes = %v, want [%v]", observedTimes, wantBackdated)
	}
	if len(ledger) != 1 || ledger[0].Pattern != "P9" || ledger[0].EntityType != "request" {
		t.Fatalf("unexpected ledger: %+v", ledger)
	}
}

type fakeJobQueue struct {
	mu          sync.Mutex
	processed   int
	processedCh chan struct{}
}

func (q *fakeJobQueue) ProcessNext(context.Context) (bool, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.processed == 0 {
		q.processed++
		select {
		case q.processedCh <- struct{}{}:
		default:
		}
		return true, nil
	}
	return false, nil
}

func TestWorker_ProcessesAndStopsOnContextCancel(t *testing.T) {
	t.Parallel()

	fq := &fakeJobQueue{processedCh: make(chan struct{}, 1)}
	w := testgen.NewWorker(fq, time.Hour)

	ctx, cancel := context.WithCancel(context.Background())
	done := w.Start(ctx)
	w.Notify()

	select {
	case <-fq.processedCh:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("worker did not process queued job")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not exit cleanly after context cancellation")
	}
}
