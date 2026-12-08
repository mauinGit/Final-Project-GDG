// Package frontend menanam halaman HTML, CSS, dan JavaScript ke dalam binary,
// sehingga server lokal dan fungsi Vercel menyajikan file yang sama.
package frontend

import "embed"

//go:embed pages assets
var FS embed.FS
