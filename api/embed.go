// Package api embeds the OpenAPI 3.1 contract so each server serves its own spec at /api/openapi.yaml.
package api

import _ "embed"

// OpenAPIYAML contains the embedded api/openapi.yaml contract.
//
//go:embed openapi.yaml
var OpenAPIYAML []byte
