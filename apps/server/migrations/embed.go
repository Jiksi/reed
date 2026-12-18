package migrations

import "embed"

// FS embeds all versioned SQL migration files in this directory.
//
//go:embed *.sql
var FS embed.FS
