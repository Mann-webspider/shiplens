// Package migrations holds the numbered SQL migrations, embedded so the binary
// stays a single file with no companion directory to lose.
package migrations

import "embed"

// FS holds the numbered migrations, read by the runner in the sqlite package.
//
//go:embed *.sql
var FS embed.FS
