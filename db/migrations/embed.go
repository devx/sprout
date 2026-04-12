package migrations

import "embed"

// FS exposes the SQL migrations for runtime application bootstrap.
//
//go:embed *.sql
var FS embed.FS
