package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// AuditRecorder appends immutable security and authentication audit events.
type AuditRecorder interface {
	RecordAuditEvent(ctx context.Context, entry AuditEntry) error
}

// LoginUserStore looks up primary login credentials and passkey count by email.
type LoginUserStore interface {
	GetAuthUserByEmail(ctx context.Context, email string) (UserRecord, error)
}

// OTPChallengeStore persists and loads pre-auth Email OTP challenges.
type OTPChallengeStore interface {
	CreateEmailOTPChallenge(ctx context.Context, ch Challenge) error
	GetEmailOTPChallengeByToken(ctx context.Context, token PreAuthToken) (Challenge, error)
	SaveRotatedEmailOTPChallenge(ctx context.Context, ch Challenge) error
}

// OTPAttemptStore increments failed Email OTP attempt counters atomically with failure auditing.
type OTPAttemptStore interface {
	RecordFailedOTPAttempt(ctx context.Context, challengeID, actorID string, meta map[string]any) (int, int, error)
}

// PasskeyChallengeStore persists and loads WebAuthn registration and login ceremony challenges.
type PasskeyChallengeStore interface {
	CreatePasskeyChallenge(ctx context.Context, ch PasskeyChallenge) error
	GetPasskeyChallengeByToken(ctx context.Context, token PreAuthToken, wantKind ChallengeKind) (PasskeyChallenge, error)
	GetLatestPasskeyChallengeForUser(ctx context.Context, userID string, wantKind ChallengeKind) (PasskeyChallenge, error)
}

// PasskeyCredentialReader lists a user's enrolled WebAuthn credentials for ceremony binding.
type PasskeyCredentialReader interface {
	ListPasskeysByUser(ctx context.Context, userID string) ([]PasskeyCredential, error)
}

// PasskeyCeremonyCommitter atomically commits verified WebAuthn login assertions and credential registrations.
type PasskeyCeremonyCommitter interface {
	CompletePasskeyLoginAndCreateSession(ctx context.Context, challengeID string, res PasskeyLoginResult, sess Session, departmentID string) (Session, error)
	CompletePasskeyRegistration(ctx context.Context, challengeID string, cred PasskeyCredential) (PasskeyCredential, error)
}

// SessionReader resolves active sessions by raw session token and updates telemetry timestamps.
type SessionReader interface {
	GetSessionByToken(ctx context.Context, rawToken string) (Session, bool, error)
	TouchSession(ctx context.Context, sessionID string) error
}

// SessionIssuer atomically consumes a verified 2FA challenge and creates a post-2FA session.
type SessionIssuer interface {
	ConsumeChallengeAndCreateSession(ctx context.Context, challengeID string, sess Session, departmentID string) (Session, error)
}

// AccountStore loads authenticated profiles and commits self-service password changes.
type AccountStore interface {
	GetAuthenticatedProfile(ctx context.Context, userID string) (AuthenticatedProfile, error)
	ChangeUserPassword(ctx context.Context, userID, currentSessionID, newPasswordHash string) (int, error)
}

// IDGenerator produces opaque RFC 4122 v4 UUID strings for challenges and sessions.
type IDGenerator func() (string, error)

// PasswordHasherFunc hashes a validated new password into PHC argon2id format.
type PasswordHasherFunc func(password string) (string, error)

// ServiceConfig wires concern-split persistence interfaces and collaborators into Service.
type ServiceConfig struct {
	Audit             AuditRecorder
	LoginUsers        LoginUserStore
	OTPChallenges     OTPChallengeStore
	OTPAttempts       OTPAttemptStore
	PasskeyChallenges PasskeyChallengeStore
	PasskeyReader     PasskeyCredentialReader
	PasskeyCommitter  PasskeyCeremonyCommitter
	Sessions          SessionReader
	SessionIssuer     SessionIssuer
	Accounts          AccountStore
	Mailer            OTPMailer
	Passkeys          *PasskeyService
	Clock             Clock
	NewID             IDGenerator
	HashPassword      PasswordHasherFunc
	Argon2DummyParams *Argon2Params
	OTPPolicy         OTPPolicy
	SessionTTL        time.Duration
}

