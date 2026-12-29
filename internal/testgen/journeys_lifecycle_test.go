package testgen

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

type stubLifecycleRunner struct {
	seen []string
	fail string
}

func (s *stubLifecycleRunner) RunLifecycleJourney(_ context.Context, spec LifecycleJourneySpec) (string, error) {
	if s.fail == spec.Code {
		return "", errors.New("boom")
	}
	s.seen = append(s.seen, spec.Code)
	return "req-" + spec.Code, nil
}

func TestRegisterLifecycleJourneys_AllPatternsAndRecording(t *testing.T) {
	t.Parallel()
	reg := NewRegistry()
	runner := &stubLifecycleRunner{}
	RegisterLifecycleJourneys(reg, runner)

	wantCodes := []string{"P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9", "P10"}
	if diff := cmp.Diff(wantCodes, reg.Codes()); diff != "" {
		t.Fatalf("Codes() mismatch (-want +got):\n%s", diff)
	}

	var recorded []string
	for _, code := range wantCodes {
		j, ok := reg.journeys[code]
		if !ok {
			t.Fatalf("pattern %s missing", code)
		}
		err := j.Run(context.Background(), JourneyContext{
			BatchID: "batch-1",
			Pattern: code,
			recordFn: func(_ context.Context, rec RecordedEntity) error {
				recorded = append(recorded, rec.EntityType+":"+rec.EntityID)
				return nil
			},
		})
		if err != nil {
			t.Fatalf("journey %s failed: %v", code, err)
		}
	}

	if len(recorded) != len(wantCodes) {
		t.Fatalf("expected %d recorded requests, got %d (%v)", len(wantCodes), len(recorded), recorded)
	}
}

func TestRegisterLifecycleJourneys_PropagatesRunnerError(t *testing.T) {
	t.Parallel()
	reg := NewRegistry()
	runner := &stubLifecycleRunner{fail: "P4"}
	RegisterLifecycleJourneys(reg, runner)

	j := reg.journeys["P4"]
	err := j.Run(context.Background(), JourneyContext{Pattern: "P4"})
	if err == nil {
		t.Fatal("expected error from failing runner, got nil")
	}
}
