package store

import (
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/org"
)

func toTimestamptz(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func toTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil || t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func parseOptionalPGUUID(raw string) (pgtype.UUID, error) {
	if raw == "" {
		return pgtype.UUID{}, nil
	}
	return ParseUUID(raw)
}

func parseOptionalPtrUUID(ptr *string, field string) (pgtype.UUID, error) {
	if ptr == nil || strings.TrimSpace(*ptr) == "" {
		return pgtype.UUID{}, nil
	}
	u, err := ParseUUID(strings.TrimSpace(*ptr))
	if err != nil {
		return pgtype.UUID{}, &org.ValidationError{Field: field, Message: "invalid uuid"}
	}
	return u, nil
}

func uuidStringPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := u.String()
	return &s
}

func bytesToPGUUID(raw []byte) pgtype.UUID {
	if len(raw) != 16 {
		return pgtype.UUID{}
	}
	var b [16]byte
	copy(b[:], raw)
	return pgtype.UUID{Bytes: b, Valid: true}
}
