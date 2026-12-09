package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
)

type mockOrderStore struct {
	created       *models.Order
	createErr     error
	updated       *models.Order
	updateErr     error
	findByIDResp  *models.Order
	findByIDErr   error
	findAllResp   []models.Order
	findAllErr    error
	findAllTotal  int
	lastFilter    repository.OrderFilter
	menuPrices    map[int64]models.MenuItem
	menuPricesErr error

	transitionErr  error
	lastFrom       string
	lastTo         string
	lastReason     string
	undoErr        error
	lastUndoWindow time.Duration
}

func (m *mockOrderStore) Create(ctx context.Context, order *models.Order) (*models.Order, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	order.ID = 99
	order.QueueNumber = 5
	m.created = order
	return order, nil
}

func (m *mockOrderStore) Update(ctx context.Context, order *models.Order) (*models.Order, error) {
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	order.IsEdited = true
	m.updated = order
	return order, nil
}

func (m *mockOrderStore) FindAll(ctx context.Context, f repository.OrderFilter) ([]models.Order, int, error) {
	m.lastFilter = f
	return m.findAllResp, m.findAllTotal, m.findAllErr
}

func (m *mockOrderStore) FindByID(ctx context.Context, id int64) (*models.Order, error) {
	return m.findByIDResp, m.findByIDErr
}

func (m *mockOrderStore) Transition(ctx context.Context, id int64, from, to, reason string) (*models.Order, error) {
	m.lastFrom, m.lastTo, m.lastReason = from, to, reason
	if m.transitionErr != nil {
		return nil, m.transitionErr
	}
	return &models.Order{ID: id, Status: to, CancelReason: reason}, nil
}

func (m *mockOrderStore) Undo(ctx context.Context, id int64, window time.Duration) (*models.Order, error) {
	m.lastUndoWindow = window
	if m.undoErr != nil {
		return nil, m.undoErr
	}
	return &models.Order{ID: id, Status: models.StatusPending}, nil
}

func (m *mockOrderStore) SetPickedUp(ctx context.Context, id int64, picked bool) (*models.Order, error) {
	return &models.Order{ID: id, Status: models.StatusDone}, nil
}

func (m *mockOrderStore) FindMenuPrices(ctx context.Context, ids []int64) (map[int64]models.MenuItem, error) {
	if m.menuPricesErr != nil {
		return nil, m.menuPricesErr
	}
	if m.menuPrices == nil {
		return map[int64]models.MenuItem{}, nil
	}
	return m.menuPrices, nil
}

// Menu palsu yang dipakai di sebagian besar test.
func menuContoh() map[int64]models.MenuItem {
	return map[int64]models.MenuItem{
		1: {ID: 1, Name: "Nasi Goreng", Price: 20000, IsActive: true},
		2: {ID: 2, Name: "Es Teh", Price: 5000, IsActive: true},
	}
}

func harga(n int) *int { return &n }

func idPtr(n int64) *int64 { return &n }

// menuBervarian: Ayam Spicy Rp15.000, Level 1 & 2 ikut harga menu,
// Level 3 Rp17.000, Level 4 sedang nonaktif.
func menuBervarian() map[int64]models.MenuItem {
	return map[int64]models.MenuItem{
		10: {ID: 10, Name: "Ayam Spicy", Price: 15000, IsActive: true, Variants: []models.MenuVariant{
			{ID: 101, MenuItemID: 10, Name: "Level 1", IsActive: true},
			{ID: 102, MenuItemID: 10, Name: "Level 2", IsActive: true},
			{ID: 103, MenuItemID: 10, Name: "Level 3", Price: harga(17000), IsActive: true},
			{ID: 104, MenuItemID: 10, Name: "Level 4", IsActive: false},
		}},
		11: {ID: 11, Name: "Kwetiau Goreng", Price: 15000, IsActive: false},
	}
}

