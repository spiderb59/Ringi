package store

import (
	"errors"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

func TestPasskeyPersistence_BackupStateCloneGuardAndIDOR(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, authSt := newTestUnit2Stores(t)

	dept, _ := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code: "sec", NameJA: "情報セキュリティ室", NameEN: "Security", IsActive: true,
	})
	alice, _ := orgSt.CreateUser(ctx, CreateUserInput{
		Email: "alice@ringi.local", PasswordHash: "hash", DisplayNameJA: "アリス", DisplayNameEN: "Alice",
		DepartmentID: dept.ID, Tier: org.TierManager, Locale: "ja", IsActive: true,
	})
	bob, _ := orgSt.CreateUser(ctx, CreateUserInput{
		Email: "bob@ringi.local", PasswordHash: "hash", DisplayNameJA: "ボブ", DisplayNameEN: "Bob",
		DepartmentID: dept.ID, Tier: org.TierManager, Locale: "ja", IsActive: true,
	})

	// Register a passkey for Alice (initial SignCount=5, BackupEligible=true, BackupState=false).
	regChUUID, _ := NewUUID()
	regTok := auth.PreAuthToken("r2fa_test_register_token_alice_0001")
	regTokHash, _ := auth.HashPreAuthToken(regTok)
	regCh := auth.PasskeyChallenge{
		ID:           regChUUID.String(),
		UserID:       alice.ID,
		Kind:         auth.ChallengeKindWebAuthnRegister,
		TokenHash:    regTokHash,
		CeremonyData: []byte(`{"challenge":"abc"}`),
		ExpiresAt:    db.now.Add(5 * time.Minute),
		CreatedAt:    db.now,
	}
	if err := authSt.CreatePasskeyChallenge(ctx, regCh); err != nil {
		t.Fatalf("CreatePasskeyChallenge(register) error = %v", err)
	}

	savedCred, err := authSt.CompletePasskeyRegistration(ctx, regCh.ID, auth.PasskeyCredential{
		UserID:          alice.ID,
		CredentialID:    []byte("cred-raw-alice-1"),
		PublicKey:       []byte("cose-pub-key"),
		SignCount:       5,
		AttestationType: "none",
		Transports:      []string{"internal"},
		BackupEligible:  true,
		BackupState:     false,
		Label:           "MacBook Touch ID",
	})
	if err != nil {
		t.Fatalf("CompletePasskeyRegistration() error = %v", err)
	}

	// Cross-user IDOR: Bob attempting to rename or delete Alice's passkey gets auth.ErrPasskeyNotFound.
	if _, err := authSt.UpdatePasskeyLabelForUser(ctx, bob.ID, savedCred.ID, "Hijacked"); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("UpdatePasskeyLabelForUser(cross-user) error = %v, want %v", err, auth.ErrPasskeyNotFound)
	}
	if err := authSt.DeletePasskeyForUser(ctx, bob.ID, savedCred.ID); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("DeletePasskeyForUser(cross-user) error = %v, want %v", err, auth.ErrPasskeyNotFound)
	}

	// Login ceremony completion: non-monotonic sign_count (5 -> 5) rejected at SQL guard and rolls back challenge consume!
	loginChUUID, _ := NewUUID()
	loginTok := auth.PreAuthToken("r2fa_test_login_token_alice_000002")
	loginTokHash, _ := auth.HashPreAuthToken(loginTok)
	loginCh := auth.PasskeyChallenge{
		ID:           loginChUUID.String(),
		UserID:       alice.ID,
		Kind:         auth.ChallengeKindWebAuthnLogin,
		TokenHash:    loginTokHash,
		CeremonyData: []byte(`{"challenge":"def"}`),
		ExpiresAt:    db.now.Add(5 * time.Minute),
		CreatedAt:    db.now,
	}
	if err := authSt.CreatePasskeyChallenge(ctx, loginCh); err != nil {
		t.Fatalf("CreatePasskeyChallenge(login) error = %v", err)
	}

	sessUUID, _ := NewUUID()
	sess, _, _ := auth.NewSession(sessUUID.String(), alice.ID, auth.MethodPasskey, "ua", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)

	_, err = authSt.CompletePasskeyLoginAndCreateSession(ctx, loginCh.ID, auth.PasskeyLoginResult{
		UserID:          alice.ID,
		CredentialRowID: savedCred.ID,
		NewSignCount:    5, // stale / cloned!
		BackupState:     true,
		AuthMethod:      auth.MethodPasskey,
		VerifiedAt:      db.now.Add(10 * time.Second),
	}, sess, dept.ID)
	if !errors.Is(err, auth.ErrPasskeyCloned) {
		t.Fatalf("CompletePasskeyLoginAndCreateSession(sign_count 5->5) error = %v, want %v", err, auth.ErrPasskeyCloned)
	}

	// Valid monotonic login (5 -> 6, BackupState false -> true) updates sign_count, backup_state, and last_used_at!
	verifiedAt := db.now.Add(15 * time.Second)
	if _, err := authSt.CompletePasskeyLoginAndCreateSession(ctx, loginCh.ID, auth.PasskeyLoginResult{
		UserID:          alice.ID,
		CredentialRowID: savedCred.ID,
		NewSignCount:    6,
		BackupState:     true,
		AuthMethod:      auth.MethodPasskey,
		VerifiedAt:      verifiedAt,
	}, sess, dept.ID); err != nil {
		t.Fatalf("CompletePasskeyLoginAndCreateSession(valid 5->6) error = %v", err)
	}

	creds, err := authSt.ListPasskeysByUser(ctx, alice.ID)
	if err != nil || len(creds) != 1 {
		t.Fatalf("ListPasskeysByUser(alice) = %+v, err=%v", creds, err)
	}
	if creds[0].SignCount != 6 || !creds[0].BackupState || creds[0].LastUsedAt == nil || !creds[0].LastUsedAt.Equal(verifiedAt) {
		t.Fatalf("passkey not updated on login: got SignCount=%d BackupState=%v LastUsedAt=%v", creds[0].SignCount, creds[0].BackupState, creds[0].LastUsedAt)
	}

	// Admin 2FA passkey reset deletes all passkeys for Alice and logs security.passkeys_reset.
	deleted, err := authSt.AdminResetUserPasskeys(ctx, alice.ID, bob.ID)
	if err != nil || deleted != 1 {
		t.Fatalf("AdminResetUserPasskeys() deleted=%d err=%v, want 1", deleted, err)
	}
	if db.audits[len(db.audits)-1].EventType != "security.passkeys_reset" {
		t.Fatalf("expected security.passkeys_reset audit event, got %q", db.audits[len(db.audits)-1].EventType)
	}
}