// LoginResult carries the 2fa_pending challenge token, expiry, and available 2FA methods after primary login.
type LoginResult struct {
	PreAuthToken     PreAuthToken
	AvailableMethods []Method
	EmailOTPSent     bool
	ExpiresAt        time.Time
	IssuedAt         time.Time
}

// VerifyEmailOTPInput carries pre-auth token, 6-digit OTP code, and client metadata for session issuance.
type VerifyEmailOTPInput struct {
	PreAuthToken PreAuthToken
	Code         string
	UserAgent    string
	IPAddress    string
}

// SessionIssued carries a newly issued session token, expiry, remember-me policy, and completed 2FA method.
type SessionIssued struct {
	Token      SessionToken
	ExpiresAt  time.Time
	IssuedAt   time.Time
	RememberMe bool
	AuthMethod Method
}

// ResendOTPResult summarizes a rotated Email OTP delivery and next cooldown timestamp.
type ResendOTPResult struct {
	EmailOTPSent      bool
	ExpiresAt         time.Time
	ResendAvailableAt time.Time
}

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

// ChangePasswordInput carries the caller ID, current session ID, and current/new plaintext passwords.
type ChangePasswordInput struct {
	UserID           string
	CurrentSessionID string
	CurrentPassword  string
	NewPassword      string
}

// Service orchestrates multi-step login, Email OTP 2FA, WebAuthn Passkey ceremonies, session verification, and password changes.
type Service struct {
	audit             AuditRecorder
	loginUsers        LoginUserStore
	otpChallenges     OTPChallengeStore
	otpAttempts       OTPAttemptStore
	passkeyChallenges PasskeyChallengeStore
	passkeyReader     PasskeyCredentialReader
	passkeyCommitter  PasskeyCeremonyCommitter
	sessions          SessionReader
	sessionIssuer     SessionIssuer
	accounts          AccountStore
	mailer            OTPMailer
	passkeys          *PasskeyService
	clock             Clock
	newID             IDGenerator
	hashPassword      PasswordHasherFunc
	dummyParams       Argon2Params
	otpPolicy         OTPPolicy
	sessionTTL        time.Duration

	dummyOnce sync.Once
	dummyPHC  string
}

// NewService constructs a concrete authentication domain Service with safe defaults.
func NewService(cfg ServiceConfig) *Service {
	clock := resolveClock(cfg.Clock)
	newID := cfg.NewID
	if newID == nil {
		newID = generateUUIDv4
	}
	hashPw := cfg.HashPassword
	if hashPw == nil {
		hashPw = HashPassword
	}
	dummyParams := DefaultArgon2Params()
	if cfg.Argon2DummyParams != nil {
		dummyParams = *cfg.Argon2DummyParams
	}
	otpPol := cfg.OTPPolicy
	if otpPol.TTL <= 0 {
		otpPol = DefaultOTPPolicy()
	}
	sessTTL := cfg.SessionTTL
	if sessTTL <= 0 {
		sessTTL = DefaultSessionTTL
	}
	return &Service{
		audit:             cfg.Audit,
		loginUsers:        cfg.LoginUsers,
		otpChallenges:     cfg.OTPChallenges,
		otpAttempts:       cfg.OTPAttempts,
		passkeyChallenges: cfg.PasskeyChallenges,
		passkeyReader:     cfg.PasskeyReader,
		passkeyCommitter:  cfg.PasskeyCommitter,
		sessions:          cfg.Sessions,
		sessionIssuer:     cfg.SessionIssuer,
		accounts:          cfg.Accounts,
		mailer:            cfg.Mailer,
		passkeys:          cfg.Passkeys,
		clock:             clock,
		newID:             newID,
		hashPassword:      hashPw,
		dummyParams:       dummyParams,
		otpPolicy:         otpPol,
		sessionTTL:        sessTTL,
	}
}

