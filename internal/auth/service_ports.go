package auth

import (
	"context"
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

// OTPAttemptStore atomically reserves an Email OTP verification attempt slot before comparing the code.
type OTPAttemptStore interface {
	ReserveOTPAttempt(ctx context.Context, challengeID string) (int, int, error)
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

// ThrottleStore persists cross-instance per-account authentication throttle state.
type ThrottleStore interface {
	IsThrottled(ctx context.Context, scope ThrottleScope, keyHash []byte, now time.Time) (bool, *time.Time, error)
	RecordThrottleFailure(ctx context.Context, scope ThrottleScope, keyHash []byte, now time.Time, policy ThrottlePolicy) (int, *time.Time, error)
	ResetThrottle(ctx context.Context, scope ThrottleScope, keyHash []byte) error
}

// AccountStore loads authenticated profiles and commits self-service password changes with CAS protection.
type AccountStore interface {
	GetAuthenticatedProfile(ctx context.Context, userID string) (AuthenticatedProfile, error)
	ChangeUserPassword(ctx context.Context, userID, currentSessionID, expectedOldHash, newPasswordHash string) (int, error)
}

// IDGenerator produces opaque RFC 4122 v4 UUID strings for challenges and sessions.
type IDGenerator func() (string, error)

// PasswordHasherFunc hashes a validated new password into PHC argon2id format.
type PasswordHasherFunc func(password string) (string, error)
