package auth_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

var fastTestArgon = auth.Argon2Params{
	MemoryKiB:   8 * 1024,
	Iterations:  1,
	Parallelism: 1,
	SaltLen:     16,
	KeyLen:      32,
}

type stubAuditRecorder struct {
	entries []auth.AuditEntry
}

func (s *stubAuditRecorder) RecordAuditEvent(_ context.Context, entry auth.AuditEntry) error {
	s.entries = append(s.entries, entry)
	return nil
}

type stubLoginUserStore struct {
	users map[string]auth.UserRecord
}

func (s *stubLoginUserStore) GetAuthUserByEmail(_ context.Context, email string) (auth.UserRecord, error) {
	u, ok := s.users[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return auth.UserRecord{}, auth.ErrNotFound
	}
	return u, nil
}

type stubThrottleStore struct{}

func (stubThrottleStore) IsThrottled(context.Context, auth.ThrottleScope, []byte, time.Time) (bool, *time.Time, error) {
	return false, nil, nil
}

func (stubThrottleStore) RecordThrottleFailure(context.Context, auth.ThrottleScope, []byte, time.Time, auth.ThrottlePolicy) (int, *time.Time, error) {
	return 1, nil, nil
}

func (stubThrottleStore) ResetThrottle(context.Context, auth.ThrottleScope, []byte) error {
	return nil
}

type stubOTPStore struct {
	challenges map[string]auth.Challenge
	audits     *stubAuditRecorder
}

func (s *stubOTPStore) CreateEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
	if s.challenges == nil {
		s.challenges = make(map[string]auth.Challenge)
	}
	s.challenges[ch.ID] = ch
	return nil
}

func (s *stubOTPStore) GetEmailOTPChallengeByToken(_ context.Context, token auth.PreAuthToken) (auth.Challenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.Challenge{}, err
	}
	for _, ch := range s.challenges {
		if bytes.Equal(ch.TokenHash, tokHash) {
			return ch, nil
		}
	}
	return auth.Challenge{}, auth.ErrInvalidChallenge
}

func (s *stubOTPStore) SaveRotatedEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
	s.challenges[ch.ID] = ch
	return nil
}

func (s *stubOTPStore) ReserveOTPAttempt(_ context.Context, challengeID string) (int, int, error) {
	ch, ok := s.challenges[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return 0, 0, auth.ErrChallengeConsumed
	}
	if ch.Attempts >= ch.MaxAttempts {
		return 0, 0, auth.ErrChallengeLockedOut
	}
	ch.Attempts++
	s.challenges[challengeID] = ch
	return ch.Attempts, ch.MaxAttempts, nil
}

type stubMailer struct {
	sent []auth.EmailOTPMessage
}

func (m *stubMailer) SendEmailOTP(_ context.Context, msg auth.EmailOTPMessage) error {
	m.sent = append(m.sent, msg)
	return nil
}

type stubSessionStore struct {
	sessions map[string]auth.Session
	active   map[string]bool
	touchErr error
	touched  []string
}

func (s *stubSessionStore) ConsumeChallengeAndCreateSession(_ context.Context, _ string, sess auth.Session, _ string) (auth.Session, error) {
	if s.sessions == nil {
		s.sessions = make(map[string]auth.Session)
	}
	s.sessions[sess.ID] = sess
	return sess, nil
}

func (s *stubSessionStore) GetSessionByToken(_ context.Context, rawToken string) (auth.Session, bool, error) {
	tokHash, err := auth.HashSessionToken(rawToken)
	if err != nil {
		return auth.Session{}, false, err
	}
	for _, sess := range s.sessions {
		if bytes.Equal(sess.TokenHash, tokHash) {
			return sess, s.active[sess.UserID], nil
		}
	}
	return auth.Session{}, false, auth.ErrInvalidSessionToken
}

func (s *stubSessionStore) TouchSession(_ context.Context, sessionID string) error {
	s.touched = append(s.touched, sessionID)
	return s.touchErr
}

type stubAccountStore struct {
	profiles       map[string]auth.AuthenticatedProfile
	changedUserID  string
	changedKeepSID string
	changedHash    string
}

func (s *stubAccountStore) GetAuthenticatedProfile(_ context.Context, userID string) (auth.AuthenticatedProfile, error) {
	p, ok := s.profiles[userID]
	if !ok {
		return auth.AuthenticatedProfile{}, auth.ErrNotFound
	}
	return p, nil
}

func (s *stubAccountStore) ChangeUserPassword(_ context.Context, userID, currentSessionID, _, newPasswordHash string) (int, error) {
	s.changedUserID = userID
	s.changedKeepSID = currentSessionID
	s.changedHash = newPasswordHash
	return 1, nil
}

type stubPasskeyStore struct {
	challenges map[string]auth.PasskeyChallenge
	creds      []auth.PasskeyCredential
	sessions   []auth.Session
}

func (s *stubPasskeyStore) CreatePasskeyChallenge(_ context.Context, ch auth.PasskeyChallenge) error {
	if s.challenges == nil {
		s.challenges = make(map[string]auth.PasskeyChallenge)
	}
	s.challenges[ch.ID] = ch
	return nil
}

func (s *stubPasskeyStore) GetPasskeyChallengeByToken(_ context.Context, token auth.PreAuthToken, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.PasskeyChallenge{}, err
	}
	for _, ch := range s.challenges {
		if bytes.Equal(ch.TokenHash, tokHash) {
			if ch.Kind != wantKind {
				return auth.PasskeyChallenge{}, auth.ErrInvalidChallengeKind
			}
			return ch, nil
		}
	}
	return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
}

func (s *stubPasskeyStore) GetLatestPasskeyChallengeForUser(_ context.Context, userID string, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	for _, ch := range s.challenges {
		if ch.UserID == userID && ch.Kind == wantKind && ch.ConsumedAt == nil {
			return ch, nil
		}
	}
	return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
}

func (s *stubPasskeyStore) ListPasskeysByUser(_ context.Context, userID string) ([]auth.PasskeyCredential, error) {
	var out []auth.PasskeyCredential
	for _, c := range s.creds {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *stubPasskeyStore) CompletePasskeyRegistration(_ context.Context, challengeID string, cred auth.PasskeyCredential) (auth.PasskeyCredential, error) {
	ch := s.challenges[challengeID]
	now := time.Now()
	ch.ConsumedAt = &now
	s.challenges[challengeID] = ch
	cred.ID = fmt.Sprintf("cred-%d", len(s.creds)+1)
	s.creds = append(s.creds, cred)
	return cred, nil
}

func (s *stubPasskeyStore) CompletePasskeyLoginAndCreateSession(_ context.Context, challengeID string, res auth.PasskeyLoginResult, sess auth.Session, _ string) (auth.Session, error) {
	ch := s.challenges[challengeID]
	now := time.Now()
	ch.ConsumedAt = &now
	s.challenges[challengeID] = ch
	for i := range s.creds {
		if s.creds[i].ID == res.CredentialRowID {
			s.creds[i].SignCount = res.NewSignCount
			s.creds[i].BackupState = res.BackupState
		}
	}
	s.sessions = append(s.sessions, sess)
	return sess, nil
}
