//go:build integration

package repository

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"FinalProjectBE/models"
)

// buatMenuUntukOrder menyisipkan satu menu dan mengembalikannya.
func buatMenuUntukOrder(t *testing.T, repo *MenuRepository, nama string, harga int) *models.MenuItem {
	t.Helper()

	catID := seedCategory(t, repo, "Kategori "+nama)
	item := &models.MenuItem{Name: nama, Price: harga, CategoryID: catID}
	if err := repo.CreateMenu(context.Background(), item); err != nil {
		t.Fatalf("gagal menyiapkan menu: %v", err)
	}
	return item
}

// orderContoh menyusun pesanan tunai di tempat dengan satu item.
func orderContoh(menu *models.MenuItem, qty int) *models.Order {
	subtotal := menu.Price * qty
	return &models.Order{
		Source:        models.SourceDineIn,
		CustomerName:  "Budi",
		Status:        models.StatusPending,
		Subtotal:      subtotal,
		Total:         subtotal,
		PaymentMethod: models.PaymentCash,
		AmountPaid:    subtotal,
		Items: []models.OrderItem{
			{MenuItemID: menu.ID, MenuName: menu.Name, Quantity: qty, PriceAtOrder: menu.Price},
		},
	}
}

func orderGrab(menu *models.MenuItem, code string) *models.Order {
	o := orderContoh(menu, 1)
	o.Source = models.SourceGrab
	o.PaymentMethod = models.PaymentGrab
	o.GrabOrderID = code
	o.AmountPaid = 0
	return o
}

func mustCreate(t *testing.T, repo *OrderRepository, o *models.Order) *models.Order {
	t.Helper()
	saved, err := repo.Create(context.Background(), o)
	if err != nil {
		t.Fatalf("gagal menyimpan pesanan: %v", err)
	}
	return saved
}

