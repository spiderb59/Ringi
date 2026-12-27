package httpapi

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reason"
)

// TierLabelStore loads persisted department tier-label overrides and saves replacement overrides with optimistic concurrency.
type TierLabelStore interface {
	GetTierLabelOverrides(ctx context.Context) (map[org.Tier]org.TierLabel, int, error)
	SaveTierLabelOverrides(ctx context.Context, overrides map[org.Tier]org.TierLabel, expectedVersion int, actorID string) (map[org.Tier]org.TierLabel, int, error)
}

type tierLabelEntryDTO struct {
	JA string `json:"ja"`
	EN string `json:"en"`
}

type tierLabelStateDTO struct {
	Label      tierLabelEntryDTO `json:"label"`
	Default    tierLabelEntryDTO `json:"default"`
	Overridden bool              `json:"overridden"`
}

type tierLabelsResp struct {
	Version        int               `json:"version"`
	Employee       tierLabelStateDTO `json:"employee"`
	Manager        tierLabelStateDTO `json:"manager"`
	DepartmentHead tierLabelStateDTO `json:"department_head"`
}

type updateTierLabelsReq struct {
	Version        int                `json:"version"`
	Employee       *tierLabelEntryDTO `json:"employee"`
	Manager        *tierLabelEntryDTO `json:"manager"`
	DepartmentHead *tierLabelEntryDTO `json:"department_head"`
}

func toTierLabelState(tier org.Tier, defaults, resolved, overrides map[org.Tier]org.TierLabel) tierLabelStateDTO {
	def := defaults[tier]
	res := resolved[tier]
	ov, exists := overrides[tier]
	overridden := exists && (ov.JA != "" || ov.EN != "")
	return tierLabelStateDTO{
		Label:      tierLabelEntryDTO{JA: res.JA, EN: res.EN},
		Default:    tierLabelEntryDTO{JA: def.JA, EN: def.EN},
		Overridden: overridden,
	}
}

func toTierLabelsResp(overrides map[org.Tier]org.TierLabel, version int) tierLabelsResp {
	defaults := org.DefaultTierLabels()
	resolved := org.ResolveTierLabels(overrides)
	return tierLabelsResp{
		Version:        version,
		Employee:       toTierLabelState(org.TierEmployee, defaults, resolved, overrides),
		Manager:        toTierLabelState(org.TierManager, defaults, resolved, overrides),
		DepartmentHead: toTierLabelState(org.TierDepartmentHead, defaults, resolved, overrides),
	}
}

func (r updateTierLabelsReq) toOverrides() map[org.Tier]org.TierLabel {
	overrides := make(map[org.Tier]org.TierLabel, 3)
	if r.Employee != nil {
		overrides[org.TierEmployee] = org.TierLabel{JA: r.Employee.JA, EN: r.Employee.EN}
	}
	if r.Manager != nil {
		overrides[org.TierManager] = org.TierLabel{JA: r.Manager.JA, EN: r.Manager.EN}
	}
	if r.DepartmentHead != nil {
		overrides[org.TierDepartmentHead] = org.TierLabel{JA: r.DepartmentHead.JA, EN: r.DepartmentHead.EN}
	}
	return overrides
}

func (h *Handler) getTierLabels(c *echo.Context) error {
	if h.TierLabels == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "tier labels unavailable")
	}
	overrides, version, err := h.TierLabels.GetTierLabelOverrides(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toTierLabelsResp(overrides, version))
}

func (h *Handler) updateTierLabels(c *echo.Context) error {
	if h.TierLabels == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "tier labels unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req updateTierLabelsReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if req.Version < 1 {
		return &ValidationError{Field: "version", Reason: reason.OutOfRange, Params: reason.Params{"min": 1}, Message: "must be >= 1"}
	}
	persisted, version, err := h.TierLabels.SaveTierLabelOverrides(c.Request().Context(), req.toOverrides(), req.Version, p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toTierLabelsResp(persisted, version))
}