func tunai(paid int, items ...models.OrderItem) OrderInput {
	return OrderInput{TableNumber: "5", CustomerName: "Budi", Items: items, AmountPaid: paid}
}

/* ---------------- membuat pesanan di tempat ---------------- */

func TestCreateOrder_Berhasil(t *testing.T) {
	repoMock := &mockOrderStore{menuPrices: menuContoh()}
	svc := NewOrderService(repoMock)

	in := tunai(50000, models.OrderItem{MenuItemID: 1, Quantity: 2}, models.OrderItem{MenuItemID: 2, Quantity: 1})
	in.CashierID = 7
	order, err := svc.CreateOrder(context.Background(), in)
	if err != nil {
		t.Fatalf("harusnya berhasil, dapat error: %v", err)
	}
	if order.Status != models.StatusPending {
		t.Errorf("status awal harus pending, dapat %s", order.Status)
	}
	if order.Source != models.SourceDineIn || order.PaymentMethod != models.PaymentCash {
		t.Errorf("default harus di tempat + tunai: %s %s", order.Source, order.PaymentMethod)
	}
	// 20000*2 + 5000*1
	if order.Subtotal != 45000 || order.Total != 45000 {
		t.Errorf("total salah: %d / %d", order.Subtotal, order.Total)
	}
	if order.ChangeAmount != 5000 {
		t.Errorf("kembalian salah: mau 5000, dapat %d", order.ChangeAmount)
	}
	if order.CashierID == nil || *order.CashierID != 7 {
		t.Error("kasir pembuat harus tercatat")
	}
}

// Skenario UAT 1: tiga item, salah satunya Ayam Spicy Level 2 + catatan, bayar Rp50.000.
func TestCreateOrder_SkenarioUAT1(t *testing.T) {
	menus := menuBervarian()
	for k, v := range menuContoh() {
		menus[k] = v
	}
	svc := NewOrderService(&mockOrderStore{menuPrices: menus})

	order, err := svc.CreateOrder(context.Background(), tunai(50000,
		models.OrderItem{MenuItemID: 10, VariantID: idPtr(102), Quantity: 1, Note: " tanpa sayur "},
		models.OrderItem{MenuItemID: 1, Quantity: 1},
		models.OrderItem{MenuItemID: 2, Quantity: 1},
	))
	if err != nil {
		t.Fatal(err)
	}
	if order.Total != 40000 || order.ChangeAmount != 10000 {
		t.Errorf("total/kembalian salah: %d / %d", order.Total, order.ChangeAmount)
	}
	if order.Items[0].Note != "tanpa sayur" || order.Items[0].VariantName != "Level 2" {
		t.Errorf("catatan/varian salah: %+v", order.Items[0])
	}
}

func TestCreateOrder_NamaPelangganOpsional(t *testing.T) {
	svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh()})
	in := tunai(20000, models.OrderItem{MenuItemID: 1, Quantity: 1})
	in.CustomerName = "   "
	order, err := svc.CreateOrder(context.Background(), in)
	if err != nil {
		t.Fatalf("nama kosong harus boleh (FR-11): %v", err)
	}
	if order.CustomerName != "" {
		t.Errorf("nama harus dirapikan jadi kosong, dapat %q", order.CustomerName)
	}
}

func TestCreateOrder_SnapshotHargaDariMenu(t *testing.T) {
	repoMock := &mockOrderStore{menuPrices: menuContoh()}
	svc := NewOrderService(repoMock)

	// Klien mencoba menyelipkan harga & nama palsu — harus diabaikan.
	_, err := svc.CreateOrder(context.Background(), tunai(20000,
		models.OrderItem{MenuItemID: 1, Quantity: 1, PriceAtOrder: 1, MenuName: "Palsu"}))
	if err != nil {
		t.Fatal(err)
	}
	it := repoMock.created.Items[0]
	if it.PriceAtOrder != 20000 || it.MenuName != "Nasi Goreng" {
		t.Errorf("harga/nama harus dari menu: %+v", it)
	}
}

