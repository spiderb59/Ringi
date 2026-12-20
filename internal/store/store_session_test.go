package store

import (
	"errors"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

func TestConsumeChallengeAndCreateSession_AtomicityAndReplayRejection(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, authSt := newTestUnit2Stores(t)

	dept, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code: "eng", NameJA: "開発部", NameEN: "Engineering", IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment() error = %v", err)
	}
	user, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email: "dev@ringi.local", PasswordHash: "hash", DisplayNameJA: "開発者", DisplayNameEN: "Developer",
		DepartmentID: dept.ID, Tier: org.TierEmployee, Locale: "ja", IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	chUUID, _ := NewUUID()
	ch, preTok, _, err := auth.IssueEmailOTPChallenge(chUUID.String(), user.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	if err != nil {
		t.Fatalf("IssueEmailOTPChallenge() error = %v", err)
	}
	if err := authSt.CreateEmailOTPChallenge(ctx, ch); err != nil {
		t.Fatalf("CreateEmailOTPChallenge() error = %v", err)
	}

	// Pre-auth token rejected by GetSessionByToken before DB query.
	if _, _, err := authSt.GetSessionByToken(ctx, string(preTok)); !errors.Is(err, auth.ErrInvalidSessionToken) {
		t.Fatalf("GetSessionByToken(preTok) error = %v, want %v", err, auth.ErrInvalidSessionToken)
	}

	// 1. Atomicity: if CreateSession fails, ConsumeAuthChallenge rolls back so challenge remains unconsumed.
	sessUUID1, _ := NewUUID()
	sess1, _, _ := auth.NewSession(sessUUID1.String(), user.ID, auth.MethodEmailOTP, "ua", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	db.failNextOp = "CreateSession"
	if _, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch.ID, sess1, dept.ID); err == nil {
		t.Fatal("expected simulated CreateSession error, got nil")
	}
	reloadedCh, err := authSt.GetEmailOTPChallengeByToken(ctx, preTok)
	if err != nil || reloadedCh.ConsumedAt != nil {
		t.Fatalf("challenge should remain unconsumed after tx rollback: ch=%+v err=%v", reloadedCh, err)
	}

	// 2. First clean completion succeeds and emits auth.login_succeeded.
	auditsBefore := len(db.audits)
	createdSess, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch.ID, sess1, dept.ID)
	if err != nil {
		t.Fatalf("ConsumeChallengeAndCreateSession() error = %v", err)
	}
	if createdSess.ID != sess1.ID {
		t.Fatalf("createdSess.ID = %s, want %s", createdSess.ID, sess1.ID)
	}
	if len(db.audits) != auditsBefore+1 || db.audits[len(db.audits)-1].EventType != "auth.login_succeeded" {
		t.Fatalf("expected auth.login_succeeded audit event, got %+v", db.audits)
	}

	// 3. Replay of already-consumed challenge returns auth.ErrChallengeConsumed and creates zero extra sessions.
	sessUUID2, _ := NewUUID()
	sess2, _, _ := auth.NewSession(sessUUID2.String(), user.ID, auth.MethodEmailOTP, "ua", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	sessionsBeforeReplay := len(db.sessions)
	if _, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch.ID, sess2, dept.ID); !errors.Is(err, auth.ErrChallengeConsumed) {
		t.Fatalf("replay ConsumeChallengeAndCreateSession() error = %v, want %v", err, auth.ErrChallengeConsumed)
	}
	if len(db.sessions) != sessionsBeforeReplay {
		t.Fatalf("replay created an extra session: count=%d, want %d", len(db.sessions), sessionsBeforeReplay)
	}
}
