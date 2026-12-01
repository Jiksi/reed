package migrations

import _ "embed"

// InitSQL contains the initial SQLite schema and FTS5 setup.
//
//go:embed 001_init.sql
var InitSQL string
