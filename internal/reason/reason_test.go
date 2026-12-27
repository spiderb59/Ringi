package reason_test

import (
	"testing"

	"github.com/spiderb59/ringi/internal/reason"
)

func TestAll_UniqueAndValid(t *testing.T) {
	t.Parallel()

	all := reason.All()
	if len(all) == 0 {
		t.Fatal("All() returned empty slice")
	}
	seen := make(map[reason.Reason]bool, len(all))
	for _, r := range all {
		if r == "" {
			t.Fatal("empty reason found in All()")
		}
		if seen[r] {
			t.Fatalf("duplicate reason %q in All()", r)
		}
		seen[r] = true
		if !r.Valid() {
			t.Fatalf("reason %q from All() reported Valid() == false", r)
		}
	}
	if reason.Reason("not_a_real_reason").Valid() {
		t.Fatal("unknown reason reported Valid() == true")
	}

	orig := all[0]
	all[0] = reason.Reason("mutated")
	if reason.All()[0] != orig {
		t.Fatal("All() did not return a defensive copy")
	}
}
