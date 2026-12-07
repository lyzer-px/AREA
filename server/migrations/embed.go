// Package migrations embeds the Goose SQL files in the binary.
package migrations

import "embed"

// FS holds every migration, applied in the order of their timestamps.
//
//go:embed *.sql
var FS embed.FS
