package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
	"FinalProjectBE/service"
)

type MenuController struct {
	svc *service.MenuService
}

func NewMenuController(svc *service.MenuService) *MenuController {
	return &MenuController{svc: svc}
}

type categoryRequest struct {
	Name string `json:"name"`
	Icon string `json:"icon" example:"makanan"` // makanan | minuman | snack; kosong = ditebak dari nama
}

type menuRequest struct {
	CategoryID int64  `json:"category_id"`
	Name       string `json:"name"`
	Price      *int   `json:"price"`
	// RiceOptional & NoRiceDiscount: pilihan "tanpa nasi". Saat PATCH, kosong berarti tidak diubah.
	RiceOptional   *bool `json:"rice_optional"`
	NoRiceDiscount *int  `json:"no_rice_discount"`
}

type variantRequest struct {
	Name  string `json:"name"`
	Price *int   `json:"price"` // kosong/null = ikut harga menu
}

type activeRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

type orderRequest struct {
	IDs []int64 `json:"ids" binding:"required"`
}

type menuOrderRequest struct {
	CategoryID int64   `json:"category_id" binding:"required"`
	IDs        []int64 `json:"ids" binding:"required"`
}

// List godoc
// @Summary      Daftar menu per kategori
// @Description  Kategori terurut beserta menu dan variannya. Tanpa ?all=1 hanya menu dan varian aktif (untuk halaman pesanan).
// @Tags         menu
// @Produce      json
// @Param        all query int false "1 = sertakan menu dan varian nonaktif"
// @Success      200 {array} models.Category
// @Router       /menu [get]
func (ctrl *MenuController) List(c *gin.Context) {
	cats, err := ctrl.svc.List(c.Request.Context(), c.Query("all") == "1")
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, cats)
}

// ---------------------------------------------------------------- kategori

// CreateCategory godoc
// @Summary  Tambah kategori
// @Tags     menu
// @Accept   json
// @Param    request body categoryRequest true "Nama kategori"
// @Success  201 {object} models.Category
// @Router   /categories [post]
func (ctrl *MenuController) CreateCategory(c *gin.Context) {
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	cat := &models.Category{Name: req.Name, Icon: req.Icon}
	if err := ctrl.svc.CreateCategory(c.Request.Context(), cat); err != nil {
		writeMenuError(c, err)
		return
	}
	c.JSON(http.StatusCreated, cat)
}

// UpdateCategory godoc
// @Summary  Ubah nama kategori
// @Tags     menu
// @Param    id path int true "ID kategori"
// @Param    request body categoryRequest true "Nama kategori"
// @Success  200 {object} models.Category
// @Router   /categories/{id} [patch]
func (ctrl *MenuController) UpdateCategory(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	cat := &models.Category{ID: id, Name: req.Name, Icon: req.Icon}
	if err := ctrl.svc.UpdateCategory(c.Request.Context(), cat); err != nil {
		writeMenuError(c, err)
		return
	}
	c.JSON(http.StatusOK, cat)
}

