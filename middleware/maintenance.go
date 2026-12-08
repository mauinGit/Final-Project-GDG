package middleware

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var maintenancePage = template.Must(template.New("maintenance").Parse(`<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sedang perbaikan · Kedai Mang Robin</title>
<link rel="stylesheet" href="/assets/app.css">
</head>
<body>
<main class="maintenance">
  <img class="maintenance-logo" src="/assets/logo.webp" alt="Logo Nasi Goreng Mang Robin" width="120" height="120">
  <h1>Sedang dalam perbaikan</h1>
  <p>{{.}}</p>
</main>
</body>
</html>
`))

// Maintenance menutup aplikasi sementara dengan pesan dari MAINTENANCE_MESSAGE.
// Aset, /healthz, dan /readyz tetap bisa diakses agar server masih bisa dipantau.
// Pesan kosong berarti mode perbaikan mati.
func Maintenance(message string) gin.HandlerFunc {
	message = strings.TrimSpace(message)
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if message == "" || strings.HasPrefix(p, "/assets/") || p == "/healthz" || p == "/readyz" {
			c.Next()
			return
		}
		c.Header("Retry-After", "3600")
		c.Header("Cache-Control", "no-store")
		if strings.HasPrefix(p, "/api/") {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": message})
			return
		}
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Status(http.StatusServiceUnavailable)
		_ = maintenancePage.Execute(c.Writer, message)
		c.Abort()
	}
}