// AuthenticateSession validates a raw session token (rejecting pre-auth tokens), verifies active user status,
// touches session telemetry best-effort, and returns the caller Principal.
func (s *Service) AuthenticateSession(ctx context.Context, rawToken string) (Principal, error) {
	if s == nil || s.sessions == nil || s.accounts == nil || strings.TrimSpace(rawToken) == "" {
		return Principal{}, ErrUnauthenticated
	}
	sess, userActive, err := s.sessions.GetSessionByToken(ctx, rawToken)
	if err != nil {
		return Principal{}, ErrUnauthenticated
	}
	if err := ValidateSession(sess, userActive, s.clock()); err != nil {
		return Principal{}, ErrUnauthenticated
	}
	profile, err := s.accounts.GetAuthenticatedProfile(ctx, sess.UserID)
	if err != nil || !profile.IsActive {
		return Principal{}, ErrUnauthenticated
	}

	// Deliberately ignore telemetry touch failure so transient write contention does not drop valid requests.
	_ = s.sessions.TouchSession(ctx, sess.ID)

	return Principal{
		UserID:      profile.ID,
		SessionID:   sess.ID,
		CSRFToken:   sess.CSRFToken,
		AuthMethod:  sess.AuthMethod,
		Roles:       profile.Roles,
		Permissions: profile.Permissions,
	}, nil
}

// Login verifies primary email/password credentials with timing parity, issues a 2fa_pending Email OTP challenge,
// delivers the verification email, and records audit events.
func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	trimmedEmail := strings.TrimSpace(email)
	user, err := s.loginUsers.GetAuthUserByEmail(ctx, trimmedEmail)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			if dummy := s.getDummyPasswordHash(); dummy != "" {
				// Deliberate dummy argon2id check so unknown-email timing matches known accounts.
				_, _ = VerifyPassword(password, dummy)
			}
			s.recordAuditBestEffort(ctx, AuditEntry{
				EventType:  "auth.login_failed",
				EntityType: "user",
				EntityID:   NilAuditEntityID,
				Metadata:   map[string]any{"reason": "user_not_found"},
			})
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, err
	}

	ok, vErr := VerifyPassword(password, user.PasswordHash)
	if vErr != nil || !ok || !user.IsActive {
		reason := "bad_password"
		if !user.IsActive {
			reason = "user_inactive"
		}
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:      user.ID,
			DepartmentID: user.DepartmentID,
			EventType:    "auth.login_failed",
			EntityType:   "user",
			EntityID:     user.ID,
			Metadata:     map[string]any{"reason": reason},
		})
		return LoginResult{}, ErrInvalidCredentials
	}

	chID, err := s.newID()
	if err != nil {
		return LoginResult{}, err
	}
	ch, preTok, code, err := IssueEmailOTPChallenge(chID, user.ID, s.clock, s.otpPolicy)
	if err != nil {
		return LoginResult{}, err
	}
	if err := s.otpChallenges.CreateEmailOTPChallenge(ctx, ch); err != nil {
		return LoginResult{}, err
	}

	displayName := user.DisplayNameJA
	if user.Locale == "en" && user.DisplayNameEN != "" {
		displayName = user.DisplayNameEN
	}
	if s.mailer != nil {
		if err := SendLoginOTP(ctx, s.mailer, EmailOTPMessage{
			ToEmail:     user.Email,
			DisplayName: displayName,
			Locale:      user.Locale,
			Code:        code,
			ExpiresAt:   ch.ExpiresAt,
		}); err != nil {
			return LoginResult{}, fmt.Errorf("deliver login email otp: %w", err)
		}
	}

	s.recordAuditBestEffort(ctx, AuditEntry{
		ActorID:      user.ID,
		DepartmentID: user.DepartmentID,
		EventType:    "auth.challenge_issued",
		EntityType:   "auth_challenge",
		EntityID:     ch.ID,
		Metadata: map[string]any{
			"passkey_available": user.PasskeyCount > 0,
		},
	})

	methods := make([]Method, 0, 2)
	if user.PasskeyCount > 0 {
		methods = append(methods, MethodPasskey)
	}
	methods = append(methods, MethodEmailOTP)

	return LoginResult{
		PreAuthToken:     preTok,
		AvailableMethods: methods,
		EmailOTPSent:     s.mailer != nil,
		ExpiresAt:        ch.ExpiresAt,
		IssuedAt:         s.clock(),
	}, nil
}