// DeleteCategory godoc
// @Summary      Hapus kategori
// @Description  Ditolak jika kategori masih berisi menu.
// @Tags         menu
// @Param        id path int true "ID kategori"
// @Success      204
// @Failure      409 {object} map[string]string
// @Router       /categories/{id} [delete]
func (ctrl *MenuController) DeleteCategory(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	if err := ctrl.svc.DeleteCategory(c.Request.Context(), id); err != nil {
		writeMenuError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ReorderCategories godoc
// @Summary      Simpan urutan kategori
// @Description  ids berisi semua ID kategori dalam urutan baru.
// @Tags         menu
// @Param        request body orderRequest true "Urutan baru"
// @Success      204
// @Router       /categories/order [put]
func (ctrl *MenuController) ReorderCategories(c *gin.Context) {
	var req orderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	if err := ctrl.svc.ReorderCategories(c.Request.Context(), req.IDs); err != nil {
		writeMenuError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------------------------------------------------------------- menu

func (req menuRequest) toModel(id int64) *models.MenuItem {
	price := -1 // kosong dianggap tidak valid
	if req.Price != nil {
		price = *req.Price
	}
	m := &models.MenuItem{ID: id, CategoryID: req.CategoryID, Name: req.Name, Price: price}
	if req.RiceOptional != nil {
		m.RiceOptional = *req.RiceOptional
	}
	if req.NoRiceDiscount != nil {
		m.NoRiceDiscount = *req.NoRiceDiscount
	}
	return m
}

// CreateMenu godoc
// @Summary  Tambah menu
// @Tags     menu
// @Param    request body menuRequest true "Data menu"
// @Success  201 {object} models.MenuItem
// @Router   /menu [post]
func (ctrl *MenuController) CreateMenu(c *gin.Context) {
	var req menuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	m := req.toModel(0)
	if err := ctrl.svc.CreateMenu(c.Request.Context(), m); err != nil {
		writeMenuError(c, err)
		return
	}
	c.JSON(http.StatusCreated, m)
}

// GetMenu godoc
// @Summary  Detail menu
// @Tags     menu
// @Param    id path int true "ID menu"
// @Success  200 {object} models.MenuItem
// @Router   /menu/{id} [get]
func (ctrl *MenuController) GetMenu(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	m, err := ctrl.svc.GetMenu(c.Request.Context(), id)
	if err != nil {
		writeMenuError(c, err)
		return
	}
	c.JSON(http.StatusOK, m)
}

// UpdateMenu godoc
// @Summary  Ubah menu
// @Tags     menu
// @Param    id path int true "ID menu"
// @Param    request body menuRequest true "Data menu"
// @Success  200 {object} models.MenuItem
// @Router   /menu/{id} [patch]
func (ctrl *MenuController) UpdateMenu(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req menuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	m := req.toModel(id)
	if req.RiceOptional == nil || req.NoRiceDiscount == nil {
		// Klien lama tidak mengirim pilihan nasi: pertahankan nilai yang tersimpan.
		cur, err := ctrl.svc.GetMenu(c.Request.Context(), id)
		if err != nil {
			writeMenuError(c, err)
			return
		}
		if req.RiceOptional == nil {
			m.RiceOptional = cur.RiceOptional
		}
		if req.NoRiceDiscount == nil {
			m.NoRiceDiscount = cur.NoRiceDiscount
		}
	}
	if err := ctrl.svc.UpdateMenu(c.Request.Context(), m); err != nil {
		writeMenuError(c, err)
		return
	}
	c.JSON(http.StatusOK, m)
}

// DeleteMenu godoc
// @Summary      Hapus menu
// @Description  Soft delete: menu hilang dari daftar, riwayat pesanan tetap utuh.
// @Tags         menu
// @Param        id path int true "ID menu"
// @Success      204
// @Router       /menu/{id} [delete]
func (ctrl *MenuController) DeleteMenu(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	if err := ctrl.svc.DeleteMenu(c.Request.Context(), id); err != nil {
		writeMenuError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// SetMenuActive godoc
// @Summary  Aktifkan atau nonaktifkan menu
// @Tags     menu
// @Param    id path int true "ID menu"
// @Param    request body activeRequest true "Status aktif"
// @Success  204
// @Router   /menu/{id}/active [patch]
func (ctrl *MenuController) SetMenuActive(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req activeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	if err := ctrl.svc.SetMenuActive(c.Request.Context(), id, *req.IsActive); err != nil {
		writeMenuError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ReorderMenus godoc
// @Summary      Simpan urutan menu dalam satu kategori
// @Tags         menu
// @Param        request body menuOrderRequest true "Kategori dan urutan baru"
// @Success      204
// @Router       /menu/order [put]
func (ctrl *MenuController) ReorderMenus(c *gin.Context) {
	var req menuOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	if err := ctrl.svc.ReorderMenus(c.Request.Context(), req.CategoryID, req.IDs); err != nil {
		writeMenuError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------------------------------------------------------------- varian

// CreateVariant godoc
// @Summary  Tambah varian menu
// @Tags     menu
// @Param    id path int true "ID menu"
// @Param    request body variantRequest true "Data varian"
// @Success  201 {object} models.MenuVariant
// @Router   /menu/{id}/variants [post]
func (ctrl *MenuController) CreateVariant(c *gin.Context) {
	menuID, ok := paramID(c)
	if !ok {
		return
	}
	var req variantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	v := &models.MenuVariant{MenuItemID: menuID, Name: req.Name, Price: req.Price}
	if err := ctrl.svc.CreateVariant(c.Request.Context(), v); err != nil {
		writeMenuError(c, err)
		return
	}
	c.JSON(http.StatusCreated, v)
}

// UpdateVariant godoc
// @Summary  Ubah varian
// @Tags     menu
// @Param    id path int true "ID varian"
// @Param    request body variantRequest true "Data varian"
// @Success  200 {object} models.MenuVariant
// @Router   /variants/{id} [patch]
func (ctrl *MenuController) UpdateVariant(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req variantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	v := &models.MenuVariant{ID: id, Name: req.Name, Price: req.Price}
	if err := ctrl.svc.UpdateVariant(c.Request.Context(), v); err != nil {
		writeMenuError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

// DeleteVariant godoc
// @Summary  Hapus varian
// @Tags     menu
// @Param    id path int true "ID varian"
// @Success  204
// @Router   /variants/{id} [delete]
func (ctrl *MenuController) DeleteVariant(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	if err := ctrl.svc.DeleteVariant(c.Request.Context(), id); err != nil {
		writeMenuError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// SetVariantActive godoc
// @Summary  Aktifkan atau nonaktifkan varian
// @Tags     menu
// @Param    id path int true "ID varian"
// @Param    request body activeRequest true "Status aktif"
// @Success  204
// @Router   /variants/{id}/active [patch]
func (ctrl *MenuController) SetVariantActive(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req activeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	if err := ctrl.svc.SetVariantActive(c.Request.Context(), id, *req.IsActive); err != nil {
		writeMenuError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// writeMenuError menerjemahkan error domain menjadi status HTTP dan pesan yang mudah dipahami.
func writeMenuError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrMenuItemNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Menu tidak ditemukan"})
	case errors.Is(err, repository.ErrCategoryNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Kategori tidak ditemukan"})
	case errors.Is(err, repository.ErrVariantNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Varian tidak ditemukan"})
	case errors.Is(err, repository.ErrCategoryNotEmpty):
		c.JSON(http.StatusConflict, gin.H{"error": "Kategori masih berisi menu. Pindahkan atau hapus menunya dulu."})
	case errors.Is(err, repository.ErrInvalidOrderList):
		c.JSON(http.StatusConflict, gin.H{"error": "Daftar menu sudah berubah. Muat ulang halaman lalu coba lagi."})
	case errors.Is(err, service.ErrCategoryNameTaken),
		errors.Is(err, service.ErrMenuNameTaken),
		errors.Is(err, service.ErrVariantNameTaken):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrCategoryNameRequired),
		errors.Is(err, service.ErrCategoryIcon),
		errors.Is(err, service.ErrCategoryNameTooLong),
		errors.Is(err, service.ErrMenuNameRequired),
		errors.Is(err, service.ErrMenuNameTooLong),
		errors.Is(err, service.ErrMenuCategoryEmpty),
		errors.Is(err, service.ErrMenuPriceInvalid),
		errors.Is(err, service.ErrNoRiceDiscountInvalid),
		errors.Is(err, service.ErrVariantNameRequired),
		errors.Is(err, service.ErrVariantNameTooLong),
		errors.Is(err, service.ErrOrderListEmpty):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		serverError(c, err)
	}
}
