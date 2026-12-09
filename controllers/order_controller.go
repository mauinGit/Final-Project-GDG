package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"FinalProjectBE/middleware"
	"FinalProjectBE/models"
	"FinalProjectBE/repository"
	"FinalProjectBE/service"
	"github.com/gin-gonic/gin"
)

// OrderController melayani pesanan. Layar kasir dan dapur memperbarui data
// dengan polling ringan, karena Vercel tidak mendukung WebSocket.
type OrderController struct {
	orderService *service.OrderService
}

func NewOrderController(orderService *service.OrderService) *OrderController {
	return &OrderController{orderService: orderService}
}

type orderItemRequest struct {
	MenuItemID int64  `json:"menu_item_id" binding:"required,gt=0"`
	VariantID  *int64 `json:"variant_id"`
	Quantity   int    `json:"quantity" binding:"required,gt=0,lte=999"`
	Note       string `json:"note" binding:"max=200"`
	// WithoutRice: pesan tanpa nasi (hanya menu dengan rice_optional); harga otomatis dipotong.
	WithoutRice bool `json:"without_rice"`
}

type orderPayload struct {
	// Source: "dine_in" (default, wajib table_number), "takeaway" (wajib customer_name), atau "grab".
	Source       string `json:"source"`
	GrabOrderID  string `json:"grab_order_id" binding:"max=50"`
	TableNumber  string `json:"table_number" binding:"max=10"`
	CustomerName string `json:"customer_name" binding:"max=100"`
	// PaymentMethod: "cash" (default) atau "qris". Diabaikan untuk pesanan Grab.
	PaymentMethod string             `json:"payment_method"`
	Items         []orderItemRequest `json:"items" binding:"required,min=1,max=100,dive"`
	// AmountPaid: uang tunai yang diterima, wajib untuk pesanan di tempat.
	AmountPaid int `json:"amount_paid"`
	// GrabTotal: total sesuai aplikasi Grab, opsional. Kosong berarti dihitung dari harga menu.
	GrabTotal *int `json:"grab_total"`
}

type updateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type cancelRequest struct {
	Reason string `json:"reason"`
}

func (req orderPayload) input(cashierID int64) service.OrderInput {
	items := make([]models.OrderItem, len(req.Items))
	for i, it := range req.Items {
		items[i] = models.OrderItem{MenuItemID: it.MenuItemID, VariantID: it.VariantID, Quantity: it.Quantity, Note: it.Note, WithoutRice: it.WithoutRice}
	}
	return service.OrderInput{
		Source: req.Source, GrabOrderID: req.GrabOrderID, TableNumber: req.TableNumber,
		CustomerName: req.CustomerName, PaymentMethod: req.PaymentMethod,
		Items: items, AmountPaid: req.AmountPaid, GrabTotal: req.GrabTotal, CashierID: cashierID,
	}
}

func isKoki(c *gin.Context) bool {
	return c.GetString(middleware.ContextRole) == models.RoleKoki
}

// Create godoc
// @Summary      Buat pesanan baru
// @Description  Kasir membuat pesanan di tempat (tunai) atau pesanan Grab. Nama dan harga item diambil dari data menu. Nomor pesanan otomatis dan mulai lagi dari #001 setiap hari (WIB).
// @Tags         order
// @Accept       json
// @Produce      json
// @Param        request body orderPayload true "Data pesanan"
// @Success      201 {object} models.Order
// @Failure      400 {object} map[string]string "Input tidak valid"
// @Failure      403 {object} map[string]string "Bukan kasir"
// @Failure      409 {object} map[string]string "Kode pesanan Grab sudah dipakai"
// @Failure      422 {object} map[string]string "Menu tidak tersedia atau uang kurang"
// @Router       /orders [post]
func (ctrl *OrderController) Create(c *gin.Context) {
	var req orderPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	order, err := ctrl.orderService.CreateOrder(c.Request.Context(), req.input(c.GetInt64(middleware.ContextUserID)))
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, order)
}

