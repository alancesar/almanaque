// Package migrations embeds this directory's .sql files so bootstrap.go can
// run them via golang-migrate's iofs source, without depending on the
// migrations/ directory existing on disk at runtime.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