func TestCreateOrder_ValidasiInput(t *testing.T) {
	cases := []struct {
		name string
		in   OrderInput
		want error
	}{
		{"uang kurang", tunai(10000, models.OrderItem{MenuItemID: 1, Quantity: 1}), ErrInsufficientPaid},
		{"item kosong", tunai(0), ErrEmptyItems},
		{"jumlah nol", tunai(0, models.OrderItem{MenuItemID: 1, Quantity: 0}), ErrInvalidQuantity},
		{"menu tidak ada", tunai(99999, models.OrderItem{MenuItemID: 77, Quantity: 1}), ErrMenuNotExist},
		{"sumber ngawur", OrderInput{Source: "gofood", Items: []models.OrderItem{{MenuItemID: 1, Quantity: 1}}}, ErrInvalidSource},
		{"nama terlalu panjang", OrderInput{TableNumber: "1", CustomerName: string(make([]rune, 101)), Items: []models.OrderItem{{MenuItemID: 1, Quantity: 1}}, AmountPaid: 20000}, ErrCustomerTooLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh()})
			if _, err := svc.CreateOrder(context.Background(), tc.in); !errors.Is(err, tc.want) {
				t.Errorf("mau %v, dapat %v", tc.want, err)
			}
		})
	}
}

func TestCreateOrder_ErrorRepoDiteruskan(t *testing.T) {
	boom := errors.New("db mati")
	svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh(), createErr: boom})
	if _, err := svc.CreateOrder(context.Background(), tunai(20000, models.OrderItem{MenuItemID: 1, Quantity: 1})); !errors.Is(err, boom) {
		t.Errorf("error repo harus diteruskan, dapat %v", err)
	}
}

/* ---------------- varian ---------------- */

func TestCreateOrder_VarianMemakaiHargaVarianAtauMenu(t *testing.T) {
	repoMock := &mockOrderStore{menuPrices: menuBervarian()}
	svc := NewOrderService(repoMock)

	order, err := svc.CreateOrder(context.Background(), tunai(100000,
		models.OrderItem{MenuItemID: 10, VariantID: idPtr(102), Quantity: 1},
		models.OrderItem{MenuItemID: 10, VariantID: idPtr(103), Quantity: 2},
	))
	if err != nil {
		t.Fatal(err)
	}
	// 15000 + 17000*2
	if order.Total != 49000 {
		t.Errorf("total salah: %d", order.Total)
	}
	if *order.Items[1].VariantID != 103 || order.Items[1].VariantName != "Level 3" {
		t.Errorf("snapshot varian salah: %+v", order.Items[1])
	}
}

func TestCreateOrder_AturanVarianDanMenuNonaktif(t *testing.T) {
	cases := []struct {
		name string
		item models.OrderItem
		want error
	}{
		{"menu bervarian wajib pilih varian", models.OrderItem{MenuItemID: 10, Quantity: 1}, ErrVariantRequired},
		{"varian nonaktif ditolak", models.OrderItem{MenuItemID: 10, VariantID: idPtr(104), Quantity: 1}, ErrVariantNotExist},
		{"varian milik menu lain ditolak", models.OrderItem{MenuItemID: 10, VariantID: idPtr(999), Quantity: 1}, ErrVariantNotExist},
		{"menu nonaktif ditolak", models.OrderItem{MenuItemID: 11, Quantity: 1}, ErrMenuInactive},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewOrderService(&mockOrderStore{menuPrices: menuBervarian()})
			if _, err := svc.CreateOrder(context.Background(), tunai(100000, tc.item)); !errors.Is(err, tc.want) {
				t.Errorf("mau %v, dapat %v", tc.want, err)
			}
		})
	}
}

/* ---------------- pesanan Grab ---------------- */

