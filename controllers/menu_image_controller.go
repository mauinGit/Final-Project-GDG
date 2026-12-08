package controllers

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"FinalProjectBE/repository"
	"FinalProjectBE/service"
)

type MenuImageController struct {
	svc *service.MenuImageService
}

func NewMenuImageController(svc *service.MenuImageService) *MenuImageController {
	return &MenuImageController{svc: svc}
}

// Get godoc
// @Summary  Foto menu
// @Tags     menu
// @Produce  image/jpeg,image/png,image/webp
// @Param    id path int true "ID menu"
// @Success  200
// @Failure  404 {object} map[string]string
// @Router   /menu/{id}/image [get]
func (ctrl *MenuImageController) Get(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	ct, data, err := ctrl.svc.Get(c.Request.Context(), id)
	if errors.Is(err, repository.ErrMenuImageNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Foto menu tidak ditemukan"})
		return
	}
	if err != nil {
		serverError(c, err)
		return
	}
	// URL foto memuat ?v=<waktu ubah>, jadi isi untuk satu URL tidak pernah berubah.
	c.Header("Cache-Control", "private, max-age=31536000, immutable")
	c.Data(http.StatusOK, ct, data)
}

// Upload godoc
// @Summary      Pasang atau ganti foto menu
// @Description  Multipart field "image": JPG, PNG, atau WebP, maksimal 1 MB.
// @Tags         menu
// @Accept       multipart/form-data
// @Param        id    path     int  true "ID menu"
// @Param        image formData file true "Foto menu"
// @Success      204
// @Failure      404 {object} map[string]string
// @Failure      422 {object} map[string]string
// @Router       /menu/{id}/image [put]
func (ctrl *MenuImageController) Upload(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxMenuImageBytes+64<<10)
	file, _, err := c.Request.FormFile("image")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": service.ErrImageTooLarge.Error()})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": service.ErrImageEmpty.Error()})
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, service.MaxMenuImageBytes+1))
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": service.ErrImageEmpty.Error()})
		return
	}
	if err := ctrl.svc.Set(c.Request.Context(), id, data); err != nil {
		switch {
		case errors.Is(err, repository.ErrMenuItemNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Menu tidak ditemukan"})
		case errors.Is(err, service.ErrImageEmpty), errors.Is(err, service.ErrImageTooLarge), errors.Is(err, service.ErrImageType):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			serverError(c, err)
		}
		return
	}
	c.Status(http.StatusNoContent)
}

// Delete godoc
// @Summary  Hapus foto menu (kembali memakai ikon kategori)
// @Tags     menu
// @Param    id path int true "ID menu"
// @Success  204
// @Router   /menu/{id}/image [delete]
func (ctrl *MenuImageController) Delete(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	if err := ctrl.svc.Delete(c.Request.Context(), id); err != nil {
		serverError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
