// Package migrations embeds the versioned SQL migrations (golang-migrate file format).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