// Update godoc
// @Summary      Ubah pesanan
// @Description  Kasir mengubah item, catatan, atau nama selama pesanan masih Menunggu. Pesanan ditandai "Diubah" di dapur. Sumber pesanan tidak bisa diganti.
// @Tags         order
// @Accept       json
// @Produce      json
// @Param        id path int true "ID pesanan"
// @Param        request body orderPayload true "Isi pesanan yang baru"
// @Success      200 {object} models.Order
// @Failure      404 {object} map[string]string "Pesanan tidak ditemukan"
// @Failure      409 {object} map[string]string "Pesanan sudah dimasak atau kode Grab dipakai"
// @Failure      422 {object} map[string]string "Isi pesanan tidak valid"
// @Router       /orders/{id} [put]
func (ctrl *OrderController) Update(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req orderPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	order, err := ctrl.orderService.UpdateOrder(c.Request.Context(), id, req.input(0))
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}

// List godoc
// @Summary      Daftar pesanan
// @Description  Pesanan berhalaman, terbaru di atas. Koki menerima data tanpa nominal uang.
// @Tags         order
// @Produce      json
// @Param        status query string false "Saring status" Enums(pending, cooking, done, cancelled)
// @Param        date   query string false "Tanggal pesanan (WIB), format YYYY-MM-DD"
// @Param        source query string false "Sumber" Enums(dine_in, grab)
// @Param        q      query string false "Cari nomor pesanan (12 atau #012) atau Kode Pesanan Grab"
// @Param        active query int    false "1 = hanya Menunggu dan Sedang Dimasak, urut dari yang paling lama"
// @Param        page   query int    false "Halaman, mulai dari 1" default(1)
// @Param        limit  query int    false "Baris per halaman, maksimal 100" default(10)
// @Success      200 {object} models.OrderListResult
// @Failure      422 {object} map[string]string "Filter tidak valid"
// @Router       /orders [get]
func (ctrl *OrderController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))

	result, err := ctrl.orderService.ListOrders(c.Request.Context(), repository.OrderFilter{
		Status: c.Query("status"),
		Date:   c.Query("date"),
		From:   c.Query("from"),
		To:     c.Query("to"),
		Source: c.Query("source"),
		Search: c.Query("q"),
		Active: c.Query("active") == "1",
		Ready:  c.Query("ready") == "1",
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		writeOrderError(c, err)
		return
	}

	if isKoki(c) {
		kitchen := models.KitchenListResult{Data: make([]models.KitchenOrder, len(result.Data)), Meta: result.Meta}
		for i, o := range result.Data {
			kitchen.Data[i] = o.ForKitchen()
		}
		c.JSON(http.StatusOK, kitchen)
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetByID godoc
// @Summary      Detail satu pesanan
// @Tags         order
// @Produce      json
// @Param        id path int true "ID pesanan"
// @Success      200 {object} models.Order
// @Failure      404 {object} map[string]string "Pesanan tidak ditemukan"
// @Router       /orders/{id} [get]
func (ctrl *OrderController) GetByID(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	order, err := ctrl.orderService.GetOrder(c.Request.Context(), id)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	if isKoki(c) {
		c.JSON(http.StatusOK, order.ForKitchen())
		return
	}
	c.JSON(http.StatusOK, order)
}

// UpdateStatus godoc
// @Summary      Ubah status pesanan
// @Description  Khusus koki: pending ke cooking, lalu cooking ke done. Tidak bisa dilompati atau dimundurkan.
// @Tags         order
// @Accept       json
// @Produce      json
// @Param        id path int true "ID pesanan"
// @Param        request body updateStatusRequest true "Status baru"
// @Success      200 {object} models.KitchenOrder
// @Failure      409 {object} map[string]string "Status sudah diubah orang lain"
// @Failure      422 {object} map[string]string "Perubahan status tidak diperbolehkan"
// @Router       /orders/{id}/status [patch]
func (ctrl *OrderController) UpdateStatus(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	order, err := ctrl.orderService.UpdateStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, order.ForKitchen())
}

// Undo godoc
// @Summary      Batalkan langkah
// @Description  Khusus koki: mengembalikan status satu langkah (Sedang Dimasak → Menunggu, atau Selesai → Sedang Dimasak) paling lama 60 detik setelah tombol ditekan.
// @Tags         order
// @Produce      json
// @Param        id path int true "ID pesanan"
// @Success      200 {object} models.KitchenOrder
// @Failure      409 {object} map[string]string "Batas waktu sudah lewat"
// @Router       /orders/{id}/undo [post]
func (ctrl *OrderController) Undo(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	order, err := ctrl.orderService.UndoStatus(c.Request.Context(), id)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, order.ForKitchen())
}

