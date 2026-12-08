package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
)

type mockReportStore struct {
	from, to time.Time
	days     []models.DaySummary
}

func (m *mockReportStore) Days(ctx context.Context, from, to time.Time) ([]models.DaySummary, error) {
	m.from, m.to = from, to
	if m.days != nil {
		return m.days, nil
	}
	out := []models.DaySummary{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		out = append(out, models.DaySummary{Date: d.Format(dateLayout)})
	}
	return out, nil
}
func (m *mockReportStore) CancelledCount(ctx context.Context, from, to time.Time) (int, error) {
	return 1, nil
}
func (m *mockReportStore) ExpensesByCategory(ctx context.Context, from, to time.Time) (map[string]int, error) {
	return map[string]int{models.ExpenseBahanBaku: 200000}, nil
}
func (m *mockReportStore) TopItems(ctx context.Context, from, to time.Time, limit int) ([]models.TopItem, error) {
	return []models.TopItem{}, nil
}

type mockOrderLister struct{ orders []models.Order }

func (m *mockOrderLister) FindAll(ctx context.Context, f repository.OrderFilter) ([]models.Order, int, error) {
	return m.orders, len(m.orders), nil
}

type mockExpenseStore struct {
	list    []models.Expense
	created *models.Expense
	from    time.Time
	to      time.Time
}

func (m *mockExpenseStore) List(ctx context.Context, from, to time.Time) ([]models.Expense, error) {
	m.from, m.to = from, to
	return m.list, nil
}
func (m *mockExpenseStore) Create(ctx context.Context, e *models.Expense) (*models.Expense, error) {
	m.created = e
	return e, nil
}
func (m *mockExpenseStore) Update(ctx context.Context, e *models.Expense) (*models.Expense, error) {
	return e, nil
}
func (m *mockExpenseStore) Delete(ctx context.Context, id int64) error { return nil }

func init() {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	time.Local = loc
}

func TestDailyReport_TanggalDanBatas(t *testing.T) {
	store := &mockReportStore{}
	svc := NewReportService(store, &mockOrderLister{}, &mockExpenseStore{})
	ctx := context.Background()

	rep, err := svc.DailyReport(ctx, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Date != time.Now().Format(dateLayout) || rep.CancelledOrders != 1 {
		t.Errorf("tanggal default harus hari ini (WIB): %+v", rep)
	}
	if _, err := svc.DailyReport(ctx, "07-12-2026", 0); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("format salah: %v", err)
	}
	tomorrow := time.Now().AddDate(0, 0, 1).Format(dateLayout)
	if _, err := svc.DailyReport(ctx, tomorrow, 0); !errors.Is(err, ErrDateInFuture) {
		t.Errorf("tanggal besok harus ditolak: %v", err)
	}
}

func TestMonthlyReport_TotalDanRentang(t *testing.T) {
	store := &mockReportStore{days: []models.DaySummary{
		{Date: "2026-11-01", Orders: 2, Income: 30000, IncomeDineIn: 30000, Expenses: 10000, Profit: 20000},
		{Date: "2026-11-02", Orders: 1, Income: 18000, IncomeGrab: 18000, OrdersGrab: 1, Expenses: 50000, Profit: -32000},
	}}
	svc := NewReportService(store, &mockOrderLister{}, &mockExpenseStore{})

	rep, err := svc.MonthlyReport(context.Background(), "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	if store.from.Format(dateLayout) != "2026-11-01" || store.to.Format(dateLayout) != "2026-11-30" {
		t.Errorf("rentang bulan salah: %v – %v", store.from, store.to)
	}
	tot := rep.Total
	if tot.Orders != 3 || tot.Income != 48000 || tot.IncomeGrab != 18000 || tot.Expenses != 60000 || tot.Profit != -12000 {
		t.Errorf("total bulan salah: %+v", tot)
	}

	if _, err := svc.MonthlyReport(context.Background(), "2026/11"); !errors.Is(err, ErrInvalidMonth) {
		t.Errorf("format bulan salah: %v", err)
	}
	next := time.Now().AddDate(0, 2, 0).Format(monthLayout)
	if _, err := svc.MonthlyReport(context.Background(), next); !errors.Is(err, ErrMonthInFuture) {
		t.Errorf("bulan depan harus ditolak: %v", err)
	}
}

