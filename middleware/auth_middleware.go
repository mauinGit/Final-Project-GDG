package middleware

import (
	"crypto/subtle"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"FinalProjectBE/models"
	"FinalProjectBE/service"
	"FinalProjectBE/session"
	"FinalProjectBE/utils"
)

const (
	ContextUserID = "userID"
	ContextRole   = "role"
)

// Authenticate membaca identitas dari header "Authorization: Bearer" atau
// dari cookie sesi. Tidak menolak permintaan; penolakan dilakukan RequireAuth.
func Authenticate(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		if header := c.GetHeader("Authorization"); header != "" {
			parts := strings.SplitN(header, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			}
		}
		if token == "" {
			token = session.Read(c.Request, session.AccessCookie)
		}
		if token != "" {
			if claims, err := utils.ParseToken(token, jwtSecret); err == nil {
				c.Set(ContextUserID, claims.UserID)
				c.Set(ContextRole, claims.Role)
			}
		}
		c.Next()
	}
}

// RequireAuth menolak permintaan API tanpa sesi yang valid.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := c.Get(ContextUserID); !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sesi berakhir, silakan masuk lagi"})
			return
		}
		c.Next()
	}
}

// RequireRole membatasi endpoint API untuk peran tertentu (NFR-04: di sisi server).
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(ContextRole)
		if !slices.Contains(roles, role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Akses ditolak untuk peran ini"})
			return
		}
		c.Next()
	}
}

// CSRF mewajibkan header X-CSRF-Token yang sama dengan cookie of_csrf untuk
// setiap permintaan yang mengubah data dan membawa cookie sesi. Permintaan
// yang hanya memakai header Authorization tidak rentan CSRF sehingga dilewati.
func CSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		usesCookie := session.Read(c.Request, session.AccessCookie) != "" ||
			session.Read(c.Request, session.RefreshCookie) != ""
		if !usesCookie || c.GetHeader("Authorization") != "" {
			c.Next()
			return
		}

		cookie := session.Read(c.Request, session.CSRFCookie)
		header := c.GetHeader(session.CSRFHeader)
		if cookie == "" || subtle.ConstantTimeCompare([]byte(cookie), []byte(header)) != 1 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Sesi halaman sudah lama. Muat ulang halaman lalu coba lagi."})
			return
		}
		c.Next()
	}
}

// PageGuard menjaga halaman HTML. Tanpa sesi: dialihkan ke /login. Peran yang
// tidak berhak: dialihkan ke halaman utama perannya (bagian 4 PRD), bukan error.
// Access token yang kedaluwarsa diperbarui di sini memakai refresh token.
func PageGuard(auth *service.AuthService, jwtSecret string, secure bool, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := pageRole(c, auth, jwtSecret, secure)
		if role == "" {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		if len(roles) > 0 && !slices.Contains(roles, role) {
			c.Redirect(http.StatusFound, models.HomePath(role))
			c.Abort()
			return
		}
		c.Set(ContextRole, role)
		c.Next()
	}
}

// pageRole mengembalikan peran dari sesi saat ini, atau "" bila tidak ada sesi.
func pageRole(c *gin.Context, auth *service.AuthService, jwtSecret string, secure bool) string {
	if token := session.Read(c.Request, session.AccessCookie); token != "" {
		if claims, err := utils.ParseToken(token, jwtSecret); err == nil {
			return claims.Role
		}
	}
	refresh := session.Read(c.Request, session.RefreshCookie)
	if refresh == "" {
		return ""
	}
	result, err := auth.Refresh(c.Request.Context(), refresh)
	if err != nil {
		return ""
	}
	session.Set(c.Writer, session.Result{
		AccessToken:      result.Token,
		RefreshToken:     result.RefreshToken,
		Remember:         result.Remember,
		RefreshExpiresAt: result.RefreshExpiresAt,
	}, secure)
	return result.Role
}

// SessionRole dipakai halaman /login dan / untuk mengetahui apakah sudah masuk.
func SessionRole(c *gin.Context, auth *service.AuthService, jwtSecret string, secure bool) string {
	return pageRole(c, auth, jwtSecret, secure)
}
