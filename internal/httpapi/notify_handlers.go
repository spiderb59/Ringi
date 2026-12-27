package httpapi

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/org"
)

func permStrings(perms []org.Permission) []string {
	out := make([]string, len(perms))
	for i, p := range perms {
		out[i] = string(p)
	}
	return out
}

// NotifyFlow defines the consumer-side interface for delegation and notification endpoints.
type NotifyFlow interface {
	ListDelegations(ctx context.Context, actorID string, canManageAny bool, limit, offset int) (notify.DelegationPage, error)
	CreateDelegation(ctx context.Context, actorID string, perms []string, principalID, delegateID string, startsAt, endsAt time.Time, reason string) (notify.Delegation, error)
	UpdateDelegation(ctx context.Context, actorID string, perms []string, delegationID string, startsAt, endsAt time.Time, reason string) (notify.Delegation, error)
	RevokeDelegation(ctx context.Context, actorID string, perms []string, delegationID string) error
	ListNotifications(ctx context.Context, userID string, unreadOnly bool, limit, offset int) (notify.NotificationPage, error)
	UnreadCount(ctx context.Context, userID string) (int64, error)
	MarkRead(ctx context.Context, userID, notificationID string) error
	MarkAllRead(ctx context.Context, userID string) (int64, error)
}

type delegationDTO struct {
	ID          string     `json:"id"`
	PrincipalID string     `json:"principal_id"`
	DelegateID  string     `json:"delegate_id"`
	StartsAt    time.Time  `json:"starts_at"`
	EndsAt      time.Time  `json:"ends_at"`
	Reason      string     `json:"reason"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty"`
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func toDelegationDTO(d notify.Delegation) delegationDTO {
	return delegationDTO{
		ID:          d.ID,
		PrincipalID: d.PrincipalID,
		DelegateID:  d.DelegateID,
		StartsAt:    d.StartsAt,
		EndsAt:      d.EndsAt,
		Reason:      d.Reason,
		RevokedAt:   d.RevokedAt,
		CreatedBy:   d.CreatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

type notificationDTO struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	EventType string     `json:"event_type"`
	RequestID *string    `json:"request_id,omitempty"`
	TitleJA   string     `json:"title_ja"`
	TitleEN   string     `json:"title_en"`
	BodyJA    string     `json:"body_ja"`
	BodyEN    string     `json:"body_en"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

func toNotificationDTO(n notify.Notification) notificationDTO {
	return notificationDTO{
		ID:        n.ID,
		UserID:    n.UserID,
		EventType: n.EventType,
		RequestID: n.RequestID,
		TitleJA:   n.TitleJA,
		TitleEN:   n.TitleEN,
		BodyJA:    n.BodyJA,
		BodyEN:    n.BodyEN,
		ReadAt:    n.ReadAt,
		CreatedAt: n.CreatedAt,
	}
}

type createDelegationBody struct {
	PrincipalID string    `json:"principal_id"`
	DelegateID  string    `json:"delegate_id"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Reason      string    `json:"reason"`
}

type updateDelegationBody struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Reason   string    `json:"reason"`
}

func (h *Handler) listDelegations(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	limit, offset := parsePageParams(c)
	canManageAny := slices.Contains(p.Permissions, org.PermDelegationsManageAny)
	page, err := h.Notify.ListDelegations(c.Request().Context(), p.UserID, canManageAny, limit, offset)
	if err != nil {
		return err
	}
	items := make([]delegationDTO, 0, len(page.Delegations))
	for _, d := range page.Delegations {
		items = append(items, toDelegationDTO(d))
	}
	return c.JSON(http.StatusOK, map[string]any{
		"delegations": items,
		"total":       page.Total,
		"limit":       page.Limit,
		"offset":      page.Offset,
	})
}

func (h *Handler) createDelegation(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var body createDelegationBody
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	d, err := h.Notify.CreateDelegation(c.Request().Context(), p.UserID, permStrings(p.Permissions), body.PrincipalID, body.DelegateID, body.StartsAt, body.EndsAt, body.Reason)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toDelegationDTO(d))
}

func (h *Handler) updateDelegation(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var body updateDelegationBody
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	d, err := h.Notify.UpdateDelegation(c.Request().Context(), p.UserID, permStrings(p.Permissions), c.Param("delegationId"), body.StartsAt, body.EndsAt, body.Reason)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toDelegationDTO(d))
}

func (h *Handler) revokeDelegation(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.Notify.RevokeDelegation(c.Request().Context(), p.UserID, permStrings(p.Permissions), c.Param("delegationId")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) listNotifications(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	limit, offset := parsePageParams(c)
	unreadOnly := c.QueryParam("unread_only") == "true"
	page, err := h.Notify.ListNotifications(c.Request().Context(), p.UserID, unreadOnly, limit, offset)
	if err != nil {
		return err
	}
	items := make([]notificationDTO, 0, len(page.Notifications))
	for _, n := range page.Notifications {
		items = append(items, toNotificationDTO(n))
	}
	return c.JSON(http.StatusOK, map[string]any{
		"notifications": items,
		"total":         page.Total,
		"limit":         page.Limit,
		"offset":        page.Offset,
	})
}

func (h *Handler) getUnreadNotificationCount(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	count, err := h.Notify.UnreadCount(c.Request().Context(), p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"unread_count": count})
}

func (h *Handler) markNotificationRead(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.Notify.MarkRead(c.Request().Context(), p.UserID, c.Param("notificationId")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) markAllNotificationsRead(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	count, err := h.Notify.MarkAllRead(c.Request().Context(), p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"unread_count": count})
}

func parsePageParams(c *echo.Context) (int, int) {
	limit := 20
	if raw := c.QueryParam("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	offset := 0
	if raw := c.QueryParam("offset"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			offset = v
		}
	}
	return limit, offset
}
