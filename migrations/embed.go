package migrations

import _ "embed"

// InitSQL contains the initial SQLite schema and FTS5 setup.
//
//go:embed 001_init.sql
var InitSQL string

// V2SQL contains additive v2 tables and indexes.
//
//go:embed 002_v2.sql
var V2SQL string
