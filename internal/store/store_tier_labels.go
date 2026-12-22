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

// GetTierLabelOverrides reads stored admin tier-label overrides from system_meta (empty map when unset).
func (s *OrgStore) GetTierLabelOverrides(ctx context.Context) (map[org.Tier]org.TierLabel, error) {
	raw, err := s.q.GetSystemMetaValue(ctx, TierLabelsMetaKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return map[org.Tier]org.TierLabel{}, nil
	}
	if err != nil {
		return nil, translateConstraintError(err, false)
	}

	var decoded map[string]tierLabelJSON
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return nil, fmt.Errorf("decode system_meta %s: %w", TierLabelsMetaKey, err)
	}
	out := make(map[org.Tier]org.TierLabel, len(decoded))
	for k, v := range decoded {
		tier := org.Tier(k)
		if !tier.Valid() {
			continue
		}
		out[tier] = org.TierLabel{JA: v.JA, EN: v.EN}
	}
	return out, nil
}

// GetResolvedTierLabels loads stored overrides from system_meta and merges them onto org.DefaultTierLabels.
func (s *OrgStore) GetResolvedTierLabels(ctx context.Context) (map[org.Tier]org.TierLabel, error) {
	overrides, err := s.GetTierLabelOverrides(ctx)
	if err != nil {
		return nil, err
	}
	return org.ResolveTierLabels(overrides), nil
}

// SaveTierLabelOverrides validates and persists admin tier-label overrides in system_meta,
// logs admin.tier_labels_updated, and returns the persisted trimmed overrides map.
func (s *OrgStore) SaveTierLabelOverrides(
	ctx context.Context,
	overrides map[org.Tier]org.TierLabel,
	actorID string,
) (map[org.Tier]org.TierLabel, error) {
	if err := org.ValidateTierLabelOverrides(overrides); err != nil {
		return nil, err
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

	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode tier labels: %w", err)
	}

	err = s.withTx(ctx, func(q storeQueries) error {
		if len(payload) == 0 {
			if _, err := q.DeleteSystemMetaValue(ctx, TierLabelsMetaKey); err != nil {
				return err
			}
		} else {
			if _, err := q.UpsertSystemMetaValue(ctx, dbgen.UpsertSystemMetaValueParams{
				Key:   TierLabelsMetaKey,
				Value: string(encoded),
			}); err != nil {
				return err
			}
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "admin.tier_labels_updated",
			EntityType: "system_config",
			EntityID:   SystemConfigEntityID,
			Metadata: map[string]any{
				"overrides": payload,
			},
		})
	})
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	return persisted, nil
}
