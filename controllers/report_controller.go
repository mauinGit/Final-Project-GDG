package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"FinalProjectBE/service"
)

type ReportController struct {
	svc *service.ReportService
}

func NewReportController(svc *service.ReportService) *ReportController {
	return &ReportController{svc: svc}
}

// Daily godoc
// @Summary      Rekap harian
// @Description  Pemasukan (dipisah Di Tempat dan Grab), pengeluaran, laba/rugi, jumlah pesanan, dan menu terlaris untuk satu tanggal (WIB). Pesanan batal tidak dihitung.
// @Tags         report
// @Produce      json
// @Param        date  query string false "Tanggal, format YYYY-MM-DD. Kosong berarti hari ini"
// @Param        limit query int    false "Jumlah menu terlaris" default(5)
// @Success      200 {object} models.DailyReport
// @Failure      422 {object} map[string]string "Tanggal salah atau di masa depan"
// @Router       /reports/daily [get]
func (ctrl *ReportController) Daily(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	report, err := ctrl.svc.DailyReport(c.Request.Context(), c.Query("date"), limit)
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

// Monthly godoc
// @Summary      Rekap bulanan
// @Description  Ringkasan per hari dalam satu bulan beserta totalnya, pengeluaran per kategori, dan menu terlaris bulan itu.
// @Tags         report
// @Produce      json
// @Param        month query string false "Bulan, format YYYY-MM. Kosong berarti bulan ini"
// @Success      200 {object} models.MonthlyReport
// @Failure      422 {object} map[string]string "Bulan salah atau di masa depan"
// @Router       /reports/monthly [get]
func (ctrl *ReportController) Monthly(c *gin.Context) {
	report, err := ctrl.svc.MonthlyReport(c.Request.Context(), c.Query("month"))
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

// DailyCSV godoc
// @Summary      Unduh rekap harian (CSV)
// @Description  Berkas CSV (pemisah titik koma) berisi ringkasan, daftar pesanan, dan daftar pengeluaran.
// @Tags         report
// @Produce      text/csv
// @Param        date query string false "Tanggal, format YYYY-MM-DD"
// @Success      200 {file} file
// @Router       /reports/daily/export [get]
func (ctrl *ReportController) DailyCSV(c *gin.Context) {
	name, data, err := ctrl.svc.DailyCSV(c.Request.Context(), c.Query("date"))
	sendCSV(c, name, data, err)
}

// MonthlyCSV godoc
// @Summary      Unduh rekap bulanan (CSV)
// @Tags         report
// @Produce      text/csv
// @Param        month query string false "Bulan, format YYYY-MM"
// @Success      200 {file} file
// @Router       /reports/monthly/export [get]
func (ctrl *ReportController) MonthlyCSV(c *gin.Context) {
	name, data, err := ctrl.svc.MonthlyCSV(c.Request.Context(), c.Query("month"))
	sendCSV(c, name, data, err)
}

// Range godoc
// @Summary      Laporan rentang tanggal
// @Description  Total pemasukan per metode pembayaran (Tunai, QRIS, Grab), pengeluaran, laba/rugi, rekap per hari, dan menu terlaris. Pesanan batal tidak dihitung.
// @Tags         report
// @Produce      json
// @Param        from query string false "Tanggal awal YYYY-MM-DD. Kosong berarti hari ini"
// @Param        to   query string false "Tanggal akhir YYYY-MM-DD. Kosong berarti sama dengan from"
// @Success      200 {object} models.RangeReport
// @Failure      422 {object} map[string]string "Tanggal salah, terbalik, atau di masa depan"
// @Router       /reports/range [get]
func (ctrl *ReportController) Range(c *gin.Context) {
	report, err := ctrl.svc.RangeReport(c.Request.Context(), c.Query("from"), c.Query("to"))
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

// RangeCSV godoc
// @Summary      Unduh laporan rentang tanggal (CSV)
// @Tags         report
// @Produce      text/csv
// @Param        from query string false "Tanggal awal YYYY-MM-DD"
// @Param        to   query string false "Tanggal akhir YYYY-MM-DD"
// @Success      200 {file} file
// @Router       /reports/range/export [get]
func (ctrl *ReportController) RangeCSV(c *gin.Context) {
	name, data, err := ctrl.svc.RangeCSV(c.Request.Context(), c.Query("from"), c.Query("to"))
	sendCSV(c, name, data, err)
}

func sendCSV(c *gin.Context, name string, data []byte, err error) {
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}

func writeReportError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidDate),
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