// VerifyEmailOTP validates a 6-digit Email OTP against the active pre-auth challenge and atomically upgrades to a session.
func (s *Service) VerifyEmailOTP(ctx context.Context, in VerifyEmailOTPInput) (SessionIssued, error) {
	ch, err := s.otpChallenges.GetEmailOTPChallengeByToken(ctx, in.PreAuthToken)
	if err != nil {
		return SessionIssued{}, ErrInvalidChallenge
	}

	now := s.clock()
	verifiedCh, vErr := VerifyEmailOTP(ch, in.Code, now)
	if vErr != nil {
		if (errors.Is(vErr, ErrInvalidOTP) || errors.Is(vErr, ErrChallengeLockedOut)) && ch.Attempts < ch.MaxAttempts {
			if s.otpAttempts != nil {
				// Best-effort attempt increment and auth.2fa_failed audit; primary verification error is returned.
				_, _, _ = s.otpAttempts.RecordFailedOTPAttempt(ctx, ch.ID, ch.UserID, map[string]any{
					"method": string(MethodEmailOTP),
				})
			}
		} else {
			s.recordAuditBestEffort(ctx, AuditEntry{
				ActorID:    ch.UserID,
				EventType:  "auth.2fa_failed",
				EntityType: "auth_challenge",
				EntityID:   ch.ID,
				Metadata: map[string]any{
					"method": string(MethodEmailOTP),
					"reason": vErr.Error(),
				},
			})
		}
		return SessionIssued{}, vErr
	}

	sessID, err := s.newID()
	if err != nil {
		return SessionIssued{}, err
	}
	sess, rawSessTok, err := NewSession(
		sessID,
		ch.UserID,
		MethodEmailOTP,
		in.UserAgent,
		in.IPAddress,
		s.clock,
		s.sessionTTL,
	)
	if err != nil {
		return SessionIssued{}, err
	}
	if _, err := s.sessionIssuer.ConsumeChallengeAndCreateSession(ctx, verifiedCh.ID, sess, ""); err != nil {
		return SessionIssued{}, err
	}

	return SessionIssued{
		Token:      rawSessTok,
		ExpiresAt:  sess.ExpiresAt,
		IssuedAt:   now,
		RememberMe: false,
		AuthMethod: MethodEmailOTP,
	}, nil
}

// ResendEmailOTP enforces resend cooldowns, rotates the challenge OTP digest, sends the new code, and audits the resend.
func (s *Service) ResendEmailOTP(ctx context.Context, preTok PreAuthToken) (ResendOTPResult, error) {
	ch, err := s.otpChallenges.GetEmailOTPChallengeByToken(ctx, preTok)
	if err != nil {
		return ResendOTPResult{}, ErrInvalidChallenge
	}

	now := s.clock()
	if !now.Before(ch.ExpiresAt) {
		return ResendOTPResult{}, ErrChallengeExpired
	}
	rotated, newCode, err := ResendEmailOTP(ch, now, s.otpPolicy)
	if err != nil {
		return ResendOTPResult{}, err
	}

	profile, err := s.accounts.GetAuthenticatedProfile(ctx, ch.UserID)
	if err != nil || !profile.IsActive {
		return ResendOTPResult{}, ErrUnauthenticated
	}
	if err := s.otpChallenges.SaveRotatedEmailOTPChallenge(ctx, rotated); err != nil {
		return ResendOTPResult{}, err
	}

	displayName := profile.DisplayNameJA
	if profile.Locale == "en" && profile.DisplayNameEN != "" {
		displayName = profile.DisplayNameEN
	}
	if s.mailer != nil {
		if err := SendLoginOTP(ctx, s.mailer, EmailOTPMessage{
			ToEmail:     profile.Email,
			DisplayName: displayName,
			Locale:      profile.Locale,
			Code:        newCode,
			ExpiresAt:   rotated.ExpiresAt,
		}); err != nil {
			return ResendOTPResult{}, fmt.Errorf("resend login email otp: %w", err)
		}
	}

	s.recordAuditBestEffort(ctx, AuditEntry{
		ActorID:      profile.ID,
		DepartmentID: profile.DepartmentID,
		EventType:    "auth.otp_resent",
		EntityType:   "auth_challenge",
		EntityID:     rotated.ID,
		Metadata: map[string]any{
			"resend_count": rotated.ResendCount,
		},
	})

	return ResendOTPResult{
		EmailOTPSent:      s.mailer != nil,
		ExpiresAt:         rotated.ExpiresAt,
		ResendAvailableAt: now.Add(s.otpPolicy.ResendCooldown),
	}, nil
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

// GetActiveProfile loads userID's authenticated profile and rejects inactive accounts with ErrUnauthenticated.
func (s *Service) GetActiveProfile(ctx context.Context, userID string) (AuthenticatedProfile, error) {
	profile, err := s.accounts.GetAuthenticatedProfile(ctx, userID)
	if err != nil {
		return AuthenticatedProfile{}, err
	}
	if !profile.IsActive {
		return AuthenticatedProfile{}, ErrUnauthenticated
	}
	return profile, nil
}

// ChangePassword verifies currentPassword (auditing failures), hashes newPassword, and updates credentials while revoking other sessions.
func (s *Service) ChangePassword(ctx context.Context, in ChangePasswordInput) error {
	if err := ValidateNewPassword(in.NewPassword); err != nil {
		return err
	}
	profile, err := s.accounts.GetAuthenticatedProfile(ctx, in.UserID)
	if err != nil {
		return err
	}
	userCreds, err := s.loginUsers.GetAuthUserByEmail(ctx, profile.Email)
	if err != nil {
		return err
	}
	ok, vErr := VerifyPassword(in.CurrentPassword, userCreds.PasswordHash)
	if vErr != nil || !ok {
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:      in.UserID,
			DepartmentID: profile.DepartmentID,
			EventType:    "auth.password_change_failed",
			EntityType:   "user",
			EntityID:     in.UserID,
		})
		return ErrInvalidCredentials
	}

	newHash, err := s.hashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	_, err = s.accounts.ChangeUserPassword(ctx, in.UserID, in.CurrentSessionID, newHash)
	return err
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
		return PasskeyCredential{}, &ValidationError{Field: "credential", Message: "no active passkey registration ceremony"}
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
		return PasskeyCredential{}, &ValidationError{Field: "credential", Message: "passkey attestation verification failed"}
	}

	return s.passkeyCommitter.CompletePasskeyRegistration(ctx, consumedCh.ID, newCred)
}