func TestOrderRepository_CreateMenyimpanOrderDanItem(t *testing.T) {
	pool := setupTestDB(t)
	menuRepo := NewMenuRepository(pool)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()

	menu := buatMenuUntukOrder(t, menuRepo, "Nasi Goreng", 25000)
	o := orderContoh(menu, 2)
	o.Items[0].Note = "tanpa sayur"
	saved := mustCreate(t, orderRepo, o)
	if saved.ID == 0 || saved.Items[0].ID == 0 {
		t.Fatal("id pesanan dan item harus terisi")
	}

	found, err := orderRepo.FindByID(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().In(time.Local).Format("2006-01-02")
	if found.OrderDate != today {
		t.Errorf("tanggal pesanan harus hari ini (WIB) %s, dapat %s", today, found.OrderDate)
	}
	if found.QueueNumber != 1 || found.ConfirmedAt == nil {
		t.Errorf("nomor/konfirmasi salah: %+v", found)
	}
	if len(found.Items) != 1 || found.Items[0].PriceAtOrder != 25000 || found.Items[0].Note != "tanpa sayur" {
		t.Fatalf("item salah: %+v", found.Items)
	}
}

func TestOrderRepository_NamaKosongDisimpanNull(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Es Teh", 4000)

	o := orderContoh(menu, 1)
	o.CustomerName = ""
	saved := mustCreate(t, orderRepo, o)

	var isNull bool
	pool.QueryRow(context.Background(), `SELECT customer_name IS NULL FROM orders WHERE id = $1`, saved.ID).Scan(&isNull)
	if !isNull || saved.CustomerName != "" {
		t.Error("nama kosong harus disimpan sebagai NULL dan dibaca sebagai string kosong")
	}
}

// Kalau item merujuk menu yang tidak ada, seluruh transaksi harus batal.
func TestOrderRepository_RollbackSaatItemGagal(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()

	if _, err := orderRepo.Create(ctx, &models.Order{
		Source: models.SourceDineIn, Status: models.StatusPending, PaymentMethod: models.PaymentCash,
		Items: []models.OrderItem{{MenuItemID: 9999, MenuName: "Hantu", Quantity: 1, PriceAtOrder: 1000}},
	}); err == nil {
		t.Fatal("harusnya gagal karena menu_item_id tidak ada")
	}

	var jumlah int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders`).Scan(&jumlah)
	if jumlah != 0 {
		t.Errorf("rollback gagal, masih ada %d pesanan tersimpan", jumlah)
	}
}

// FR-11: nomor pesanan berurutan per hari dan tidak kembar walau disimpan bersamaan.
func TestOrderRepository_NomorPesananTidakKembarSaatBersamaan(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Es Jeruk", 5000)

	const n = 12
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := orderRepo.Create(context.Background(), orderContoh(menu, 1)); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("penyimpanan bersamaan gagal: %v", err)
	}

	var distinct, maxNo int
	pool.QueryRow(context.Background(), `SELECT COUNT(DISTINCT queue_number), MAX(queue_number) FROM orders`).Scan(&distinct, &maxNo)
	if distinct != n || maxNo != n {
		t.Errorf("nomor harus 1..%d tanpa kembar, dapat %d nomor unik, maks %d", n, distinct, maxNo)
	}
}

func TestOrderRepository_NomorMulaiLagiDiHariBaru(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Kopi", 5000)

	kemarin := mustCreate(t, orderRepo, orderContoh(menu, 1))
	mustCreate(t, orderRepo, orderContoh(menu, 1))
	pool.Exec(context.Background(), `UPDATE orders SET order_date = order_date - 1`)
	_ = kemarin

	baru := mustCreate(t, orderRepo, orderContoh(menu, 1))
	if baru.QueueNumber != 1 {
		t.Errorf("pesanan pertama hari ini harus #001, dapat %d", baru.QueueNumber)
	}
}

// FR-41: kode Grab unik tanpa peduli huruf; pesanan batal membebaskan kodenya.
func TestOrderRepository_KodeGrabUnik(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Ayam", 15000)

	first := mustCreate(t, orderRepo, orderGrab(menu, "GF-123"))
	if first.Source != models.SourceGrab || first.GrabOrderID != "GF-123" {
		t.Fatalf("pesanan Grab salah: %+v", first)
	}

	if _, err := orderRepo.Create(ctx, orderGrab(menu, "gf-123")); !errors.Is(err, ErrGrabCodeTaken) {
		t.Fatalf("kode kembar harus ditolak, dapat %v", err)
	}

	if _, err := orderRepo.Transition(ctx, first.ID, models.StatusPending, models.StatusCancelled, "salah input"); err != nil {
		t.Fatal(err)
	}
	if _, err := orderRepo.Create(ctx, orderGrab(menu, "GF-123")); err != nil {
		t.Errorf("kode dari pesanan batal harus bisa dipakai lagi: %v", err)
	}
}

func TestOrderRepository_UpdateMenggantiItemDanMenandaiDiubah(t *testing.T) {
	pool := setupTestDB(t)
	menuRepo := NewMenuRepository(pool)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()

	nasi := buatMenuUntukOrder(t, menuRepo, "Nasi", 10000)
	teh := buatMenuUntukOrder(t, menuRepo, "Teh", 4000)
	saved := mustCreate(t, orderRepo, orderContoh(nasi, 1))

	edit := &models.Order{
		ID: saved.ID, CustomerName: "Budi", TableNumber: "5", PaymentMethod: models.PaymentCash, Subtotal: 24000, Total: 24000, AmountPaid: 30000, ChangeAmount: 6000,
		Items: []models.OrderItem{
			{MenuItemID: nasi.ID, MenuName: "Nasi", Quantity: 2, PriceAtOrder: 10000},
			{MenuItemID: teh.ID, MenuName: "Teh", Quantity: 1, PriceAtOrder: 4000, Note: "es sedikit"},
		},
	}
	if _, err := orderRepo.Update(ctx, edit); err != nil {
		t.Fatal(err)
	}
	found, _ := orderRepo.FindByID(ctx, saved.ID)
	if !found.IsEdited || found.CustomerName != "Budi" || found.TableNumber != "5" || found.PaymentMethod != models.PaymentCash || found.Total != 24000 || len(found.Items) != 2 {
		t.Errorf("hasil ubah salah: %+v", found)
	}
	if found.QueueNumber != saved.QueueNumber {
		t.Error("nomor pesanan tidak boleh berubah saat diubah")
	}

	orderRepo.Transition(ctx, saved.ID, models.StatusPending, models.StatusCooking, "")
	if _, err := orderRepo.Update(ctx, edit); !errors.Is(err, ErrOrderNotPending) {
		t.Errorf("pesanan yang dimasak tidak boleh diubah, dapat %v", err)
	}
	edit.ID = 99999
	if _, err := orderRepo.Update(ctx, edit); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("pesanan tidak ada harus ErrOrderNotFound, dapat %v", err)
	}
}

func TestOrderRepository_TransitionAtomikDanMencatatWaktu(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Soto", 18000)
	o := mustCreate(t, orderRepo, orderContoh(menu, 1))

	cooking, err := orderRepo.Transition(ctx, o.ID, models.StatusPending, models.StatusCooking, "")
	if err != nil {
		t.Fatal(err)
	}
	if cooking.CookingAt == nil || len(cooking.Items) != 1 {
		t.Errorf("waktu mulai masak dan item harus terisi: %+v", cooking)
	}

	// Kasir mencoba membatalkan setelah koki mulai memasak.
	if _, err := orderRepo.Transition(ctx, o.ID, models.StatusPending, models.StatusCancelled, "x"); !errors.Is(err, ErrStatusChanged) {
		t.Errorf("harus ErrStatusChanged, dapat %v", err)
	}

	done, _ := orderRepo.Transition(ctx, o.ID, models.StatusCooking, models.StatusDone, "")
	if done.DoneAt == nil {
		t.Error("waktu selesai harus tercatat")
	}

	o2 := mustCreate(t, orderRepo, orderContoh(menu, 1))
	cancelled, _ := orderRepo.Transition(ctx, o2.ID, models.StatusPending, models.StatusCancelled, "Pelanggan batal")
	if cancelled.CancelReason != "Pelanggan batal" || cancelled.CancelledAt == nil {
		t.Errorf("alasan & waktu batal harus tersimpan: %+v", cancelled)
	}
}

// FR-17: "Batalkan langkah" hanya dalam batas waktu.
func TestOrderRepository_UndoDalamBatasWaktu(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Bakso", 15000)
	o := mustCreate(t, orderRepo, orderContoh(menu, 1))

	orderRepo.Transition(ctx, o.ID, models.StatusPending, models.StatusCooking, "")
	orderRepo.Transition(ctx, o.ID, models.StatusCooking, models.StatusDone, "")

	back, err := orderRepo.Undo(ctx, o.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if back.Status != models.StatusCooking || back.DoneAt != nil || back.CookingAt == nil {
		t.Errorf("Selesai harus kembali ke Sedang Dimasak: %+v", back)
	}

	back, _ = orderRepo.Undo(ctx, o.ID, time.Minute)
	if back.Status != models.StatusPending || back.CookingAt != nil {
		t.Errorf("Sedang Dimasak harus kembali ke Menunggu: %+v", back)
	}

	if _, err := orderRepo.Undo(ctx, o.ID, time.Minute); !errors.Is(err, ErrUndoExpired) {
		t.Errorf("pesanan Menunggu tidak bisa dibatalkan langkahnya, dapat %v", err)
	}

	orderRepo.Transition(ctx, o.ID, models.StatusPending, models.StatusCooking, "")
	pool.Exec(ctx, `UPDATE orders SET cooking_at = now() - interval '2 minutes' WHERE id = $1`, o.ID)
	if _, err := orderRepo.Undo(ctx, o.ID, time.Minute); !errors.Is(err, ErrUndoExpired) {
		t.Errorf("lewat batas waktu harus ditolak, dapat %v", err)
	}
	if _, err := orderRepo.Undo(ctx, 99999, time.Minute); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("pesanan tidak ada harus ErrOrderNotFound, dapat %v", err)
	}
}

func TestOrderRepository_AntreanAktifFIFO(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Mie", 12000)

	a := mustCreate(t, orderRepo, orderContoh(menu, 1))
	b := mustCreate(t, orderRepo, orderContoh(menu, 1))
	c := mustCreate(t, orderRepo, orderContoh(menu, 1))
	orderRepo.Transition(ctx, b.ID, models.StatusPending, models.StatusCooking, "")
	orderRepo.Transition(ctx, b.ID, models.StatusCooking, models.StatusDone, "")

	list, total, err := orderRepo.FindAll(ctx, OrderFilter{Active: true, Page: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || list[0].ID != a.ID || list[1].ID != c.ID {
		t.Errorf("antrean harus [a, c] urut paling lama: %+v", list)
	}
}

// FR-22 & FR-45: cari nomor pesanan atau kode Grab, saring sumber dan tanggal.
func TestOrderRepository_CariDanSaring(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Teh", 4000)

	for i := 0; i < 11; i++ {
		mustCreate(t, orderRepo, orderContoh(menu, 1))
	}
	mustCreate(t, orderRepo, orderGrab(menu, "GF-777"))

	find := func(f OrderFilter) []models.Order {
		f.Page, f.Limit = 1, 50
		list, _, err := orderRepo.FindAll(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		return list
	}

	if got := find(OrderFilter{Search: "#011"}); len(got) != 1 || got[0].QueueNumber != 11 {
		t.Errorf("cari #011 harus menemukan pesanan 11: %d hasil", len(got))
	}
	if got := find(OrderFilter{Search: "gf-77"}); len(got) != 1 || got[0].GrabOrderID != "GF-777" {
		t.Errorf("cari kode Grab sebagian harus ketemu: %d hasil", len(got))
	}
	if got := find(OrderFilter{Search: "%"}); len(got) != 0 {
		t.Errorf("karakter %% tidak boleh menjadi wildcard: %d hasil", len(got))
	}
	if got := find(OrderFilter{Source: models.SourceGrab}); len(got) != 1 {
		t.Errorf("saring Grab: %d hasil", len(got))
	}
	today := time.Now().Format("2006-01-02")
	if got := find(OrderFilter{Date: today, Source: models.SourceDineIn}); len(got) != 11 {
		t.Errorf("saring hari ini + di tempat: %d hasil", len(got))
	}
	if got := find(OrderFilter{Date: "2020-01-01"}); len(got) != 0 {
		t.Errorf("tanggal lain harus kosong: %d hasil", len(got))
	}
}

func TestOrderRepository_PaginationDanTotalItem(t *testing.T) {
	pool := setupTestDB(t)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()
	menu := buatMenuUntukOrder(t, NewMenuRepository(pool), "Mie Goreng", 20000)
	for i := 0; i < 5; i++ {
		mustCreate(t, orderRepo, orderContoh(menu, 1))
	}

	hal1, total, _ := orderRepo.FindAll(ctx, OrderFilter{Page: 1, Limit: 2})
	hal2, _, _ := orderRepo.FindAll(ctx, OrderFilter{Page: 2, Limit: 2})
	if total != 5 || len(hal1) != 2 || len(hal2) != 2 {
		t.Fatalf("paging salah: total %d, %d, %d", total, len(hal1), len(hal2))
	}
	for _, a := range hal1 {
		for _, b := range hal2 {
			if a.ID == b.ID {
				t.Errorf("pesanan %d muncul di dua halaman", a.ID)
			}
		}
	}
}