func grab(code string, total *int) OrderInput {
	return OrderInput{Source: models.SourceGrab, GrabOrderID: code, GrabTotal: total,
		Items: []models.OrderItem{{MenuItemID: 1, Quantity: 1}}}
}

func TestCreateOrder_GrabTanpaUangTunai(t *testing.T) {
	repoMock := &mockOrderStore{menuPrices: menuContoh()}
	svc := NewOrderService(repoMock)

	in := grab("  gf-123 ", nil)
	in.AmountPaid = 50000 // harus diabaikan
	order, err := svc.CreateOrder(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if order.Source != models.SourceGrab || order.PaymentMethod != models.PaymentGrab {
		t.Errorf("sumber/metode salah: %s %s", order.Source, order.PaymentMethod)
	}
	if order.GrabOrderID != "GF-123" {
		t.Errorf("kode harus dirapikan jadi GF-123, dapat %q", order.GrabOrderID)
	}
	if order.Total != 20000 || order.AmountPaid != 0 || order.ChangeAmount != 0 {
		t.Errorf("uang salah: total %d bayar %d kembali %d", order.Total, order.AmountPaid, order.ChangeAmount)
	}
}

func TestCreateOrder_GrabTotalBisaDiubah(t *testing.T) {
	svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh()})
	order, err := svc.CreateOrder(context.Background(), grab("GF-9", harga(23000)))
	if err != nil {
		t.Fatal(err)
	}
	if order.Subtotal != 20000 || order.Total != 23000 {
		t.Errorf("subtotal tetap dari menu, total dari Grab: %d / %d", order.Subtotal, order.Total)
	}

	if _, err := svc.CreateOrder(context.Background(), grab("GF-10", harga(-1))); !errors.Is(err, ErrInvalidTotal) {
		t.Errorf("total negatif harus ditolak, dapat %v", err)
	}
}

func TestCreateOrder_GrabKodeWajibDanRapi(t *testing.T) {
	svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh()})
	if _, err := svc.CreateOrder(context.Background(), grab("   ", nil)); !errors.Is(err, ErrGrabCodeRequired) {
		t.Errorf("kode kosong harus ditolak, dapat %v", err)
	}
	if _, err := svc.CreateOrder(context.Background(), grab("GF 123", nil)); !errors.Is(err, ErrGrabCodeInvalid) {
		t.Errorf("kode berspasi harus ditolak, dapat %v", err)
	}
}

func TestCreateOrder_GrabKodeDuplikatDariRepo(t *testing.T) {
	svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh(), createErr: repository.ErrGrabCodeTaken})
	if _, err := svc.CreateOrder(context.Background(), grab("GF-123", nil)); !errors.Is(err, repository.ErrGrabCodeTaken) {
		t.Errorf("duplikat harus diteruskan sebagai ErrGrabCodeTaken, dapat %v", err)
	}
}

/* ---------------- mengubah pesanan ---------------- */

func TestUpdateOrder_HanyaSaatMenunggu(t *testing.T) {
	repoMock := &mockOrderStore{menuPrices: menuContoh(),
		findByIDResp: &models.Order{ID: 3, Status: models.StatusPending, Source: models.SourceDineIn}}
	svc := NewOrderService(repoMock)

	order, err := svc.UpdateOrder(context.Background(), 3,
		tunai(50000, models.OrderItem{MenuItemID: 1, Quantity: 2}))
	if err != nil {
		t.Fatal(err)
	}
	if order.ID != 3 || order.Total != 40000 || order.ChangeAmount != 10000 || !order.IsEdited {
		t.Errorf("hasil ubah salah: %+v", order)
	}

	repoMock.findByIDResp = &models.Order{ID: 3, Status: models.StatusCooking}
	if _, err := svc.UpdateOrder(context.Background(), 3, tunai(50000, models.OrderItem{MenuItemID: 1, Quantity: 1})); !errors.Is(err, ErrNotEditable) {
		t.Errorf("pesanan yang dimasak tidak boleh diubah, dapat %v", err)
	}
}

