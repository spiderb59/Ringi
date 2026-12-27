package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/spiderb59/ringi/internal/reason"
)

// Passkey label bounds matching OpenAPI PasskeyRegistrationFinishRequest / UpdatePasskeyLabelRequest.
const (
	MaxPasskeyLabelRunes = 100
)

// Domain sentinel errors for WebAuthn Passkey ceremonies and ownership checks.
var (
	ErrPasskeyNotFound           = errors.New("passkey not found")
	ErrNoPasskeysEnrolled        = errors.New("no passkeys enrolled for user")
	ErrPasskeyVerificationFailed = errors.New("passkey ceremony verification failed")
	ErrPasskeyCloned             = errors.New("passkey signature counter indicates possible cloning")
	ErrPasskeyBackupInconsistent = errors.New("passkey backup flags are inconsistent")
)

// PasskeyConfig configures Relying Party identity, allowed origins, challenge TTL, and injected Clock.
type PasskeyConfig struct {
	RPID          string
	RPDisplayName string
	RPOrigins     []string
	ChallengeTTL  time.Duration
	Clock         Clock
}

// PasskeyCredential mirrors a webauthn_credentials row with no webauthn library type leakage.
type PasskeyCredential struct {
	ID              string
	UserID          string
	CredentialID    []byte
	PublicKey       []byte
	SignCount       int64
	AAGUID          []byte
	AttestationType string
	Transports      []string
	BackupEligible  bool
	BackupState     bool
	Label           string
	LastUsedAt      *time.Time
	CreatedAt       time.Time
}

// PasskeyUser is the minimal user projection passed into WebAuthn registration and login ceremonies.
type PasskeyUser struct {
	ID          string
	Email       string
	DisplayName string
	Credentials []PasskeyCredential
}

// PasskeyChallenge mirrors an auth_challenges row for webauthn_register and webauthn_login ceremonies.
type PasskeyChallenge struct {
	ID           string
	UserID       string
	Kind         ChallengeKind
	TokenHash    []byte
	CeremonyData []byte
	ExpiresAt    time.Time
	ConsumedAt   *time.Time
	CreatedAt    time.Time
}

// PasskeyLoginResult contains the verified outputs needed to update sign_count/backup_state and issue a MethodPasskey session.
type PasskeyLoginResult struct {
	UserID          string
	CredentialRowID string
	NewSignCount    int64
	BackupState     bool
	AuthMethod      Method
	VerifiedAt      time.Time
}

// PasskeyService orchestrates WebAuthn registration and 2FA assertion ceremonies using injected RP config and Clock.
type PasskeyService struct {
	wa           *webauthn.WebAuthn
	challengeTTL time.Duration
	clock        Clock
}

// DefaultPasskeyChallengeTTL is the default lifetime for WebAuthn passkey ceremony challenges.
const DefaultPasskeyChallengeTTL = 5 * time.Minute

