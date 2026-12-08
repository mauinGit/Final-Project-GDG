//go:build integration

package repository

import (
	"context"
	"testing"

	"FinalProjectBE/models"
)

func TestMenuRepository_KategoriMenuVarianTerurut(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewMenuRepository(pool)
	ctx := context.Background()

	ayam := seedCategory(t, repo, "Ayam")
	minum := seedCategory(t, repo, "Minuman")

	spicy := &models.MenuItem{CategoryID: ayam, Name: "Ayam Spicy", Price: 15000}
	if err := repo.CreateMenu(ctx, spicy); err != nil {
		t.Fatal(err)
	}
	if !spicy.IsActive || spicy.SortOrder != 1 {
		t.Errorf("menu baru harus aktif dan urutan 1: %+v", spicy)
	}
	l3 := 17000
	for _, v := range []*models.MenuVariant{
		{MenuItemID: spicy.ID, Name: "Level 1"},
		{MenuItemID: spicy.ID, Name: "Level 3", Price: &l3},
	} {
		if err := repo.CreateVariant(ctx, v); err != nil {
			t.Fatal(err)
		}
	}
	repo.CreateMenu(ctx, &models.MenuItem{CategoryID: minum, Name: "Es Teh", Price: 4000})

	cats, err := repo.ListCategories(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 2 || cats[0].Name != "Ayam" || cats[1].Name != "Minuman" {
		t.Fatalf("urutan kategori salah: %+v", cats)
	}
	menu := cats[0].Menus[0]
	if len(menu.Variants) != 2 || menu.Variants[0].Name != "Level 1" || menu.Variants[0].Price != nil {
		t.Fatalf("varian salah: %+v", menu.Variants)
	}
	if *menu.Variants[1].Price != 17000 {
		t.Errorf("harga varian salah: %d", *menu.Variants[1].Price)
	}
}

// FR-32: menu atau varian nonaktif tidak tampil di halaman pesanan, tetapi tetap ada di Kelola Menu.
func TestMenuRepository_NonaktifHanyaTampilDiKelolaMenu(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewMenuRepository(pool)
	ctx := context.Background()

	cat := seedCategory(t, repo, "Kwetiau")
	goreng := &models.MenuItem{CategoryID: cat, Name: "Kwetiau Goreng", Price: 15000}
	nyemek := &models.MenuItem{CategoryID: cat, Name: "Kwetiau Nyemek", Price: 15000}
	repo.CreateMenu(ctx, goreng)
	repo.CreateMenu(ctx, nyemek)
	v := &models.MenuVariant{MenuItemID: nyemek.ID, Name: "Pedas"}
	repo.CreateVariant(ctx, v)

	if err := repo.SetMenuActive(ctx, goreng.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetVariantActive(ctx, v.ID, false); err != nil {
		t.Fatal(err)
	}

	forOrder, _ := repo.ListCategories(ctx, false)
	if len(forOrder[0].Menus) != 1 || forOrder[0].Menus[0].Name != "Kwetiau Nyemek" {
		t.Fatalf("menu nonaktif tidak boleh tampil: %+v", forOrder[0].Menus)
	}
	if len(forOrder[0].Menus[0].Variants) != 0 {
		t.Error("varian nonaktif tidak boleh tampil")
	}

	forAdmin, _ := repo.ListCategories(ctx, true)
	if len(forAdmin[0].Menus) != 2 || len(forAdmin[0].Menus[1].Variants) != 1 {
		t.Error("Kelola Menu harus tetap menampilkan menu dan varian nonaktif")
	}

	// Aktifkan kembali.
	repo.SetMenuActive(ctx, goreng.ID, true)
	again, _ := repo.ListCategories(ctx, false)
	if len(again[0].Menus) != 2 {
		t.Error("menu yang diaktifkan lagi harus bisa dipilih")
	}
}

// FR-33: menu yang sudah dipesan bisa dihapus tanpa merusak riwayat.
func TestMenuRepository_SoftDeleteMenjagaRiwayat(t *testing.T) {
	pool := setupTestDB(t)
	menuRepo := NewMenuRepository(pool)
	orderRepo := NewOrderRepository(pool)
	ctx := context.Background()

	cat := seedCategory(t, menuRepo, "Minuman")
	menu := &models.MenuItem{CategoryID: cat, Name: "Es Teh", Price: 5000}
	menuRepo.CreateMenu(ctx, menu)

	order, err := orderRepo.Create(ctx, &models.Order{
		Source: models.SourceDineIn, CustomerName: "Budi", Status: models.StatusPending,
		Subtotal: 5000, Total: 5000, PaymentMethod: models.PaymentCash, AmountPaid: 5000,
		Items: []models.OrderItem{{MenuItemID: menu.ID, MenuName: menu.Name, Quantity: 1, PriceAtOrder: 5000}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := menuRepo.DeleteMenu(ctx, menu.ID); err != nil {
		t.Fatalf("menu yang pernah dipesan harus bisa dihapus: %v", err)
	}
	if _, err := menuRepo.FindMenuByID(ctx, menu.ID); err != ErrMenuItemNotFound {
		t.Errorf("menu terhapus tidak boleh ditemukan, dapat: %v", err)
	}
	if err := menuRepo.DeleteMenu(ctx, menu.ID); err != ErrMenuItemNotFound {
		t.Errorf("hapus dua kali harusnya ErrMenuItemNotFound, dapat: %v", err)
	}

	found, _ := orderRepo.FindByID(ctx, order.ID)
	if found.Items[0].MenuName != "Es Teh" || found.Items[0].PriceAtOrder != 5000 {
		t.Errorf("riwayat pesanan berubah: %+v", found.Items[0])
	}

	// Nama yang sama boleh dipakai lagi setelah menu lama dihapus.
	if err := menuRepo.CreateMenu(ctx, &models.MenuItem{CategoryID: cat, Name: "es teh", Price: 6000}); err != nil {
		t.Errorf("nama menu terhapus harus bisa dipakai lagi: %v", err)
	}

	// Menu terhapus tidak bisa dipesan lagi.
	prices, _ := orderRepo.FindMenuPrices(ctx, []int64{menu.ID})
	if _, ok := prices[menu.ID]; ok {
		t.Error("menu terhapus tidak boleh bisa dipesan")
	}
}

func TestMenuRepository_NamaUnikTanpaPeduliHuruf(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewMenuRepository(pool)
	ctx := context.Background()

	cat := seedCategory(t, repo, "Kwetiau")
	if err := repo.CreateMenu(ctx, &models.MenuItem{CategoryID: cat, Name: "Kwetiau Goreng", Price: 20000}); err != nil {
		t.Fatal(err)
	}
	err := repo.CreateMenu(ctx, &models.MenuItem{CategoryID: cat, Name: "kwetiau goreng", Price: 22000})
	if !isUniqueViolationErr(err) {
		t.Errorf("harusnya pelanggaran unique (23505), dapat: %v", err)
	}

	err = repo.CreateCategory(ctx, &models.Category{Name: "KWETIAU"})
	if !isUniqueViolationErr(err) {
		t.Errorf("nama kategori kembar harusnya ditolak, dapat: %v", err)
	}
}

func TestMenuRepository_HapusKategoriBerisiMenuDitolak(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewMenuRepository(pool)
	ctx := context.Background()

	cat := seedCategory(t, repo, "Minuman")
	m := &models.MenuItem{CategoryID: cat, Name: "Es Jeruk", Price: 5000}
	repo.CreateMenu(ctx, m)

	if err := repo.DeleteCategory(ctx, cat); err != ErrCategoryNotEmpty {
		t.Fatalf("harusnya ErrCategoryNotEmpty, dapat: %v", err)
	}
	repo.DeleteMenu(ctx, m.ID)
	if err := repo.DeleteCategory(ctx, cat); err != nil {
		t.Fatalf("kategori kosong harus bisa dihapus: %v", err)
	}
	if err := repo.CreateMenu(ctx, &models.MenuItem{CategoryID: cat, Name: "Es Kopi", Price: 5000}); err != ErrCategoryNotFound {
		t.Errorf("menu tidak boleh masuk kategori terhapus, dapat: %v", err)
	}
}

// FR-34: urutan tampil kategori dan menu.
func TestMenuRepository_UbahUrutan(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewMenuRepository(pool)
	ctx := context.Background()

	a := seedCategory(t, repo, "A")
	b := seedCategory(t, repo, "B")
	c := seedCategory(t, repo, "C")

	if err := repo.ReorderCategories(ctx, []int64{c, a, b}); err != nil {
		t.Fatal(err)
	}
	cats, _ := repo.ListCategories(ctx, true)
	if cats[0].ID != c || cats[1].ID != a || cats[2].ID != b {
		t.Errorf("urutan kategori salah: %v %v %v", cats[0].Name, cats[1].Name, cats[2].Name)
	}

	if err := repo.ReorderCategories(ctx, []int64{c, a}); err != ErrInvalidOrderList {
		t.Errorf("daftar tidak lengkap harus ditolak, dapat: %v", err)
	}

	m1 := &models.MenuItem{CategoryID: a, Name: "Satu", Price: 1}
	m2 := &models.MenuItem{CategoryID: a, Name: "Dua", Price: 1}
	repo.CreateMenu(ctx, m1)
	repo.CreateMenu(ctx, m2)
	if err := repo.ReorderMenus(ctx, a, []int64{m2.ID, m1.ID}); err != nil {
		t.Fatal(err)
	}
	cats, _ = repo.ListCategories(ctx, true)
	if cats[1].Menus[0].ID != m2.ID {
		t.Error("urutan menu tidak tersimpan")
	}
}