func (s *Service) resolvePending2FAUserID(ctx context.Context, preTok PreAuthToken) (string, error) {
	if strings.TrimSpace(string(preTok)) == "" {
		return "", ErrUnauthenticated
	}
	now := s.clock()
	if s.otpChallenges != nil {
		if emailCh, eErr := s.otpChallenges.GetEmailOTPChallengeByToken(ctx, preTok); eErr == nil {
			if emailCh.ConsumedAt != nil || !now.Before(emailCh.ExpiresAt) {
				return "", ErrUnauthenticated
			}
			return emailCh.UserID, nil
		}
	}
	if s.passkeyChallenges != nil {
		if pkCh, pErr := s.passkeyChallenges.GetPasskeyChallengeByToken(ctx, preTok, ChallengeKindWebAuthnLogin); pErr == nil {
			if pkCh.ConsumedAt != nil || !now.Before(pkCh.ExpiresAt) {
				return "", ErrUnauthenticated
			}
			return pkCh.UserID, nil
		}
	}
	return "", ErrUnauthenticated
}

func (s *Service) loadActivePasskeyUser(ctx context.Context, userID string) (AuthenticatedProfile, []PasskeyCredential, error) {
	profile, err := s.accounts.GetAuthenticatedProfile(ctx, userID)
	if err != nil || !profile.IsActive {
		return AuthenticatedProfile{}, nil, ErrUnauthenticated
	}
	creds, err := s.passkeyReader.ListPasskeysByUser(ctx, userID)
	if err != nil {
		return AuthenticatedProfile{}, nil, err
	}
	return profile, creds, nil
}

func (s *Service) recordAuditBestEffort(ctx context.Context, entry AuditEntry) {
	if s.audit == nil {
		return
	}
	// Best-effort audit write on auth ceremony/failure paths; primary domain outcome is still returned.
	_ = s.audit.RecordAuditEvent(ctx, entry)
}

func (s *Service) getDummyPasswordHash() string {
	s.dummyOnce.Do(func() {
		h, err := HashPasswordWithParams("dummy-nonexistent-user-timing-guard-password", s.dummyParams)
		if err == nil {
			s.dummyPHC = h
		}
	})
	return s.dummyPHC
}

func generateUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf(
		"%08x-%04x-%04x-%04x-%012x",
		b[0:4],
		b[4:6],
		b[6:8],
		b[8:10],
		b[10:16],
	), nil
}