func TestUpdateOrder_SumberTidakBisaDiganti(t *testing.T) {
	repoMock := &mockOrderStore{menuPrices: menuContoh(),
		findByIDResp: &models.Order{ID: 4, Status: models.StatusPending, Source: models.SourceGrab}}
	svc := NewOrderService(repoMock)

	// Klien mengirim source dine_in, tetapi pesanan aslinya Grab.
	in := grab("GF-1", nil)
	in.Source = models.SourceDineIn
	order, err := svc.UpdateOrder(context.Background(), 4, in)
	if err != nil {
		t.Fatal(err)
	}
	if order.Source != models.SourceGrab {
		t.Error("sumber pesanan tidak boleh berubah lewat ubah pesanan")
	}
}

func TestUpdateOrder_KalahCepatDenganKoki(t *testing.T) {
	repoMock := &mockOrderStore{menuPrices: menuContoh(), updateErr: repository.ErrOrderNotPending,
		findByIDResp: &models.Order{ID: 3, Status: models.StatusPending, Source: models.SourceDineIn}}
	svc := NewOrderService(repoMock)
	if _, err := svc.UpdateOrder(context.Background(), 3, tunai(20000, models.OrderItem{MenuItemID: 1, Quantity: 1})); !errors.Is(err, ErrNotEditable) {
		t.Errorf("mau ErrNotEditable, dapat %v", err)
	}
}

/* ---------------- daftar ---------------- */

func TestListOrders_FilterDanHalaman(t *testing.T) {
	repoMock := &mockOrderStore{findAllTotal: 25}
	svc := NewOrderService(repoMock)

	res, err := svc.ListOrders(context.Background(), repository.OrderFilter{
		Status: models.StatusDone, Date: "2026-12-07", Source: models.SourceGrab, Search: "GF", Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repoMock.lastFilter.Page != 1 || repoMock.lastFilter.Source != models.SourceGrab {
		t.Errorf("filter tidak diteruskan dengan benar: %+v", repoMock.lastFilter)
	}
	if res.Meta.TotalPages != 3 {
		t.Errorf("total halaman salah: %d", res.Meta.TotalPages)
	}
}

func TestListOrders_LimitDibatasi(t *testing.T) {
	repoMock := &mockOrderStore{}
	svc := NewOrderService(repoMock)
	svc.ListOrders(context.Background(), repository.OrderFilter{Limit: 5000})
	if repoMock.lastFilter.Limit != 100 {
		t.Errorf("limit maksimal 100, dapat %d", repoMock.lastFilter.Limit)
	}
	svc.ListOrders(context.Background(), repository.OrderFilter{})
	if repoMock.lastFilter.Limit != 10 {
		t.Errorf("limit default 10, dapat %d", repoMock.lastFilter.Limit)
	}
}

func TestListOrders_FilterTidakValid(t *testing.T) {
	svc := NewOrderService(&mockOrderStore{})
	if _, err := svc.ListOrders(context.Background(), repository.OrderFilter{Status: "ngawur"}); !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("status ngawur: %v", err)
	}
	if _, err := svc.ListOrders(context.Background(), repository.OrderFilter{Date: "07-12-2026"}); !errors.Is(err, ErrInvalidDateFilter) {
		t.Errorf("tanggal salah format: %v", err)
	}
	if _, err := svc.ListOrders(context.Background(), repository.OrderFilter{Source: "gofood"}); !errors.Is(err, ErrInvalidSource) {
		t.Errorf("sumber ngawur: %v", err)
	}
}

/* ---------------- status ---------------- */

func TestUpdateStatus_AlurMaju(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{models.StatusPending, models.StatusCooking, true},
		{models.StatusCooking, models.StatusDone, true},
		{models.StatusPending, models.StatusDone, false},      // melompat
		{models.StatusCooking, models.StatusPending, false},   // mundur (pakai Batalkan langkah)
		{models.StatusDone, models.StatusCooking, false},      // mundur
		{models.StatusPending, models.StatusCancelled, false}, // koki tidak boleh membatalkan
		{models.StatusCancelled, models.StatusCooking, false},
	}
	for _, tc := range cases {
		repoMock := &mockOrderStore{findByIDResp: &models.Order{ID: 1, Status: tc.from}}
		svc := NewOrderService(repoMock)
		_, err := svc.UpdateStatus(context.Background(), 1, tc.to)
		if tc.ok {
			if err != nil || repoMock.lastFrom != tc.from || repoMock.lastTo != tc.to {
				t.Errorf("%s→%s harus boleh: err=%v", tc.from, tc.to, err)
			}
		} else if !errors.Is(err, ErrIllegalTransition) {
			t.Errorf("%s→%s harus ditolak, dapat %v", tc.from, tc.to, err)
		}
	}
}

