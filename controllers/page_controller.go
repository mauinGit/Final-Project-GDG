package controllers

import (
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"

	"FinalProjectBE/middleware"
	"FinalProjectBE/models"
	"FinalProjectBE/service"
)

// PageController menyajikan halaman HTML yang tertanam di binary.
type PageController struct {
	pages     fs.FS
	auth      *service.AuthService
	jwtSecret string
	secure    bool
}

func NewPageController(pages fs.FS, auth *service.AuthService, jwtSecret string, secure bool) *PageController {
	return &PageController{pages: pages, auth: auth, jwtSecret: jwtSecret, secure: secure}
}

// Serve mengembalikan handler untuk satu file halaman, misalnya "kasir.html".
func (p *PageController) Serve(file string) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := fs.ReadFile(p.pages, file)
		if err != nil {
			c.String(http.StatusNotFound, "Halaman tidak ditemukan")
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "text/html; charset=utf-8", body)
	}
}

// Root mengarahkan ke halaman utama peran, atau ke /login bila belum masuk.
func (p *PageController) Root(c *gin.Context) {
	role := middleware.SessionRole(c, p.auth, p.jwtSecret, p.secure)
	if role == "" {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	c.Redirect(http.StatusFound, models.HomePath(role))
}

// Login menampilkan halaman masuk, kecuali pengguna sudah masuk.
func (p *PageController) Login(c *gin.Context) {
	if role := middleware.SessionRole(c, p.auth, p.jwtSecret, p.secure); role != "" {
		c.Redirect(http.StatusFound, models.HomePath(role))
		return
	}
	p.Serve("login.html")(c)
}
