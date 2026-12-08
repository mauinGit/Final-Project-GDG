//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"FinalProjectBE/models"
)

func hariIni() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.Local)
}

func catatPengeluaran(t *testing.T, repo *ExpenseRepository, date time.Time, cat string, amount int) {
	t.Helper()
	if _, err := repo.Create(context.Background(), &models.Expense{
		ExpenseDate: date.Format("2006-01-02"), Category: cat, Description: "uji", Amount: amount,
	}); err != nil {
		t.Fatalf("gagal mencatat pengeluaran: %v", err)
	}
}

// Skenario UAT 5 & 6: laba/rugi = pemasukan − pengeluaran; pesanan batal tidak dihitung.
func TestReportRepository_RekapHarian(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	expRepo := NewExpenseRepository(pool)
	reportRepo := NewReportRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Ayam", 15000)

	mustCreate(t, orderRepo, orderContoh(menu, 2))           // 30.000 di tempat
	mustCreate(t, orderRepo, orderContoh(menu, 1))           // 15.000 di tempat
	g := orderGrab(menu, "GF-1")                             //
	g.Total = 18000                                          // total disesuaikan dengan Grab
	mustCreate(t, orderRepo, g)                              //
	batal := mustCreate(t, orderRepo, orderContoh(menu, 10)) // 150.000 lalu dibatalkan
	orderRepo.Transition(ctx, batal.ID, models.StatusPending, models.StatusCancelled, "salah input")

	catatPengeluaran(t, expRepo, hariIni(), models.ExpenseBahanBaku, 200000)
	catatPengeluaran(t, expRepo, hariIni(), models.ExpenseOperasional, 5000)
	catatPengeluaran(t, expRepo, hariIni().AddDate(0, 0, -1), models.ExpenseLainnya, 999) // kemarin

	days, err := reportRepo.Days(ctx, hariIni(), hariIni())
	if err != nil {
		t.Fatal(err)
	}
	d := days[0]
	if d.Orders != 3 || d.OrdersDineIn != 2 || d.OrdersGrab != 1 {
		t.Errorf("jumlah pesanan salah: %+v", d)
	}
	if d.IncomeDineIn != 45000 || d.IncomeGrab != 18000 || d.Income != 63000 {
		t.Errorf("pemasukan salah: %+v", d)
	}
	if d.Expenses != 205000 || d.Profit != 63000-205000 {
		t.Errorf("pengeluaran/laba salah: %+v", d)
	}

	cancelled, _ := reportRepo.CancelledCount(ctx, hariIni(), hariIni())
	if cancelled != 1 {
		t.Errorf("pesanan batal harus 1, dapat %d", cancelled)
	}
	byCat, _ := reportRepo.ExpensesByCategory(ctx, hariIni(), hariIni())
	if byCat[models.ExpenseBahanBaku] != 200000 || byCat[models.ExpenseOperasional] != 5000 || byCat[models.ExpenseLainnya] != 0 {
		t.Errorf("pengeluaran per kategori salah: %v", byCat)
	}
}

// FR-53: setiap tanggal muncul, termasuk yang kosong; total = jumlah per hari.
func TestReportRepository_RekapBulananSemuaHari(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	expRepo := NewExpenseRepository(pool)
	reportRepo := NewReportRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Teh", 4000)

	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local)

	o := mustCreate(t, orderRepo, orderContoh(menu, 5)) // 20.000
	pool.Exec(ctx, `UPDATE orders SET order_date = '2026-11-10' WHERE id = $1`, o.ID)
	catatPengeluaran(t, expRepo, time.Date(2026, 11, 12, 0, 0, 0, 0, time.Local), models.ExpenseBahanBaku, 7000)

	days, err := reportRepo.Days(ctx, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 30 || days[0].Date != "2026-11-01" || days[29].Date != "2026-11-30" {
		t.Fatalf("harus 30 hari berurutan, dapat %d", len(days))
	}
	if days[9].Income != 20000 || days[11].Expenses != 7000 || days[11].Profit != -7000 || days[0].Orders != 0 {
		t.Errorf("isi per hari salah: %+v %+v", days[9], days[11])
	}
}

func TestReportRepository_MenuTerlarisPerVarian(t *testing.T) {
	pool := setupTestDB(t)
	menuRepo := NewMenuRepository(pool)
	orderRepo := NewOrderRepository(pool)
	reportRepo := NewReportRepository(pool)
	ctx := context.Background()

	nasi := buatMenuUntukOrder(t, menuRepo, "Nasi", 10000)
	teh := buatMenuUntukOrder(t, menuRepo, "Teh", 4000)

	mustCreate(t, orderRepo, orderContoh(nasi, 3))
	mustCreate(t, orderRepo, orderContoh(teh, 7))
	batal := mustCreate(t, orderRepo, orderContoh(nasi, 50))
	orderRepo.Transition(ctx, batal.ID, models.StatusPending, models.StatusCancelled, "x")

	top, err := reportRepo.TopItems(ctx, hariIni(), hariIni(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 || top[0].MenuName != "Teh" || top[0].QuantitySold != 7 || top[1].QuantitySold != 3 {
		t.Errorf("urutan/jumlah terlaris salah (pesanan batal harus diabaikan): %+v", top)
	}
}

func TestExpenseRepository_CRUD(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewExpenseRepository(pool)
	ctx := context.Background()
	user := seedUser(t, pool, "kasir", "kasir")

	e, err := repo.Create(ctx, &models.Expense{ExpenseDate: "2026-12-01", Category: models.ExpenseBahanBaku, Description: "Ayam 5 kg", Amount: 175000, UserID: &user})
	if err != nil {
		t.Fatal(err)
	}
	e.Amount = 180000
	e.Category = models.ExpenseOperasional
	if _, err := repo.Update(ctx, e); err != nil {
		t.Fatal(err)
	}
	list, _ := repo.List(ctx, time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local), time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	if len(list) != 1 || list[0].Amount != 180000 || list[0].Category != models.ExpenseOperasional {
		t.Fatalf("ubah tidak tersimpan: %+v", list)
	}

	if _, err := repo.Create(ctx, &models.Expense{ExpenseDate: "2026-12-01", Category: "gaji", Description: "x", Amount: 1}); err == nil {
		t.Error("kategori di luar daftar harus ditolak database")
	}

	if err := repo.Delete(ctx, e.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, e.ID); err != ErrExpenseNotFound {
		t.Errorf("hapus dua kali harus ErrExpenseNotFound, dapat %v", err)
	}
	e.ID = 999
	if _, err := repo.Update(ctx, e); err != ErrExpenseNotFound {
		t.Errorf("ubah yang tidak ada harus ErrExpenseNotFound, dapat %v", err)
	}
}