func TestMonthlyReport_BulanBerjalanSampaiHariIni(t *testing.T) {
	store := &mockReportStore{}
	svc := NewReportService(store, &mockOrderLister{}, &mockExpenseStore{})
	if _, err := svc.MonthlyReport(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if store.to.Format(dateLayout) != time.Now().Format(dateLayout) || store.from.Day() != 1 {
		t.Errorf("bulan berjalan harus 1..hari ini: %v – %v", store.from, store.to)
	}
}

func TestCSV_BisaDibacaExcel(t *testing.T) {
	now := time.Now()
	svc := NewReportService(&mockReportStore{}, &mockOrderLister{orders: []models.Order{
		{QueueNumber: 2, Source: models.SourceGrab, GrabOrderID: "GF-1", Status: models.StatusDone, Total: 18000, CreatedAt: now,
			Items: []models.OrderItem{{Quantity: 1, MenuName: "Ayam Spicy", VariantName: "Level 2", Note: "tanpa sayur"}}},
	}}, &mockExpenseStore{list: []models.Expense{{Category: models.ExpenseBahanBaku, Description: "Ayam; 5 kg", Amount: 175000}}})

	name, data, err := svc.DailyCSV(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, "rekap-harian-") || !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		t.Errorf("nama berkas atau BOM salah: %s", name)
	}
	text := string(data)
	for _, want := range []string{"#002;", "Grab;GF-1", "1x Ayam Spicy (Level 2) [tanpa sayur]", `"Ayam; 5 kg"`, "Bahan Baku"} {
		if !strings.Contains(text, want) {
			t.Errorf("CSV harus memuat %q:\n%s", want, text)
		}
	}

	_, mdata, err := svc.MonthlyCSV(context.Background(), "2026-11")
	if err != nil || !strings.Contains(string(mdata), "TOTAL;") {
		t.Errorf("CSV bulanan harus punya baris TOTAL: %v", err)
	}
}

func TestExpenseService_Validasi(t *testing.T) {
	store := &mockExpenseStore{}
	svc := NewExpenseService(store)
	ctx := context.Background()
	ok := ExpenseInput{Category: models.ExpenseBahanBaku, Description: "  Beli ayam  ", Amount: 200000}

	e, err := svc.Create(ctx, ok, 3)
	if err != nil {
		t.Fatal(err)
	}
	if e.ExpenseDate != time.Now().Format(dateLayout) || e.Description != "Beli ayam" || *e.UserID != 3 {
		t.Errorf("default tanggal hari ini & keterangan dirapikan: %+v", e)
	}

	bad := []struct {
		name string
		mut  func(*ExpenseInput)
		want error
	}{
		{"kategori", func(i *ExpenseInput) { i.Category = "gaji" }, ErrExpenseCategory},
		{"keterangan kosong", func(i *ExpenseInput) { i.Description = " " }, ErrExpenseDescription},
		{"nominal nol", func(i *ExpenseInput) { i.Amount = 0 }, ErrExpenseAmount},
		{"tanggal salah", func(i *ExpenseInput) { i.Date = "kemarin" }, ErrExpenseDate},
		{"tanggal besok", func(i *ExpenseInput) { i.Date = time.Now().AddDate(0, 0, 1).Format(dateLayout) }, ErrExpenseFuture},
	}
	for _, tc := range bad {
		in := ok
		tc.mut(&in)
		if _, err := svc.Create(ctx, in, 0); !errors.Is(err, tc.want) {
			t.Errorf("%s: mau %v, dapat %v", tc.name, tc.want, err)
		}
	}
}

func TestExpenseService_ListHarianAtauBulanan(t *testing.T) {
	store := &mockExpenseStore{}
	svc := NewExpenseService(store)
	svc.List(context.Background(), "2026-11-05", "")
	if store.from != store.to || store.from.Day() != 5 {
		t.Errorf("satu hari: %v – %v", store.from, store.to)
	}
	svc.List(context.Background(), "", "2026-11")
	if store.from.Day() != 1 || store.to.Day() != 30 {
		t.Errorf("satu bulan: %v – %v", store.from, store.to)
	}
}
