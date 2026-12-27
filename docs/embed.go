// Package docs embeds the bilingual living design docs for read-only admin viewing.
package docs

import "embed"

// FS embeds docs/en and docs/jp markdown documents.
//
//go:embed en jp
var FS embed.FS
