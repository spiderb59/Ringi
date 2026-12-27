package notify

import (
	"errors"
	"testing"
	"time"
)

func TestDelegationWindowBoundaries(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	d := Delegation{
		ID:          "d1",
		PrincipalID: "principal",
		DelegateID:  "delegate",
		StartsAt:    start,
		EndsAt:      end,
	}

	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"before start", start.Add(-time.Second), false},
		{"exact start inclusive", start, true},
		{"midpoint", start.Add(12 * time.Hour), true},
		{"just before end", end.Add(-time.Nanosecond), true},
		{"exact end exclusive", end, false},
		{"after end", end.Add(time.Minute), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := d.IsActiveAt(tc.at); got != tc.want {
				t.Fatalf("IsActiveAt(%v) = %v, want %v", tc.at, got, tc.want)
			}
		})
	}

	t.Run("revoked", func(t *testing.T) {
		t.Parallel()
		rev := d
		revoked := start.Add(time.Hour)
		rev.RevokedAt = &revoked
		if rev.IsActiveAt(start.Add(2 * time.Hour)) {
			t.Fatal("revoked delegation must not be active")
		}
	})
}

func TestValidateDelegationInput(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	if err := ValidateDelegationInput("u1", "u1", start, end, ""); err == nil {
		t.Fatal("expected self-delegation error")
	}
	if err := ValidateDelegationInput("u1", "u2", start, start, ""); err == nil {
		t.Fatal("expected ends_at == starts_at error")
	}
	if err := ValidateDelegationInput("u1", "u2", end, start, ""); err == nil {
		t.Fatal("expected ends_at < starts_at error")
	}
	if err := ValidateDelegationInput("u1", "u2", start, end, "vacation"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCanActAsDelegate(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	end := start.Add(48 * time.Hour)
	active := []Delegation{{
		PrincipalID: "boss",
		DelegateID:  "proxy",
		StartsAt:    start,
		EndsAt:      end,
	}}
	mid := start.Add(time.Hour)

	// Direct assignee needs no on_behalf_of.
	if onBehalf, err := CanActAsDelegate("boss", "boss", "app", active, mid); err != nil || onBehalf != "" {
		t.Fatalf("direct assignee: got (%q, %v), want (\"\", nil)", onBehalf, err)
	}
	// Active delegate acts on behalf of boss.
	if onBehalf, err := CanActAsDelegate("proxy", "boss", "app", active, mid); err != nil || onBehalf != "boss" {
		t.Fatalf("active delegate: got (%q, %v), want (\"boss\", nil)", onBehalf, err)
	}
	// Delegate who is also the applicant is forbidden (no self-approval via proxy).
	if _, err := CanActAsDelegate("proxy", "boss", "proxy", active, mid); !errors.Is(err, ErrForbidden) {
		t.Fatalf("delegate-is-applicant: got %v, want ErrForbidden", err)
	}
	// Expired delegation masks as ErrNotFound (404).
	if _, err := CanActAsDelegate("proxy", "boss", "app", active, end); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired delegation: got %v, want ErrNotFound", err)
	}
}
