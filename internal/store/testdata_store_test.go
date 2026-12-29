package store

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/spiderb59/ringi/internal/testgen"
)

func TestTestdataCoordinator_RegistersOrgCleanersChildrenFirst(t *testing.T) {
	t.Parallel()
	st := &Store{}
	eng := testgen.NewEngine(testgen.NewRegistry(), time.Now)
	coord := NewTestdataCoordinator(st, eng)

	got := coord.RegisteredCleanerTypes()
	want := []string{
		TestdataEntityDelegation,
		TestdataEntityRequest,
		TestdataEntityRequestType,
		TestdataEntityUser,
		TestdataEntityRole,
		TestdataEntityDepartment,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("RegisteredCleanerTypes() mismatch (-want +got):\n%s", diff)
	}
}