// Cancel godoc
// @Summary      Batalkan pesanan
// @Description  Khusus kasir, hanya selama pesanan masih Menunggu, wajib dengan alasan. Pesanan batal tidak dihitung sebagai pemasukan.
// @Tags         order
// @Accept       json
// @Produce      json
// @Param        id path int true "ID pesanan"
// @Param        request body cancelRequest true "Alasan batal"
// @Success      200 {object} models.Order
// @Failure      404 {object} map[string]string "Pesanan tidak ditemukan"
// @Failure      409 {object} map[string]string "Pesanan sudah dimasak"
// @Failure      422 {object} map[string]string "Alasan kosong"
// @Router       /orders/{id}/cancel [post]
func (ctrl *OrderController) Cancel(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req cancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	order, err := ctrl.orderService.CancelOrder(c.Request.Context(), id, req.Reason)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}

// PickUp godoc
// @Summary      Tandai sudah diambil
// @Description  Khusus kasir: pesanan Selesai sudah diserahkan ke pelanggan, lalu hilang dari daftar "Siap diambil". Status tetap Selesai.
// @Tags         order
// @Produce      json
// @Param        id path int true "ID pesanan"
// @Success      200 {object} models.Order
// @Failure      404 {object} map[string]string "Pesanan tidak ditemukan"
// @Failure      409 {object} map[string]string "Pesanan belum selesai"
// @Router       /orders/{id}/pickup [post]
func (ctrl *OrderController) PickUp(c *gin.Context) { ctrl.setPickedUp(c, true) }

// UndoPickUp godoc
// @Summary      Batalkan tanda sudah diambil
// @Description  Khusus kasir: pesanan kembali ke daftar "Siap diambil" (mis. salah tekan).
// @Tags         order
// @Produce      json
// @Param        id path int true "ID pesanan"
// @Success      200 {object} models.Order
// @Router       /orders/{id}/pickup [delete]
func (ctrl *OrderController) UndoPickUp(c *gin.Context) { ctrl.setPickedUp(c, false) }

func (ctrl *OrderController) setPickedUp(c *gin.Context, picked bool) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	order, err := ctrl.orderService.MarkPickedUp(c.Request.Context(), id, picked)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}

func writeOrderError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrOrderNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})

	case errors.Is(err, repository.ErrGrabCodeTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "Kode Pesanan Grab ini sudah pernah dicatat"})
	case errors.Is(err, service.ErrNotEditable):
		c.JSON(http.StatusConflict, gin.H{"error": sentence(err)})
	case errors.Is(err, repository.ErrStatusChanged):
		c.JSON(http.StatusConflict, gin.H{"error": "Status pesanan sudah berubah. Daftar akan dimuat ulang."})
	case errors.Is(err, repository.ErrOrderNotDone):
		c.JSON(http.StatusConflict, gin.H{"error": "Pesanan belum selesai dimasak, jadi belum bisa ditandai sudah diambil"})
	case errors.Is(err, repository.ErrUndoExpired):
		c.JSON(http.StatusConflict, gin.H{"error": "Sudah lewat 60 detik, langkah tidak bisa dibatalkan lagi"})

	case errors.Is(err, service.ErrInvalidStatus),
		errors.Is(err, service.ErrInvalidSource),
		errors.Is(err, service.ErrInvalidDateFilter),
		errors.Is(err, service.ErrCustomerRequired),
		errors.Is(err, service.ErrTableRequired),
		errors.Is(err, service.ErrTableInvalid),
		errors.Is(err, service.ErrInvalidPayment),
		errors.Is(err, service.ErrIllegalTransition),
		errors.Is(err, service.ErrMenuNotExist),
		errors.Is(err, service.ErrMenuInactive),
		errors.Is(err, service.ErrVariantRequired),
		errors.Is(err, service.ErrRiceNotOptional),
		errors.Is(err, service.ErrVariantNotExist),
		errors.Is(err, service.ErrInsufficientPaid),
		errors.Is(err, service.ErrEmptyItems),
		errors.Is(err, service.ErrInvalidQuantity),
		errors.Is(err, service.ErrGrabCodeRequired),
		errors.Is(err, service.ErrGrabCodeInvalid),
		errors.Is(err, service.ErrInvalidTotal),
		errors.Is(err, service.ErrCancelReason),
		errors.Is(err, service.ErrCancelReasonLong),
		errors.Is(err, service.ErrCustomerTooLong):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": sentence(err)})

	default:
		serverError(c, err)
	}
}
