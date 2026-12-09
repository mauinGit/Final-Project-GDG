package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"time"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
)

var (
	ErrInvalidDate   = errors.New("format tanggal harus YYYY-MM-DD")
	ErrDateInFuture  = errors.New("tanggal laporan tidak boleh di masa depan")
	ErrInvalidMonth  = errors.New("format bulan harus YYYY-MM")
	ErrMonthInFuture = errors.New("bulan laporan tidak boleh di masa depan")
)

const (
	dateLayout           = "2006-01-02"
	monthLayout          = "2006-01"
	defaultTopItemsLimit = 5
)

type ReportStore interface {
	Days(ctx context.Context, from, to time.Time) ([]models.DaySummary, error)
	CancelledCount(ctx context.Context, from, to time.Time) (int, error)
	ExpensesByCategory(ctx context.Context, from, to time.Time) (map[string]int, error)
	TopItems(ctx context.Context, from, to time.Time, limit int) ([]models.TopItem, error)
}

// OrderLister dan ExpenseLister dipakai untuk menyusun rincian ekspor CSV.
type OrderLister interface {
	FindAll(ctx context.Context, f repository.OrderFilter) ([]models.Order, int, error)
}

type ExpenseLister interface {
	List(ctx context.Context, from, to time.Time) ([]models.Expense, error)
}

type ReportService struct {
	repo     ReportStore
	orders   OrderLister
	expenses ExpenseLister
}

func NewReportService(repo ReportStore, orders OrderLister, expenses ExpenseLister) *ReportService {
	return &ReportService{repo: repo, orders: orders, expenses: expenses}
}

// DailyReport menyusun rekap satu tanggal (kosong = hari ini, WIB).
func (s *ReportService) DailyReport(ctx context.Context, dateStr string, limit int) (*models.DailyReport, error) {
	date, err := parseReportDate(dateStr)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 20 {
		limit = defaultTopItemsLimit
	}

	days, err := s.repo.Days(ctx, date, date)
	if err != nil {
		return nil, err
	}
	rep := &models.DailyReport{DaySummary: models.DaySummary{Date: date.Format(dateLayout)}}
	if len(days) == 1 {
		rep.DaySummary = days[0]
	}
	if rep.CancelledOrders, err = s.repo.CancelledCount(ctx, date, date); err != nil {
		return nil, err
	}
	if rep.ExpensesByCategory, err = s.repo.ExpensesByCategory(ctx, date, date); err != nil {
		return nil, err
	}
	if rep.TopItems, err = s.repo.TopItems(ctx, date, date, limit); err != nil {
		return nil, err
	}
	return rep, nil
}

// MonthlyReport menyusun rekap per hari dalam satu bulan beserta totalnya.
// Untuk bulan berjalan, hari-hari setelah hari ini tidak ditampilkan.
func (s *ReportService) MonthlyReport(ctx context.Context, month string) (*models.MonthlyReport, error) {
	from, to, err := parseMonth(month)
	if err != nil {
		return nil, err
	}

	days, err := s.repo.Days(ctx, from, to)
	if err != nil {
		return nil, err
	}
	rep := &models.MonthlyReport{Month: from.Format(monthLayout), Days: days, Total: models.DaySummary{Date: from.Format(monthLayout)}}
	for _, d := range days {
		rep.Total.Add(d)
	}
	if rep.CancelledOrders, err = s.repo.CancelledCount(ctx, from, to); err != nil {
		return nil, err
	}
	if rep.ExpensesByCategory, err = s.repo.ExpensesByCategory(ctx, from, to); err != nil {
		return nil, err
	}
	if rep.TopItems, err = s.repo.TopItems(ctx, from, to, 10); err != nil {
		return nil, err
	}
	return rep, nil
}

/* ---------------- ekspor CSV (FR-56) ---------------- */

// Pemisah titik koma + BOM UTF-8 agar langsung rapi saat dibuka di Excel berbahasa Indonesia.
func newCSV() (*bytes.Buffer, *csv.Writer) {
	buf := &bytes.Buffer{}
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(buf)
	w.Comma = ';'
	return buf, w
}

var statusLabel = map[string]string{
	models.StatusPending: "Menunggu", models.StatusCooking: "Sedang Dimasak",
	models.StatusDone: "Selesai", models.StatusCancelled: "Dibatalkan",
}

var sourceLabel = map[string]string{models.SourceDineIn: "Makan di Tempat", models.SourceTakeaway: "Bawa Pulang", models.SourceGrab: "Grab"}

