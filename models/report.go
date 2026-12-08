package models

import "time"

// Kategori pengeluaran (FR-51).
const (
	ExpenseBahanBaku   = "bahan_baku"
	ExpenseOperasional = "operasional"
	ExpenseLainnya     = "lainnya"
)

// ExpenseCategories berurutan seperti yang ditampilkan di UI.
var ExpenseCategories = []string{ExpenseBahanBaku, ExpenseOperasional, ExpenseLainnya}

// ExpenseCategoryLabel adalah label bahasa Indonesia untuk tiap kategori.
var ExpenseCategoryLabel = map[string]string{
	ExpenseBahanBaku:   "Bahan Baku",
	ExpenseOperasional: "Operasional",
	ExpenseLainnya:     "Lainnya",
}

type Expense struct {
	ID          int64     `json:"id"`
	ExpenseDate string    `json:"expense_date"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Amount      int       `json:"amount"`
	UserID      *int64    `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TopItem struct {
	MenuItemID   int64  `json:"menu_item_id"`
	MenuName     string `json:"menu_name"`
	VariantName  string `json:"variant_name"`
	QuantitySold int    `json:"quantity_sold"`
	Revenue      int    `json:"revenue"`
}

// DaySummary adalah rekap satu hari (atau total satu periode).
// Pesanan batal tidak dihitung sama sekali (FR-50).
type DaySummary struct {
	Date         string `json:"date"`
	Orders       int    `json:"total_orders"`
	OrdersDineIn int    `json:"orders_dine_in"`
	OrdersGrab   int    `json:"orders_grab"`
	Income       int    `json:"income"`
	IncomeDineIn int    `json:"income_dine_in"`
	IncomeGrab   int    `json:"income_grab"`
	// Pemasukan per metode pembayaran. Data lama "non_cash" tidak masuk ke salah satunya.
	IncomeCash int `json:"income_cash"`
	IncomeQRIS int `json:"income_qris"`
	Expenses   int `json:"expenses"`
	Profit     int `json:"profit"`
}

// Add menjumlahkan rekap hari lain ke total.
func (s *DaySummary) Add(o DaySummary) {
	s.Orders += o.Orders
	s.OrdersDineIn += o.OrdersDineIn
	s.OrdersGrab += o.OrdersGrab
	s.Income += o.Income
	s.IncomeDineIn += o.IncomeDineIn
	s.IncomeGrab += o.IncomeGrab
	s.IncomeCash += o.IncomeCash
	s.IncomeQRIS += o.IncomeQRIS
	s.Expenses += o.Expenses
	s.Profit += o.Profit
}

// DailyReport adalah rekap harian (FR-52, FR-54).
type DailyReport struct {
	DaySummary
	CancelledOrders    int            `json:"cancelled_orders"`
	ExpensesByCategory map[string]int `json:"expenses_by_category"`
	TopItems           []TopItem      `json:"top_items"`
}

// RangeReport adalah rekap rentang tanggal untuk halaman Laporan.
type RangeReport struct {
	From               string         `json:"from"`
	To                 string         `json:"to"`
	Days               []DaySummary   `json:"days"`
	Total              DaySummary     `json:"total"`
	CancelledOrders    int            `json:"cancelled_orders"`
	ExpensesByCategory map[string]int `json:"expenses_by_category"`
	TopItems           []TopItem      `json:"top_items"`
}

// MonthlyReport adalah rekap bulanan per hari beserta totalnya (FR-53).
type MonthlyReport struct {
	Month              string         `json:"month"`
	Days               []DaySummary   `json:"days"`
	Total              DaySummary     `json:"total"`
	CancelledOrders    int            `json:"cancelled_orders"`
	ExpensesByCategory map[string]int `json:"expenses_by_category"`
	TopItems           []TopItem      `json:"top_items"`
}