func TestUpdateStatus_StatusDanPesananTidakValid(t *testing.T) {
	svc := NewOrderService(&mockOrderStore{})
	if _, err := svc.UpdateStatus(context.Background(), 1, "terbang"); !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("status ngawur: %v", err)
	}
	svc = NewOrderService(&mockOrderStore{findByIDErr: repository.ErrOrderNotFound})
	if _, err := svc.UpdateStatus(context.Background(), 1, models.StatusCooking); !errors.Is(err, repository.ErrOrderNotFound) {
		t.Errorf("pesanan tidak ada: %v", err)
	}
}

func TestUndoStatus_MemakaiBatasWaktu(t *testing.T) {
	repoMock := &mockOrderStore{}
	svc := NewOrderService(repoMock)
	if _, err := svc.UndoStatus(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if repoMock.lastUndoWindow != models.UndoWindow {
		t.Errorf("batas waktu harus %v, dapat %v", models.UndoWindow, repoMock.lastUndoWindow)
	}
}

/* ---------------- batal ---------------- */

func TestCancelOrder_WajibAlasan(t *testing.T) {
	repoMock := &mockOrderStore{}
	svc := NewOrderService(repoMock)

	if _, err := svc.CancelOrder(context.Background(), 1, "  "); !errors.Is(err, ErrCancelReason) {
		t.Errorf("alasan kosong harus ditolak, dapat %v", err)
	}
	long := string(make([]rune, 201))
	if _, err := svc.CancelOrder(context.Background(), 1, long); !errors.Is(err, ErrCancelReasonLong) {
		t.Errorf("alasan terlalu panjang harus ditolak, dapat %v", err)
	}

	o, err := svc.CancelOrder(context.Background(), 1, " Pelanggan batal ")
	if err != nil {
		t.Fatal(err)
	}
	if repoMock.lastFrom != models.StatusPending || repoMock.lastTo != models.StatusCancelled {
		t.Errorf("hanya boleh dari pending: %s→%s", repoMock.lastFrom, repoMock.lastTo)
	}
	if o.CancelReason != "Pelanggan batal" {
		t.Errorf("alasan harus dirapikan, dapat %q", o.CancelReason)
	}
}

func TestCancelOrder_SudahDimasak(t *testing.T) {
	svc := NewOrderService(&mockOrderStore{transitionErr: repository.ErrStatusChanged})
	if _, err := svc.CancelOrder(context.Background(), 1, "salah input"); !errors.Is(err, ErrNotEditable) {
		t.Errorf("mau ErrNotEditable, dapat %v", err)
	}
}

func TestCreateOrder_JenisPesananDanPembayaran(t *testing.T) {
	item := []models.OrderItem{{MenuItemID: 1, Quantity: 1}}
	cases := []struct {
		name string
		in   OrderInput
		want error
	}{
		{"makan di tempat tanpa meja", OrderInput{Items: item, AmountPaid: 20000}, ErrTableRequired},
		{"meja tidak valid", OrderInput{TableNumber: "meja 1!", Items: item, AmountPaid: 20000}, ErrTableInvalid},
		{"bawa pulang tanpa nama", OrderInput{Source: models.SourceTakeaway, Items: item, AmountPaid: 20000}, ErrCustomerRequired},
		{"metode bayar ngawur", OrderInput{TableNumber: "1", PaymentMethod: "kartu", Items: item, AmountPaid: 20000}, ErrInvalidPayment},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh()})
			if _, err := svc.CreateOrder(context.Background(), tc.in); !errors.Is(err, tc.want) {
				t.Errorf("mau %v, dapat %v", tc.want, err)
			}
		})
	}

	svc := NewOrderService(&mockOrderStore{menuPrices: menuContoh()})
	o, err := svc.CreateOrder(context.Background(), OrderInput{TableNumber: " a3 ", PaymentMethod: models.PaymentQRIS, Items: item})
	if err != nil {
		t.Fatal(err)
	}
	if o.TableNumber != "A3" || o.PaymentMethod != models.PaymentQRIS || o.AmountPaid != o.Total || o.ChangeAmount != 0 {
		t.Errorf("QRIS makan di tempat salah: %+v", o)
	}
	o, err = svc.CreateOrder(context.Background(), OrderInput{Source: models.SourceTakeaway, CustomerName: "Sari", Items: item, AmountPaid: 50000})
	if err != nil {
		t.Fatal(err)
	}
	if o.TableNumber != "" || o.PaymentMethod != models.PaymentCash || o.ChangeAmount != 50000-o.Total {
		t.Errorf("bawa pulang tunai salah: %+v", o)
	}
}

