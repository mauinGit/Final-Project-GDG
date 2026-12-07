// Package migrations menanam file .sql ke dalam binary, sehingga migrasi
// tetap tersedia di Vercel yang tidak menyalin folder ini ke runtime.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
