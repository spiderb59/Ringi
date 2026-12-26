package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// TierLabelsMetaKey is the system_meta primary key storing JSON-encoded admin tier-label overrides.
const TierLabelsMetaKey = "org.tier_labels"

type tierLabelJSON struct {
	JA string `json:"ja,omitempty"`
	EN string `json:"en,omitempty"`
}

type tierLabelsEnvelope struct {
	Version   int                      `json:"version"`
	Overrides map[string]tierLabelJSON `json:"overrides"`
}

func decodeTierLabelsEnvelope(raw string) (map[org.Tier]org.TierLabel, int, error) {
	if strings.TrimSpace(raw) == "" {
		return map[org.Tier]org.TierLabel{}, 1, nil
	}
	var env tierLabelsEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err == nil && env.Version >= 1 {
		out := make(map[org.Tier]org.TierLabel, len(env.Overrides))
		for k, v := range env.Overrides {
			tier := org.Tier(k)
			if !tier.Valid() {
				continue
			}
			out[tier] = org.TierLabel{JA: v.JA, EN: v.EN}
		}
		return out, env.Version, nil
	}
	// Legacy format without version wrapper is treated as version 1.
	var legacy map[string]tierLabelJSON
	if err := json.Unmarshal([]byte(raw), &legacy); err != nil {
		return nil, 0, fmt.Errorf("decode system_meta %s: %w", TierLabelsMetaKey, err)
	}
	out := make(map[org.Tier]org.TierLabel, len(legacy))
	for k, v := range legacy {
		tier := org.Tier(k)
		if !tier.Valid() {
			continue
		}
		out[tier] = org.TierLabel{JA: v.JA, EN: v.EN}
	}
	return out, 1, nil
}

// GetTierLabelOverrides reads stored admin tier-label overrides and the current version from system_meta.
func (s *OrgStore) GetTierLabelOverrides(ctx context.Context) (map[org.Tier]org.TierLabel, int, error) {
	raw, err := s.q.GetSystemMetaValue(ctx, TierLabelsMetaKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return map[org.Tier]org.TierLabel{}, 1, nil
	}
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	return decodeTierLabelsEnvelope(raw)
}

// GetResolvedTierLabels loads stored overrides from system_meta and merges them onto org.DefaultTierLabels.
func (s *OrgStore) GetResolvedTierLabels(ctx context.Context) (map[org.Tier]org.TierLabel, error) {
	overrides, _, err := s.GetTierLabelOverrides(ctx)
	if err != nil {
		return nil, err
	}
	return org.ResolveTierLabels(overrides), nil
}

// SaveTierLabelOverrides validates and persists admin tier-label overrides in system_meta using
// optimistic concurrency (expectedVersion must match the stored version; stale writes return
// *org.TierLabelsConflictError with no DB or audit write).
func (s *OrgStore) SaveTierLabelOverrides(
	ctx context.Context,
	overrides map[org.Tier]org.TierLabel,
	expectedVersion int,
	actorID string,
) (map[org.Tier]org.TierLabel, int, error) {
	if expectedVersion < 1 {
		return nil, 0, &org.ValidationError{Field: "version", Message: "must be >= 1"}
	}
	if err := org.ValidateTierLabelOverrides(overrides); err != nil {
		return nil, 0, err
	}

	payload := make(map[string]tierLabelJSON, len(overrides))
	persisted := make(map[org.Tier]org.TierLabel, len(overrides))
	for tier, lbl := range overrides {
		ja := strings.TrimSpace(lbl.JA)
		en := strings.TrimSpace(lbl.EN)
		if ja == "" && en == "" {
			continue
		}
		payload[string(tier)] = tierLabelJSON{JA: ja, EN: en}
		persisted[tier] = org.TierLabel{JA: ja, EN: en}
	}

	var nextVersion int
	err := s.withTx(ctx, func(q storeQueries) error {
		initialBytes, err := json.Marshal(tierLabelsEnvelope{Version: 1, Overrides: map[string]tierLabelJSON{}})
		if err != nil {
			return fmt.Errorf("encode initial tier labels: %w", err)
		}
		if err := q.InsertSystemMetaIfAbsent(ctx, dbgen.InsertSystemMetaIfAbsentParams{
			Key:   TierLabelsMetaKey,
			Value: string(initialBytes),
		}); err != nil {
			return err
		}
		raw, err := q.GetSystemMetaValueForUpdate(ctx, TierLabelsMetaKey)
		if err != nil {
			return err
		}
		_, currentVersion, err := decodeTierLabelsEnvelope(raw)
		if err != nil {
			return err
		}
		if expectedVersion != currentVersion {
			return &org.TierLabelsConflictError{CurrentVersion: currentVersion}
		}

		nextVersion = currentVersion + 1
		encoded, err := json.Marshal(tierLabelsEnvelope{
			Version:   nextVersion,
			Overrides: payload,
		})
		if err != nil {
			return fmt.Errorf("encode tier labels: %w", err)
		}
		if _, err := q.UpsertSystemMetaValue(ctx, dbgen.UpsertSystemMetaValueParams{
			Key:   TierLabelsMetaKey,
			Value: string(encoded),
		}); err != nil {
			return err
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "admin.tier_labels_updated",
			EntityType: "system_config",
			EntityID:   SystemConfigEntityID,
			Metadata: map[string]any{
				"version":   nextVersion,
				"overrides": payload,
			},
		})
	})
	if err != nil {
		var conflictErr *org.TierLabelsConflictError
		if errors.As(err, &conflictErr) {
			return nil, 0, conflictErr
		}
		return nil, 0, translateConstraintError(err, false)
	}
	return persisted, nextVersion, nil
}
