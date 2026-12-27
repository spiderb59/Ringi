package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
)

const maxCodeRunes = 64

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
