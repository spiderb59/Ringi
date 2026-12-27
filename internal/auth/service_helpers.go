package auth

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"strings"

	"github.com/spiderb59/ringi/internal/locale"
)

func localizedDisplayName(rawLocale, ja, en string) string {
	loc, err := locale.Parse(rawLocale)
	if err != nil {
		loc = locale.Default
	}
	return locale.Pick(loc, ja, en)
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

// recordAuditBestEffort emits auth ceremony/failure audit events.
// Policy: auth paths stay fail-open so a transient audit-ledger write outage cannot
// lock users out or turn login failures into 500s. Failures are never silent: every
// error increments AuditFailureCount() and writes a structured error log.
func (s *Service) recordAuditBestEffort(ctx context.Context, entry AuditEntry) {
	if s.audit == nil {
		return
	}
	if err := s.audit.RecordAuditEvent(ctx, entry); err != nil {
		s.auditFailures.Add(1)
		s.logger.ErrorContext(ctx, "auth audit event write failed",
			slog.String("event_type", entry.EventType),
			slog.String("entity_type", entry.EntityType),
			slog.String("entity_id", entry.EntityID),
			slog.Any("error", err),
		)
	}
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