// DailyCSV berisi ringkasan, daftar pesanan, dan daftar pengeluaran satu hari.
func (s *ReportService) DailyCSV(ctx context.Context, dateStr string) (string, []byte, error) {
	rep, err := s.DailyReport(ctx, dateStr, 10)
	if err != nil {
		return "", nil, err
	}
	date, _ := time.ParseInLocation(dateLayout, rep.Date, time.Local)

	orders, _, err := s.orders.FindAll(ctx, repository.OrderFilter{Date: rep.Date, Page: 1, Limit: 100000})
	if err != nil {
		return "", nil, err
	}
	expenses, err := s.expenses.List(ctx, date, date)
	if err != nil {
		return "", nil, err
	}

	buf, w := newCSV()
	w.Write([]string{"Rekap Harian Kedai Mang Robin", rep.Date})
	w.Write(nil)
	writeSummary(w, rep.DaySummary, rep.CancelledOrders)
	w.Write(nil)

	w.Write([]string{"PESANAN"})
	w.Write([]string{"No", "Jam", "Sumber", "Kode Grab", "Pelanggan", "Status", "Alasan Batal", "Item", "Total"})
	for i := len(orders) - 1; i >= 0; i-- { // urut dari yang paling awal
		o := orders[i]
		at := o.CreatedAt
		if o.ConfirmedAt != nil {
			at = *o.ConfirmedAt
		}
		w.Write([]string{
			fmt.Sprintf("#%03d", o.QueueNumber), at.In(time.Local).Format("15:04"), sourceLabel[o.Source],
			o.GrabOrderID, o.CustomerName, statusLabel[o.Status], o.CancelReason, itemsText(o.Items), strconv.Itoa(o.Total),
		})
	}
	w.Write(nil)

	w.Write([]string{"PENGELUARAN"})
	w.Write([]string{"Kategori", "Keterangan", "Nominal"})
	for _, e := range expenses {
		w.Write([]string{models.ExpenseCategoryLabel[e.Category], e.Description, strconv.Itoa(e.Amount)})
	}
	w.Flush()
	return "rekap-harian-" + rep.Date + ".csv", buf.Bytes(), w.Error()
}

// MonthlyCSV berisi rekap per hari dalam satu bulan beserta totalnya.
func (s *ReportService) MonthlyCSV(ctx context.Context, month string) (string, []byte, error) {
	rep, err := s.MonthlyReport(ctx, month)
	if err != nil {
		return "", nil, err
	}
	buf, w := newCSV()
	w.Write([]string{"Rekap Bulanan Kedai Mang Robin", rep.Month})
	w.Write(nil)
	w.Write([]string{"Tanggal", "Jumlah Pesanan", "Pemasukan Di Tempat", "Pemasukan Grab", "Total Pemasukan", "Pengeluaran", "Laba/Rugi"})
	row := func(label string, d models.DaySummary) []string {
		return []string{label, strconv.Itoa(d.Orders), strconv.Itoa(d.IncomeDineIn), strconv.Itoa(d.IncomeGrab),
			strconv.Itoa(d.Income), strconv.Itoa(d.Expenses), strconv.Itoa(d.Profit)}
	}
	for _, d := range rep.Days {
		w.Write(row(d.Date, d))
	}
	w.Write(row("TOTAL", rep.Total))
	w.Write(nil)
	w.Write([]string{"Pesanan dibatalkan (tidak dihitung)", strconv.Itoa(rep.CancelledOrders)})
	w.Flush()
	return "rekap-bulanan-" + rep.Month + ".csv", buf.Bytes(), w.Error()
}

func writeSummary(w *csv.Writer, d models.DaySummary, cancelled int) {
	for _, r := range [][]string{
		{"Jumlah pesanan", strconv.Itoa(d.Orders)},
		{"Pesanan dibatalkan (tidak dihitung)", strconv.Itoa(cancelled)},
		{"Pemasukan Di Tempat", strconv.Itoa(d.IncomeDineIn)},
		{"Pemasukan Grab", strconv.Itoa(d.IncomeGrab)},
		{"Total pemasukan", strconv.Itoa(d.Income)},
		{"Total pengeluaran", strconv.Itoa(d.Expenses)},
		{"Laba/Rugi", strconv.Itoa(d.Profit)},
	} {
		w.Write(r)
	}
}

func itemsText(items []models.OrderItem) string {
	out := ""
	for i, it := range items {
		if i > 0 {
			out += ", "
		}
		out += fmt.Sprintf("%dx %s", it.Quantity, it.MenuName)
		if it.VariantName != "" {
			out += " (" + it.VariantName + ")"
		}
		if it.WithoutRice {
			out += " tanpa nasi"
		}
		if it.Note != "" {
			out += " [" + it.Note + "]"
		}
	}
	return out
}

/* ---------------- tanggal ---------------- */

func startOfDay(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// parseReportDate membaca YYYY-MM-DD dalam zona WIB. Kosong berarti hari ini.
func parseReportDate(dateStr string) (time.Time, error) {
	today := startOfDay(time.Now())
	if dateStr == "" {
		return today, nil
	}
	date, err := time.ParseInLocation(dateLayout, dateStr, time.Local)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	if date.After(today) {
		return time.Time{}, ErrDateInFuture
	}
	return date, nil
}

// parseMonth membaca YYYY-MM. Kosong berarti bulan ini. Mengembalikan hari pertama dan
// hari terakhir yang dihitung (hari ini, bila bulan berjalan).
func parseMonth(month string) (time.Time, time.Time, error) {
	today := startOfDay(time.Now())
	var first time.Time
	if month == "" {
		first = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)
	} else {
		m, err := time.ParseInLocation(monthLayout, month, time.Local)
		if err != nil {
			return time.Time{}, time.Time{}, ErrInvalidMonth
		}
		first = m
	}
	if first.After(today) {
		return time.Time{}, time.Time{}, ErrMonthInFuture
	}
	last := first.AddDate(0, 1, -1)
	if last.After(today) {
		last = today
	}
	return first, last, nil
}
