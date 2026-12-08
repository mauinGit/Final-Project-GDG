package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"FinalProjectBE/middleware"
	"FinalProjectBE/models"
	"FinalProjectBE/repository"
	"FinalProjectBE/service"
	"FinalProjectBE/session"
)

type AuthController struct {
	authService   *service.AuthService
	secureCookies bool
}

func NewAuthController(authService *service.AuthService, secureCookies bool) *AuthController {
	return &AuthController{authService: authService, secureCookies: secureCookies}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Remember bool   `json:"remember"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
}

func (ctrl *AuthController) writeSession(c *gin.Context, r *service.LoginResult) {
	session.Set(c.Writer, session.Result{
		AccessToken:      r.Token,
		RefreshToken:     r.RefreshToken,
		Remember:         r.Remember,
		RefreshExpiresAt: r.RefreshExpiresAt,
	}, ctrl.secureCookies)
}

// Login godoc
// @Summary      Masuk
// @Description  Memeriksa username dan kata sandi, lalu menulis cookie sesi (HttpOnly). remember=true membuat sesi bertahan 30 hari.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body loginRequest true "Username dan kata sandi"
// @Success      200 {object} map[string]interface{} "role dan halaman tujuan"
// @Failure      401 {object} map[string]string "Username atau kata sandi salah"
// @Router       /auth/login [post]
func (ctrl *AuthController) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username dan kata sandi wajib diisi"})
		return
	}

	result, err := ctrl.authService.Login(c.Request.Context(), req.Username, req.Password, req.Remember)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": service.ErrInvalidCredentials.Error()})
			return
		}
		serverError(c, err)
		return
	}

	ctrl.writeSession(c, result)
	c.JSON(http.StatusOK, gin.H{
		"role":       result.Role,
		"home":       models.HomePath(result.Role),
		"expires_in": result.ExpiresIn,
	})
}

// Refresh godoc
// @Summary      Perbarui sesi
// @Description  Menukar refresh token di cookie dengan pasangan token baru.
// @Tags         auth
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} map[string]string "Sesi tidak berlaku"
// @Router       /auth/refresh [post]
func (ctrl *AuthController) Refresh(c *gin.Context) {
	token := session.Read(c.Request, session.RefreshCookie)
	result, err := ctrl.authService.Refresh(c.Request.Context(), token)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRefreshReused),
			errors.Is(err, service.ErrRefreshExpired):
			session.Clear(c.Writer, ctrl.secureCookies)
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrInvalidRefresh):
			// Tidak menghapus cookie: bisa jadi tab lain baru saja memperbarui sesi.
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		default:
			serverError(c, err)
		}
		return
	}

	ctrl.writeSession(c, result)
	c.JSON(http.StatusOK, gin.H{"role": result.Role, "expires_in": result.ExpiresIn})
}

// Logout godoc
// @Summary      Keluar
// @Description  Mencabut sesi di perangkat ini dan menghapus cookie.
// @Tags         auth
// @Success      204 "Berhasil keluar"
// @Router       /auth/logout [post]
func (ctrl *AuthController) Logout(c *gin.Context) {
	if token := session.Read(c.Request, session.RefreshCookie); token != "" {
		if err := ctrl.authService.Logout(c.Request.Context(), token); err != nil &&
			!errors.Is(err, service.ErrInvalidRefresh) {
			serverError(c, err)
			return
		}
	}
	session.Clear(c.Writer, ctrl.secureCookies)
	c.Status(http.StatusNoContent)
}

// Me godoc
// @Summary      Pengguna saat ini
// @Tags         auth
// @Produce      json
// @Success      200 {object} models.User
// @Failure      401 {object} map[string]string
// @Router       /auth/me [get]
func (ctrl *AuthController) Me(c *gin.Context) {
	user, err := ctrl.authService.Me(c.Request.Context(), c.GetInt64(middleware.ContextUserID))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Akun tidak ditemukan, silakan masuk lagi"})
			return
		}
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"name":     user.Name,
		"role":     user.Role,
		"home":     models.HomePath(user.Role),
	})
}

// ChangePassword godoc
// @Summary      Ganti kata sandi sendiri
// @Description  Setelah berhasil, semua sesi akun ini berakhir dan pengguna perlu masuk lagi.
// @Tags         auth
// @Accept       json
// @Param        request body changePasswordRequest true "Kata sandi lama dan baru"
// @Success      204
// @Failure      422 {object} map[string]string
// @Router       /auth/password [post]
func (ctrl *AuthController) ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kata sandi lama dan baru wajib diisi"})
		return
	}
	err := ctrl.authService.ChangePassword(c.Request.Context(),
		c.GetInt64(middleware.ContextUserID), req.CurrentPassword, req.NewPassword)
	if err != nil {
		writePasswordError(c, err)
		return
	}
	session.Clear(c.Writer, ctrl.secureCookies)
	c.Status(http.StatusNoContent)
}

// ListKoki godoc
// @Summary      Daftar akun Koki
// @Tags         users
// @Produce      json
// @Success      200 {array} models.User
// @Router       /users [get]
func (ctrl *AuthController) ListKoki(c *gin.Context) {
	users, err := ctrl.authService.ListKoki(c.Request.Context())
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

// ResetPassword godoc
// @Summary      Atur ulang kata sandi akun Koki
// @Tags         users
// @Accept       json
// @Param        id path int true "ID akun Koki"
// @Param        request body resetPasswordRequest true "Kata sandi baru"
// @Success      204
// @Failure      403 {object} map[string]string "Bukan akun Koki"
// @Router       /users/{id}/password [put]
func (ctrl *AuthController) ResetPassword(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kata sandi baru wajib diisi"})
		return
	}
	if err := ctrl.authService.ResetPassword(c.Request.Context(), id, req.NewPassword); err != nil {
		writePasswordError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writePasswordError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrWrongPassword),
		errors.Is(err, service.ErrPasswordTooShort),
		errors.Is(err, service.ErrPasswordTooLong):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrResetNotAllowed):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, repository.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Akun tidak ditemukan"})
	default:
		serverError(c, err)
	}
}
