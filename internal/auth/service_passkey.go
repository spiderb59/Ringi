package auth

import (
	"context"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/reason"
)

// PasskeyCeremonyBegin carries marshaled WebAuthn browser options JSON and the ceremony pre-auth token.
type PasskeyCeremonyBegin struct {
	OptionsJSON   []byte
	CeremonyToken PreAuthToken
	ExpiresAt     time.Time
	IssuedAt      time.Time
}

// FinishPasskeyLoginInput carries tokens, raw browser assertion JSON, and client metadata for passkey 2FA.
type FinishPasskeyLoginInput struct {
	PreAuthToken  PreAuthToken
	CeremonyToken PreAuthToken
	AssertionJSON []byte
	UserAgent     string
	IPAddress     string
}

// FinishPasskeyRegistrationInput carries the caller ID, optional ceremony token, device label, and attestation JSON.
type FinishPasskeyRegistrationInput struct {
	UserID          string
	CeremonyToken   PreAuthToken
	Label           string
	AttestationJSON []byte
}

// BeginPasskeyLogin issues a WebAuthn assertion challenge for an active user in the 2fa_pending state.
func (s *Service) BeginPasskeyLogin(ctx context.Context, preTok PreAuthToken) (PasskeyCeremonyBegin, error) {
	if s.passkeys == nil {
		return PasskeyCeremonyBegin{}, ErrPasskeysUnavailable
	}
	pendingUserID, err := s.resolvePending2FAUserID(ctx, preTok)
	if err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	profile, creds, err := s.loadActivePasskeyUser(ctx, pendingUserID)
	if err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	chID, err := s.newID()
	if err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	optionsBytes, pkCh, pkTok, err := s.passkeys.BeginLogin(chID, PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	})
	if err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	if err := s.passkeyChallenges.CreatePasskeyChallenge(ctx, pkCh); err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	return PasskeyCeremonyBegin{
		OptionsJSON:   optionsBytes,
		CeremonyToken: pkTok,
		ExpiresAt:     pkCh.ExpiresAt,
		IssuedAt:      s.clock(),
	}, nil
}

// FinishPasskeyLogin verifies a WebAuthn 2FA assertion, records failure audits when invalid, and issues a MethodPasskey session.
func (s *Service) FinishPasskeyLogin(ctx context.Context, in FinishPasskeyLoginInput) (SessionIssued, error) {
	if s.passkeys == nil {
		return SessionIssued{}, ErrPasskeysUnavailable
	}
	pendingUserID, err := s.resolvePending2FAUserID(ctx, in.PreAuthToken)
	if err != nil {
		return SessionIssued{}, err
	}

	var pkCh PasskeyChallenge
	if tok := strings.TrimSpace(string(in.CeremonyToken)); tok != "" {
		pkCh, err = s.passkeyChallenges.GetPasskeyChallengeByToken(ctx, PreAuthToken(tok), ChallengeKindWebAuthnLogin)
	} else {
		pkCh, err = s.passkeyChallenges.GetLatestPasskeyChallengeForUser(ctx, pendingUserID, ChallengeKindWebAuthnLogin)
	}
	if err != nil || pkCh.UserID != pendingUserID {
		return SessionIssued{}, ErrInvalidChallenge
	}

	profile, creds, err := s.loadActivePasskeyUser(ctx, pendingUserID)
	if err != nil {
		return SessionIssued{}, err
	}

	consumedCh, loginRes, vErr := s.passkeys.FinishLogin(pkCh, PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	}, in.AssertionJSON)
	if vErr != nil {
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:      profile.ID,
			DepartmentID: profile.DepartmentID,
			EventType:    "auth.2fa_failed",
			EntityType:   "auth_challenge",
			EntityID:     pkCh.ID,
			Metadata: map[string]any{
				"method": string(MethodPasskey),
				"reason": vErr.Error(),
			},
		})
		return SessionIssued{}, ErrUnauthenticated
	}

	now := s.clock()
	sessID, err := s.newID()
	if err != nil {
		return SessionIssued{}, err
	}
	sess, rawSessTok, err := NewSession(
		sessID,
		profile.ID,
		MethodPasskey,
		in.UserAgent,
		in.IPAddress,
		s.clock,
		s.sessionTTL,
	)
	if err != nil {
		return SessionIssued{}, err
	}
	if len(s.csrfSecret) > 0 {
		sess.CSRFTokenHash = HashCSRFToken(s.CSRFTokenForSession(sess.ID))
	}
	if _, err := s.passkeyCommitter.CompletePasskeyLoginAndCreateSession(ctx, consumedCh.ID, loginRes, sess, profile.DepartmentID); err != nil {
		return SessionIssued{}, err
	}

	return SessionIssued{
		Token:      rawSessTok,
		ExpiresAt:  sess.ExpiresAt,
		IssuedAt:   now,
		RememberMe: false,
		AuthMethod: MethodPasskey,
	}, nil
}

// BeginPasskeyRegistration starts a WebAuthn credential creation ceremony for an authenticated user.
func (s *Service) BeginPasskeyRegistration(ctx context.Context, userID string) (PasskeyCeremonyBegin, error) {
	if s.passkeys == nil {
		return PasskeyCeremonyBegin{}, ErrPasskeysUnavailable
	}
	profile, creds, err := s.loadActivePasskeyUser(ctx, userID)
	if err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	chID, err := s.newID()
	if err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	optionsBytes, pkCh, regTok, err := s.passkeys.BeginRegistration(chID, PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	})
	if err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	if err := s.passkeyChallenges.CreatePasskeyChallenge(ctx, pkCh); err != nil {
		return PasskeyCeremonyBegin{}, err
	}
	return PasskeyCeremonyBegin{
		OptionsJSON:   optionsBytes,
		CeremonyToken: regTok,
		ExpiresAt:     pkCh.ExpiresAt,
		IssuedAt:      s.clock(),
	}, nil
}

// FinishPasskeyRegistration verifies an attestation response against the active registration ceremony and persists the credential.
func (s *Service) FinishPasskeyRegistration(ctx context.Context, in FinishPasskeyRegistrationInput) (PasskeyCredential, error) {
	if s.passkeys == nil {
		return PasskeyCredential{}, ErrPasskeysUnavailable
	}
	var (
		pkCh PasskeyChallenge
		err  error
	)
	if tok := strings.TrimSpace(string(in.CeremonyToken)); tok != "" {
		pkCh, err = s.passkeyChallenges.GetPasskeyChallengeByToken(ctx, PreAuthToken(tok), ChallengeKindWebAuthnRegister)
	} else {
		pkCh, err = s.passkeyChallenges.GetLatestPasskeyChallengeForUser(ctx, in.UserID, ChallengeKindWebAuthnRegister)
	}
	if err != nil || pkCh.UserID != in.UserID {
		return PasskeyCredential{}, &ValidationError{Field: "credential", Reason: reason.InvalidValue, Message: "no active passkey registration ceremony"}
	}

	profile, creds, err := s.loadActivePasskeyUser(ctx, in.UserID)
	if err != nil {
		return PasskeyCredential{}, err
	}

	consumedCh, newCred, vErr := s.passkeys.FinishRegistration(pkCh, PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	}, in.Label, in.AttestationJSON)
	if vErr != nil {
		return PasskeyCredential{}, &ValidationError{Field: "credential", Reason: reason.InvalidValue, Message: "passkey attestation verification failed"}
	}

	return s.passkeyCommitter.CompletePasskeyRegistration(ctx, consumedCh.ID, newCred)
}
