// Package migrations embeds the SQL migration files in the binary.
package migrations

import "embed"

// FS holds the *.sql files of this directory, applied in lexical order. The pattern is
// "*" rather than "*.sql" so the embed never fails on a pattern that matches nothing;
// migrate.Up ignores everything that is not a .sql file (here, the Go files).
//
//go:embed *
var FS embed.FS
