// Package migrations embeds sequential goose PostgreSQL migration files.
package migrations

import "embed"

// FS embeds all sequential goose SQL migrations.
//
//go:embed *.sql
var FS embed.FS
