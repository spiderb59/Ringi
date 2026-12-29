package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
)

const maxCodeRunes = 64

// bindJSON binds a JSON request body into dst while preserving 413 Payload Too Large
// errors raised by http.MaxBytesReader on chunked or oversized streams.
func bindJSON(c *echo.Context, dst any) error {
	if err := c.Bind(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) || echo.StatusCode(err) == http.StatusRequestEntityTooLarge {
			return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body exceeds maximum allowed size")
		}
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	return nil
}

func readPreAuthCookie(c *echo.Context, name string) (auth.PreAuthToken, error) {
	ck, err := c.Request().Cookie(name)
	if err != nil || strings.TrimSpace(ck.Value) == "" {
		return "", auth.ErrUnauthenticated
	}
	return auth.PreAuthToken(strings.TrimSpace(ck.Value)), nil
}

func unmarshalOptionsMap(raw []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("unmarshal webauthn options: %w", err)
	}
	return m, nil
}
