// Package migrations embeds this directory's .sql files so bootstrap.go can
// run them via golang-migrate's iofs source, without depending on the
// migrations/ directory existing on disk at runtime.
package migrations

import "embed"

var (
	// FS holds the embedded SQL migration files.
	//
	//go:embed *.sql
	FS embed.FS
)
