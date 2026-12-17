package migrations

import _ "embed"

//go:embed 001_init.sql
var InitSQL string

//go:embed 002_v2.sql
var V2SQL string

//go:embed 003_auth.sql
var AuthSQL string
