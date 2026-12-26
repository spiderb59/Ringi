package auth

import (
	"errors"
	"log/slog"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// ServiceConfig wires concern-split persistence interfaces and collaborators into Service.
type ServiceConfig struct {
	Audit               AuditRecorder
	LoginUsers          LoginUserStore
	OTPChallenges       OTPChallengeStore
	OTPAttempts         OTPAttemptStore
	PasskeyChallenges   PasskeyChallengeStore
	PasskeyReader       PasskeyCredentialReader
	PasskeyCommitter    PasskeyCeremonyCommitter
	Sessions            SessionReader
	SessionIssuer       SessionIssuer
	Accounts            AccountStore
	Throttles           ThrottleStore
	ThrottlePolicy      ThrottlePolicy
	Mailer              OTPMailer
	Passkeys            *PasskeyService
	Clock               Clock
	NewID               IDGenerator
	HashPassword        PasswordHasherFunc
	Argon2DummyParams   *Argon2Params
	Argon2MaxConcurrent int
	Argon2WaitTimeout   time.Duration
	OTPPolicy           OTPPolicy
	SessionTTL          time.Duration
	CSRFSecret          []byte
	Logger              *slog.Logger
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
	throttles         ThrottleStore
	throttlePolicy    ThrottlePolicy
	mailer            OTPMailer
	passkeys          *PasskeyService
	clock             Clock
	newID             IDGenerator
	hashPassword      PasswordHasherFunc
	dummyParams       Argon2Params
	argon2Limiter     *Argon2Limiter
	otpPolicy         OTPPolicy
	sessionTTL        time.Duration
	csrfSecret        []byte
	logger            *slog.Logger
	auditFailures     atomic.Int64

	dummyOnce sync.Once
	dummyPHC  string
}

// NewService constructs a concrete authentication domain Service with fail-closed validation
// of required security collaborators (OTPAttempts and Throttles).
func NewService(cfg ServiceConfig) (*Service, error) {
	if cfg.OTPAttempts == nil {
		return nil, errors.New("auth.NewService: OTPAttempts store is required")
	}
	if cfg.Throttles == nil {
		return nil, errors.New("auth.NewService: Throttles store is required")
	}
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
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	argon2Max := cfg.Argon2MaxConcurrent
	if argon2Max <= 0 {
		argon2Max = runtime.NumCPU()
		if argon2Max < 1 {
			argon2Max = 1
		}
	}
	throttlePol := cfg.ThrottlePolicy
	if throttlePol.MaxFailures <= 0 {
		throttlePol = DefaultThrottlePolicy()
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
		throttles:         cfg.Throttles,
		throttlePolicy:    throttlePol,
		mailer:            cfg.Mailer,
		passkeys:          cfg.Passkeys,
		clock:             clock,
		newID:             newID,
		hashPassword:      hashPw,
		dummyParams:       dummyParams,
		argon2Limiter:     NewArgon2Limiter(argon2Max, cfg.Argon2WaitTimeout),
		otpPolicy:         otpPol,
		sessionTTL:        sessTTL,
		csrfSecret:        append([]byte(nil), cfg.CSRFSecret...),
		logger:            logger,
	}, nil
}

// AuditFailureCount returns the total number of best-effort auth audit writes that failed.
func (s *Service) AuditFailureCount() int64 {
	if s == nil {
		return 0
	}
	return s.auditFailures.Load()
}

// CSRFTokenForSession returns the deterministic CSRF token bound to sessionID using the configured HMAC secret.
func (s *Service) CSRFTokenForSession(sessionID string) string {
	if s == nil {
		return ""
	}
	return DeriveCSRFToken(s.csrfSecret, sessionID)
}
