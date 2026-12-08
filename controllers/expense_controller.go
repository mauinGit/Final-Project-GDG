package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"FinalProjectBE/middleware"
	"FinalProjectBE/models"
	"FinalProjectBE/repository"
	"FinalProjectBE/service"
)

type ExpenseController struct {
	svc *service.ExpenseService
}

func NewExpenseController(svc *service.ExpenseService) *ExpenseController {
	return &ExpenseController{svc: svc}
}

type expenseRequest struct {
	// Date: YYYY-MM-DD, kosong berarti hari ini.
	Date string `json:"expense_date"`
	// Category: bahan_baku, operasional, atau lainnya.
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
	Amount      int    `json:"amount"`
}

func (r expenseRequest) input() service.ExpenseInput {
	return service.ExpenseInput{Date: r.Date, Category: r.Category, Description: r.Description, Amount: r.Amount}
}

// List godoc
// @Summary      Daftar pengeluaran
// @Description  Satu hari (date), satu bulan (month), atau rentang (from & to). Tanpa parameter: hari ini.
// @Tags         expense
// @Produce      json
// @Param        date  query string false "YYYY-MM-DD"
// @Param        month query string false "YYYY-MM"
// @Param        from  query string false "Awal rentang YYYY-MM-DD"
// @Param        to    query string false "Akhir rentang YYYY-MM-DD"
// @Success      200 {array} models.Expense
// @Router       /expenses [get]
func (ctrl *ExpenseController) List(c *gin.Context) {
	var (
		list []models.Expense
		err  error
	)
	if c.Query("from") != "" || c.Query("to") != "" {
		list, err = ctrl.svc.ListRange(c.Request.Context(), c.Query("from"), c.Query("to"))
	} else {
		list, err = ctrl.svc.List(c.Request.Context(), c.Query("date"), c.Query("month"))
	}
	if err != nil {
		writeExpenseError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Create godoc
// @Summary      Catat pengeluaran
// @Tags         expense
// @Accept       json
// @Produce      json
// @Param        request body expenseRequest true "Pengeluaran"
// @Success      201 {object} models.Expense
// @Failure      422 {object} map[string]string "Isian tidak valid"
// @Router       /expenses [post]
func (ctrl *ExpenseController) Create(c *gin.Context) {
	var req expenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	e, err := ctrl.svc.Create(c.Request.Context(), req.input(), c.GetInt64(middleware.ContextUserID))
	if err != nil {
		writeExpenseError(c, err)
		return
	}
	c.JSON(http.StatusCreated, e)
}

// Update godoc
// @Summary      Ubah pengeluaran
// @Tags         expense
// @Accept       json
// @Produce      json
// @Param        id path int true "ID pengeluaran"
// @Param        request body expenseRequest true "Pengeluaran"
// @Success      200 {object} models.Expense
// @Failure      404 {object} map[string]string "Tidak ditemukan"
// @Router       /expenses/{id} [patch]
func (ctrl *ExpenseController) Update(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var req expenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badInput(c)
		return
	}
	e, err := ctrl.svc.Update(c.Request.Context(), id, req.input())
	if err != nil {
		writeExpenseError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

// Delete godoc
// @Summary      Hapus pengeluaran
// @Tags         expense
// @Param        id path int true "ID pengeluaran"
// @Success      204
// @Failure      404 {object} map[string]string "Tidak ditemukan"
// @Router       /expenses/{id} [delete]
func (ctrl *ExpenseController) Delete(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	if err := ctrl.svc.Delete(c.Request.Context(), id); err != nil {
		writeExpenseError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeExpenseError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrExpenseNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengeluaran tidak ditemukan"})
	case errors.Is(err, service.ErrExpenseDate),
		errors.Is(err, service.ErrExpenseFuture),
		errors.Is(err, service.ErrExpenseCategory),
		errors.Is(err, service.ErrExpenseDescription),
		errors.Is(err, service.ErrExpenseAmount),
		errors.Is(err, service.ErrInvalidDate),
		errors.Is(err, service.ErrDateInFuture),
		errors.Is(err, service.ErrInvalidMonth),
		errors.Is(err, service.ErrMonthInFuture),
		errors.Is(err, service.ErrRangeOrder),
		errors.Is(err, service.ErrRangeTooLong):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": sentence(err)})
	default:
		serverError(c, err)
	}
}
