package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

func TestValidateNewPassword_MaxLength(t *testing.T) {
	t.Parallel()

	exactly256 := strings.Repeat("a", auth.MaxPasswordRunes)
	if err := auth.ValidateNewPassword(exactly256); err != nil {
		t.Fatalf("256-rune password rejected: %v", err)
	}

	tooLong := strings.Repeat("あ", auth.MaxPasswordRunes+1)
	var valErr *auth.ValidationError
	if err := auth.ValidateNewPassword(tooLong); !errors.As(err, &valErr) || valErr.Field != "password" {
		t.Fatalf("257-rune password err = %v, want *ValidationError(password)", err)
	}
}

func TestArgon2Limiter_CapTimeoutAndCancel(t *testing.T) {
	t.Parallel()

	lim := auth.NewArgon2Limiter(1, 30*time.Millisecond)
	release, err := lim.Acquire(context.Background())
	if err != nil {
		t.Fatalf("first Acquire failed: %v", err)
	}

	if _, err := lim.Acquire(context.Background()); !errors.Is(err, auth.ErrPasswordHashBusy) {
		t.Fatalf("contended Acquire err = %v, want ErrPasswordHashBusy", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := lim.Acquire(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Acquire err = %v, want context.Canceled", err)
	}

	release()
	release2, err := lim.Acquire(context.Background())
	if err != nil {
		t.Fatalf("Acquire after release failed: %v", err)
	}
	release2()
}
