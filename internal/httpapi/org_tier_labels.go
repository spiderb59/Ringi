package httpapi

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/org"
)

// TierLabelStore loads resolved department tier labels and persists admin overrides.
type TierLabelStore interface {
	GetResolvedTierLabels(ctx context.Context) (map[org.Tier]org.TierLabel, error)
	SaveTierLabelOverrides(ctx context.Context, overrides map[org.Tier]org.TierLabel, actorID string) (map[org.Tier]org.TierLabel, error)
}

type tierLabelEntryDTO struct {
	JA string `json:"ja"`
	EN string `json:"en"`
}

type tierLabelsResp struct {
	Employee       tierLabelEntryDTO `json:"employee"`
	Manager        tierLabelEntryDTO `json:"manager"`
	DepartmentHead tierLabelEntryDTO `json:"department_head"`
}

type updateTierLabelsReq struct {
	Employee       *tierLabelEntryDTO `json:"employee"`
	Manager        *tierLabelEntryDTO `json:"manager"`
	DepartmentHead *tierLabelEntryDTO `json:"department_head"`
}

func toTierLabelsResp(labels map[org.Tier]org.TierLabel) tierLabelsResp {
	emp := labels[org.TierEmployee]
	mgr := labels[org.TierManager]
	head := labels[org.TierDepartmentHead]
	return tierLabelsResp{
		Employee:       tierLabelEntryDTO{JA: emp.JA, EN: emp.EN},
		Manager:        tierLabelEntryDTO{JA: mgr.JA, EN: mgr.EN},
		DepartmentHead: tierLabelEntryDTO{JA: head.JA, EN: head.EN},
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
	labels, err := h.TierLabels.GetResolvedTierLabels(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toTierLabelsResp(labels))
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
	updated, err := h.TierLabels.SaveTierLabelOverrides(c.Request().Context(), req.toOverrides(), p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toTierLabelsResp(updated))
}