// NewPasskeyService constructs a PasskeyService with strict RP ID, origin, UV=required, and preferred resident-key defaults.
func NewPasskeyService(cfg PasskeyConfig) (*PasskeyService, error) {
	if strings.TrimSpace(cfg.RPID) == "" {
		return nil, &ValidationError{Field: "rp_id", Reason: reason.Required, Message: "relying party id is required"}
	}
	if strings.TrimSpace(cfg.RPDisplayName) == "" {
		return nil, &ValidationError{Field: "rp_display_name", Reason: reason.Required, Message: "relying party display name is required"}
	}
	if len(cfg.RPOrigins) == 0 {
		return nil, &ValidationError{Field: "rp_origins", Reason: reason.Required, Message: "at least one relying party origin is required"}
	}
	ttl := cfg.ChallengeTTL
	if ttl <= 0 {
		ttl = DefaultPasskeyChallengeTTL
	}

	wa, err := webauthn.New(&webauthn.Config{
		RPID:                  cfg.RPID,
		RPDisplayName:         cfg.RPDisplayName,
		RPOrigins:             cfg.RPOrigins,
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{
			// Enforce is false because go-webauthn compares SessionData.Expires against real time.Now()
			// rather than an injected Clock; validateChallengeState enforces ch.ExpiresAt via s.clock().
			Login: webauthn.TimeoutConfig{
				Enforce: false,
				Timeout: ttl,
			},
			Registration: webauthn.TimeoutConfig{
				Enforce: false,
				Timeout: ttl,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("init webauthn config: %w", err)
	}

	return &PasskeyService{
		wa:           wa,
		challengeTTL: ttl,
		clock:        resolveClock(cfg.Clock),
	}, nil
}

// BeginRegistration starts a WebAuthn Passkey registration ceremony bound to user and returns
// the browser creation options JSON, the persisted PasskeyChallenge, and the opaque PreAuthToken.
func (s *PasskeyService) BeginRegistration(
	challengeID string,
	user PasskeyUser,
) ([]byte, PasskeyChallenge, PreAuthToken, error) {
	waUser := toWebAuthnUser(user)
	opts := make([]webauthn.RegistrationOption, 0, 1)
	if len(waUser.creds) > 0 {
		excluded := make([]protocol.CredentialDescriptor, 0, len(waUser.creds))
		for _, c := range waUser.creds {
			excluded = append(excluded, c.Descriptor())
		}
		opts = append(opts, webauthn.WithExclusions(excluded))
	}

	creation, sessionData, err := s.wa.BeginRegistration(waUser, opts...)
	if err != nil {
		return nil, PasskeyChallenge{}, "", fmt.Errorf("begin webauthn registration: %w", err)
	}
	return s.packChallenge(challengeID, user.ID, ChallengeKindWebAuthnRegister, creation, sessionData)
}

// FinishRegistration verifies a browser attestation response against ch (single-use, unexpired, RP/origin-bound)
// and returns the consumed challenge alongside the new PasskeyCredential ready for storage.
func (s *PasskeyService) FinishRegistration(
	ch PasskeyChallenge,
	user PasskeyUser,
	label string,
	responseJSON []byte,
) (PasskeyChallenge, PasskeyCredential, error) {
	now := s.clock()
	if err := validateChallengeState(ch, user.ID, ChallengeKindWebAuthnRegister, now); err != nil {
		return ch, PasskeyCredential{}, err
	}
	cleanLabel, err := ValidatePasskeyLabel(label)
	if err != nil {
		return ch, PasskeyCredential{}, err
	}

	var sessionData webauthn.SessionData
	if err := json.Unmarshal(ch.CeremonyData, &sessionData); err != nil {
		return ch, PasskeyCredential{}, ErrInvalidChallenge
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(responseJSON)
	if err != nil {
		return ch, PasskeyCredential{}, ErrPasskeyVerificationFailed
	}

	created, err := s.wa.CreateCredential(toWebAuthnUser(user), sessionData, parsed)
	if err != nil {
		return ch, PasskeyCredential{}, ErrPasskeyVerificationFailed
	}
	if err := ValidateBackupFlags(created.Flags.BackupEligible, created.Flags.BackupEligible, created.Flags.BackupState); err != nil {
		return ch, PasskeyCredential{}, err
	}

	transports := make([]string, 0, len(created.Transport))
	for _, tr := range created.Transport {
		transports = append(transports, string(tr))
	}

	consumedAt := now
	ch.ConsumedAt = &consumedAt

	cred := PasskeyCredential{
		UserID:          user.ID,
		CredentialID:    created.ID,
		PublicKey:       created.PublicKey,
		SignCount:       int64(created.Authenticator.SignCount),
		AAGUID:          created.Authenticator.AAGUID,
		AttestationType: created.AttestationType,
		Transports:      transports,
		BackupEligible:  created.Flags.BackupEligible,
		BackupState:     created.Flags.BackupState,
		Label:           cleanLabel,
		CreatedAt:       now,
	}
	return ch, cred, nil
}

// BeginLogin starts a WebAuthn Passkey 2FA assertion ceremony for a user with at least one enrolled passkey.
func (s *PasskeyService) BeginLogin(
	challengeID string,
	user PasskeyUser,
) ([]byte, PasskeyChallenge, PreAuthToken, error) {
	if len(user.Credentials) == 0 {
		return nil, PasskeyChallenge{}, "", ErrNoPasskeysEnrolled
	}
	assertion, sessionData, err := s.wa.BeginLogin(toWebAuthnUser(user))
	if err != nil {
		return nil, PasskeyChallenge{}, "", fmt.Errorf("begin webauthn login: %w", err)
	}
	return s.packChallenge(challengeID, user.ID, ChallengeKindWebAuthnLogin, assertion, sessionData)
}

// FinishLogin verifies a browser assertion response against ch and user's stored credentials,
// enforcing single-use challenge expiry, signature/RP/origin binding, monotonic sign_count, and backup flag rules.
func (s *PasskeyService) FinishLogin(
	ch PasskeyChallenge,
	user PasskeyUser,
	responseJSON []byte,
) (PasskeyChallenge, PasskeyLoginResult, error) {
	now := s.clock()
	if err := validateChallengeState(ch, user.ID, ChallengeKindWebAuthnLogin, now); err != nil {
		return ch, PasskeyLoginResult{}, err
	}
	if len(user.Credentials) == 0 {
		return ch, PasskeyLoginResult{}, ErrNoPasskeysEnrolled
	}

	var sessionData webauthn.SessionData
	if err := json.Unmarshal(ch.CeremonyData, &sessionData); err != nil {
		return ch, PasskeyLoginResult{}, ErrInvalidChallenge
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(responseJSON)
	if err != nil {
		return ch, PasskeyLoginResult{}, ErrPasskeyVerificationFailed
	}

	stored, ok := findCredentialByRawID(user.Credentials, parsed.RawID)
	if !ok {
		return ch, PasskeyLoginResult{}, ErrPasskeyNotFound
	}

	validated, err := s.wa.ValidateLogin(toWebAuthnUser(user), sessionData, parsed)
	if err != nil {
		flags := parsed.Response.AuthenticatorData.Flags
		if bErr := ValidateBackupFlags(stored.BackupEligible, flags.HasBackupEligible(), flags.HasBackupState()); bErr != nil {
			return ch, PasskeyLoginResult{}, bErr
		}
		return ch, PasskeyLoginResult{}, ErrPasskeyVerificationFailed
	}

	newCount := int64(validated.Authenticator.SignCount)
	if err := ValidateSignCount(stored.SignCount, newCount); err != nil {
		return ch, PasskeyLoginResult{}, err
	}
	if err := ValidateBackupFlags(stored.BackupEligible, validated.Flags.BackupEligible, validated.Flags.BackupState); err != nil {
		return ch, PasskeyLoginResult{}, err
	}

	consumedAt := now
	ch.ConsumedAt = &consumedAt

	res := PasskeyLoginResult{
		UserID:          user.ID,
		CredentialRowID: stored.ID,
		NewSignCount:    newCount,
		BackupState:     validated.Flags.BackupState,
		AuthMethod:      MethodPasskey,
		VerifiedAt:      now,
	}
	return ch, res, nil
}

// ValidateSignCount enforces monotonic sign_count progression while allowing authenticators
// that never increment their counter (0 -> 0). Any non-increasing counter when stored > 0 returns ErrPasskeyCloned.
func ValidateSignCount(stored, received int64) error {
	if stored < 0 || received < 0 || received > math.MaxUint32 {
		return ErrPasskeyCloned
	}
	if stored == 0 && received == 0 {
		return nil
	}
	if received > stored {
		return nil
	}
	return ErrPasskeyCloned
}

// ValidateBackupFlags enforces W3C WebAuthn L3 backup flag consistency:
// BackupState cannot be true when BackupEligible is false, and BackupEligible cannot flip after registration.
func ValidateBackupFlags(storedEligible, receivedEligible, receivedState bool) error {
	if receivedState && !receivedEligible {
		return ErrPasskeyBackupInconsistent
	}
	if receivedEligible != storedEligible {
		return ErrPasskeyBackupInconsistent
	}
	return nil
}

// CheckPasskeyOwner enforces IDOR non-enumeration: a credential belonging to another user returns
// the exact same ErrPasskeyNotFound sentinel as a nonexistent credential.
func CheckPasskeyOwner(cred *PasskeyCredential, callerUserID string) error {
	if cred == nil || cred.UserID != callerUserID {
		return ErrPasskeyNotFound
	}
	return nil
}

// ValidatePasskeyLabel trims and validates a user-supplied device label (1..100 runes).
func ValidatePasskeyLabel(label string) (string, error) {
	trimmed := strings.TrimSpace(label)
	n := utf8.RuneCountInString(trimmed)
	if n == 0 || n > MaxPasskeyLabelRunes {
		return "", &ValidationError{
			Field:   "label",
			Reason:  reason.OutOfRange,
			Params:  reason.Params{"min": 1, "max": MaxPasskeyLabelRunes},
			Message: fmt.Sprintf("must be between 1 and %d characters", MaxPasskeyLabelRunes),
		}
	}
	return trimmed, nil
}

func (s *PasskeyService) packChallenge(
	challengeID, userID string,
	kind ChallengeKind,
	optionsPayload any,
	sessionData *webauthn.SessionData,
) ([]byte, PasskeyChallenge, PreAuthToken, error) {
	now := s.clock()
	// Leave sessionData.Expires zero so go-webauthn does not check un-injected time.Now();
	// validateChallengeState enforces ch.ExpiresAt deterministically using s.clock().
	sessionData.Expires = time.Time{}

	optionsJSON, err := json.Marshal(optionsPayload)
	if err != nil {
		return nil, PasskeyChallenge{}, "", fmt.Errorf("marshal webauthn options: %w", err)
	}
	ceremonyBytes, err := json.Marshal(sessionData)
	if err != nil {
		return nil, PasskeyChallenge{}, "", fmt.Errorf("marshal webauthn session data: %w", err)
	}
	rawTok, err := generatePrefixedToken(preAuthTokenPrefix)
	if err != nil {
		return nil, PasskeyChallenge{}, "", fmt.Errorf("generate webauthn challenge token: %w", err)
	}
	preTok := PreAuthToken(rawTok)
	tokHash, err := HashPreAuthToken(preTok)
	if err != nil {
		return nil, PasskeyChallenge{}, "", err
	}

	ch := PasskeyChallenge{
		ID:           challengeID,
		UserID:       userID,
		Kind:         kind,
		TokenHash:    tokHash,
		CeremonyData: ceremonyBytes,
		ExpiresAt:    now.Add(s.challengeTTL),
		CreatedAt:    now,
	}
	return optionsJSON, ch, preTok, nil
}

func validateChallengeState(ch PasskeyChallenge, userID string, wantKind ChallengeKind, now time.Time) error {
	if ch.Kind != wantKind {
		return ErrInvalidChallengeKind
	}
	if ch.UserID != userID {
		return ErrInvalidChallenge
	}
	if ch.ConsumedAt != nil {
		return ErrChallengeConsumed
	}
	if !now.Before(ch.ExpiresAt) {
		return ErrChallengeExpired
	}
	return nil
}

func findCredentialByRawID(creds []PasskeyCredential, rawID []byte) (PasskeyCredential, bool) {
	for _, c := range creds {
		if bytes.Equal(c.CredentialID, rawID) {
			return c, true
		}
	}
	return PasskeyCredential{}, false
}

type webAuthnUserAdapter struct {
	id          []byte
	email       string
	displayName string
	creds       []webauthn.Credential
}

func toWebAuthnUser(u PasskeyUser) webAuthnUserAdapter {
	creds := make([]webauthn.Credential, 0, len(u.Credentials))
	for _, c := range u.Credentials {
		transports := make([]protocol.AuthenticatorTransport, 0, len(c.Transports))
		for _, tr := range c.Transports {
			transports = append(transports, protocol.AuthenticatorTransport(tr))
		}
		creds = append(creds, webauthn.Credential{
			ID:              c.CredentialID,
			PublicKey:       c.PublicKey,
			AttestationType: c.AttestationType,
			Transport:       transports,
			Flags: webauthn.CredentialFlags{
				UserPresent:    true,
				UserVerified:   true,
				BackupEligible: c.BackupEligible,
				BackupState:    c.BackupState,
			},
			Authenticator: webauthn.Authenticator{
				AAGUID:    c.AAGUID,
				SignCount: clampUint32(c.SignCount),
			},
		})
	}
	return webAuthnUserAdapter{
		id:          []byte(u.ID),
		email:       u.Email,
		displayName: u.DisplayName,
		creds:       creds,
	}
}

func clampUint32(v int64) uint32 {
	if v <= 0 {
		return 0
	}
	if v > math.MaxUint32 {
		return math.MaxUint32
	}
	return uint32(v)
}

func (u webAuthnUserAdapter) WebAuthnID() []byte                         { return u.id }
func (u webAuthnUserAdapter) WebAuthnName() string                       { return u.email }
func (u webAuthnUserAdapter) WebAuthnDisplayName() string                { return u.displayName }
func (u webAuthnUserAdapter) WebAuthnCredentials() []webauthn.Credential { return u.creds }