// Pilihan tanpa nasi: harga dipotong, tidak pernah di bawah nol, dan hanya untuk menu yang punya pilihan itu.
func TestCreateOrder_TanpaNasi(t *testing.T) {
	menus := menuBervarian()
	for k, v := range menuContoh() {
		menus[k] = v
	}
	geprek := menus[10]
	geprek.RiceOptional, geprek.NoRiceDiscount = true, 3000
	menus[10] = geprek
	menus[12] = models.MenuItem{ID: 12, Name: "Nasi Putih", Price: 2000, IsActive: true, RiceOptional: true, NoRiceDiscount: 5000}
	svc := NewOrderService(&mockOrderStore{menuPrices: menus})

	o, err := svc.CreateOrder(context.Background(), tunai(50000,
		models.OrderItem{MenuItemID: 10, VariantID: idPtr(103), Quantity: 2, WithoutRice: true}, // 17.000 - 3.000
		models.OrderItem{MenuItemID: 10, VariantID: idPtr(101), Quantity: 1},                    // 15.000 pakai nasi
		models.OrderItem{MenuItemID: 12, Quantity: 1, WithoutRice: true},                        // tidak boleh minus
	))
	if err != nil {
		t.Fatal(err)
	}
	if o.Items[0].PriceAtOrder != 14000 || !o.Items[0].WithoutRice {
		t.Errorf("tanpa nasi harus 14.000 dan tercatat: %+v", o.Items[0])
	}
	if o.Items[1].PriceAtOrder != 15000 || o.Items[1].WithoutRice {
		t.Errorf("pakai nasi harus harga normal: %+v", o.Items[1])
	}
	if o.Items[2].PriceAtOrder != 0 {
		t.Errorf("harga tidak boleh di bawah nol: %+v", o.Items[2])
	}
	if o.Total != 14000*2+15000 {
		t.Errorf("total salah: %d", o.Total)
	}

	_, err = svc.CreateOrder(context.Background(), tunai(50000, models.OrderItem{MenuItemID: 1, Quantity: 1, WithoutRice: true}))
	if !errors.Is(err, ErrRiceNotOptional) {
		t.Errorf("menu tanpa pilihan nasi harus ditolak, dapat %v", err)
	}
}
