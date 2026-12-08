package service

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
)

// mockMenuStore mencatat panggilan dan bisa diberi error per operasi.
type mockMenuStore struct {
	err error // dikembalikan oleh operasi tulis

	lastIncludeInactive bool
	lastCategory        *models.Category
	lastMenu            *models.MenuItem
	lastVariant         *models.MenuVariant
	lastActive          *bool
	lastIDs             []int64
	deletedMenuID       int64
}

func (m *mockMenuStore) ListCategories(ctx context.Context, includeInactive bool) ([]models.Category, error) {
	m.lastIncludeInactive = includeInactive
	return []models.Category{}, nil
}
func (m *mockMenuStore) CreateCategory(ctx context.Context, c *models.Category) error {
	m.lastCategory = c
	return m.err
}
func (m *mockMenuStore) UpdateCategory(ctx context.Context, c *models.Category) error {
	m.lastCategory = c
	return m.err
}
func (m *mockMenuStore) DeleteCategory(ctx context.Context, id int64) error { return m.err }
func (m *mockMenuStore) ReorderCategories(ctx context.Context, ids []int64) error {
	m.lastIDs = ids
	return m.err
}
func (m *mockMenuStore) CreateMenu(ctx context.Context, x *models.MenuItem) error {
	m.lastMenu = x
	return m.err
}
func (m *mockMenuStore) FindMenuByID(ctx context.Context, id int64) (*models.MenuItem, error) {
	if m.lastMenu != nil {
		cp := *m.lastMenu
		cp.Variants = []models.MenuVariant{}
		return &cp, nil
	}
	return nil, repository.ErrMenuItemNotFound
}
func (m *mockMenuStore) UpdateMenu(ctx context.Context, x *models.MenuItem) error {
	m.lastMenu = x
	return m.err
}
func (m *mockMenuStore) DeleteMenu(ctx context.Context, id int64) error {
	m.deletedMenuID = id
	return m.err
}
func (m *mockMenuStore) SetMenuActive(ctx context.Context, id int64, active bool) error {
	m.lastActive = &active
	return m.err
}
func (m *mockMenuStore) ReorderMenus(ctx context.Context, categoryID int64, ids []int64) error {
	m.lastIDs = ids
	return m.err
}
func (m *mockMenuStore) CreateVariant(ctx context.Context, v *models.MenuVariant) error {
	m.lastVariant = v
	return m.err
}
func (m *mockMenuStore) UpdateVariant(ctx context.Context, v *models.MenuVariant) error {
	m.lastVariant = v
	return m.err
}
func (m *mockMenuStore) DeleteVariant(ctx context.Context, id int64) error { return m.err }
func (m *mockMenuStore) SetVariantActive(ctx context.Context, id int64, active bool) error {
	m.lastActive = &active
	return m.err
}

// Error PostgreSQL palsu untuk menguji penerjemahan kode error.
func pgErr(code string) error {
	return &pgconn.PgError{Code: code}
}

// ---------------------------------------------------------------- daftar

func TestMenuList_HalamanPesananTanpaMenuNonaktif(t *testing.T) {
	repo := &mockMenuStore{}
	svc := NewMenuService(repo)

	if _, err := svc.List(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if repo.lastIncludeInactive {
		t.Error("halaman pesanan tidak boleh menyertakan menu nonaktif")
	}
	_, _ = svc.List(context.Background(), true)
	if !repo.lastIncludeInactive {
		t.Error("halaman kelola menu harus menyertakan menu nonaktif")
	}
}

// ---------------------------------------------------------------- kategori

func TestCategoryCreate_NamaDipangkas(t *testing.T) {
	repo := &mockMenuStore{}
	svc := NewMenuService(repo)

	c := &models.Category{Name: "  Minuman  "}
	if err := svc.CreateCategory(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	if repo.lastCategory.Name != "Minuman" {
		t.Errorf("nama harus dipangkas, dapat %q", repo.lastCategory.Name)
	}
}

func TestCategoryCreate_NamaKosong(t *testing.T) {
	err := NewMenuService(&mockMenuStore{}).CreateCategory(context.Background(), &models.Category{Name: "   "})
	if !errors.Is(err, ErrCategoryNameRequired) {
		t.Errorf("harusnya ErrCategoryNameRequired, dapat: %v", err)
	}
}

func TestCategoryCreate_NamaTerlaluPanjang(t *testing.T) {
	long := ""
	for i := 0; i < 51; i++ {
		long += "a"
	}
	err := NewMenuService(&mockMenuStore{}).CreateCategory(context.Background(), &models.Category{Name: long})
	if !errors.Is(err, ErrCategoryNameTooLong) {
		t.Errorf("harusnya ErrCategoryNameTooLong, dapat: %v", err)
	}
}

func TestCategoryCreate_NamaDuplikat(t *testing.T) {
	svc := NewMenuService(&mockMenuStore{err: pgErr("23505")})
	err := svc.CreateCategory(context.Background(), &models.Category{Name: "Minuman"})
	if !errors.Is(err, ErrCategoryNameTaken) {
		t.Errorf("harusnya ErrCategoryNameTaken, dapat: %v", err)
	}
}

func TestCategoryDelete_MasihBerisiMenu(t *testing.T) {
	svc := NewMenuService(&mockMenuStore{err: repository.ErrCategoryNotEmpty})
	err := svc.DeleteCategory(context.Background(), 1)
	if !errors.Is(err, repository.ErrCategoryNotEmpty) {
		t.Errorf("harusnya ErrCategoryNotEmpty, dapat: %v", err)
	}
}

func TestCategoryReorder_DaftarKosongDitolak(t *testing.T) {
	err := NewMenuService(&mockMenuStore{}).ReorderCategories(context.Background(), nil)
	if !errors.Is(err, ErrOrderListEmpty) {
		t.Errorf("harusnya ErrOrderListEmpty, dapat: %v", err)
	}
}

// ---------------------------------------------------------------- menu

func TestMenuCreate_Berhasil(t *testing.T) {
	repo := &mockMenuStore{}
	svc := NewMenuService(repo)

	m := &models.MenuItem{Name: "  Kwetiau Goreng ", Price: 15000, CategoryID: 2}
	if err := svc.CreateMenu(context.Background(), m); err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if repo.lastMenu.Name != "Kwetiau Goreng" {
		t.Errorf("nama harus dipangkas, dapat %q", repo.lastMenu.Name)
	}
}

func TestMenuCreate_Validasi(t *testing.T) {
	cases := []struct {
		name string
		menu models.MenuItem
		want error
	}{
		{"nama kosong", models.MenuItem{Name: " ", Price: 1000, CategoryID: 1}, ErrMenuNameRequired},
		{"tanpa kategori", models.MenuItem{Name: "Es Teh", Price: 1000}, ErrMenuCategoryEmpty},
		{"harga negatif", models.MenuItem{Name: "Es Teh", Price: -1, CategoryID: 1}, ErrMenuPriceInvalid},
		{"harga berlebihan", models.MenuItem{Name: "Es Teh", Price: 10_000_001, CategoryID: 1}, ErrMenuPriceInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockMenuStore{}
			m := tc.menu
			err := NewMenuService(repo).CreateMenu(context.Background(), &m)
			if !errors.Is(err, tc.want) {
				t.Errorf("harusnya %v, dapat: %v", tc.want, err)
			}
			if repo.lastMenu != nil {
				t.Error("data tidak valid tidak boleh sampai ke repository")
			}
		})
	}
}

func TestMenuCreate_NamaDuplikat(t *testing.T) {
	svc := NewMenuService(&mockMenuStore{err: pgErr("23505")})
	err := svc.CreateMenu(context.Background(), &models.MenuItem{Name: "Es Teh", Price: 4000, CategoryID: 1})
	if !errors.Is(err, ErrMenuNameTaken) {
		t.Errorf("harusnya ErrMenuNameTaken, dapat: %v", err)
	}
}

func TestMenuCreate_KategoriTidakAda(t *testing.T) {
	svc := NewMenuService(&mockMenuStore{err: repository.ErrCategoryNotFound})
	err := svc.CreateMenu(context.Background(), &models.MenuItem{Name: "Es Teh", Price: 4000, CategoryID: 99})
	if !errors.Is(err, repository.ErrCategoryNotFound) {
		t.Errorf("harusnya ErrCategoryNotFound, dapat: %v", err)
	}
}

func TestMenuUpdate_MengembalikanDataTerbaru(t *testing.T) {
	repo := &mockMenuStore{}
	svc := NewMenuService(repo)

	m := &models.MenuItem{ID: 3, Name: "Es Jeruk", Price: 6000, CategoryID: 1}
	if err := svc.UpdateMenu(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	if m.Variants == nil {
		t.Error("hasil ubah harus memuat daftar varian (boleh kosong)")
	}
}

func TestMenuDelete_SoftDelete(t *testing.T) {
	repo := &mockMenuStore{}
	if err := NewMenuService(repo).DeleteMenu(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
	if repo.deletedMenuID != 7 {
		t.Errorf("menu 7 harus dihapus, dapat %d", repo.deletedMenuID)
	}
}

func TestMenuSetActive(t *testing.T) {
	repo := &mockMenuStore{}
	if err := NewMenuService(repo).SetMenuActive(context.Background(), 1, false); err != nil {
		t.Fatal(err)
	}
	if repo.lastActive == nil || *repo.lastActive {
		t.Error("menu harus dinonaktifkan")
	}
}

// ---------------------------------------------------------------- varian

func TestVariantCreate_HargaKosongIkutMenu(t *testing.T) {
	repo := &mockMenuStore{}
	v := &models.MenuVariant{MenuItemID: 1, Name: " Level 2 "}
	if err := NewMenuService(repo).CreateVariant(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	if repo.lastVariant.Name != "Level 2" || repo.lastVariant.Price != nil {
		t.Errorf("varian salah: %+v", repo.lastVariant)
	}
}

func TestVariantCreate_Validasi(t *testing.T) {
	neg := -5
	svc := NewMenuService(&mockMenuStore{})
	if err := svc.CreateVariant(context.Background(), &models.MenuVariant{MenuItemID: 1, Name: ""}); !errors.Is(err, ErrVariantNameRequired) {
		t.Errorf("harusnya ErrVariantNameRequired, dapat: %v", err)
	}
	if err := svc.CreateVariant(context.Background(), &models.MenuVariant{MenuItemID: 1, Name: "Level 9", Price: &neg}); !errors.Is(err, ErrMenuPriceInvalid) {
		t.Errorf("harusnya ErrMenuPriceInvalid, dapat: %v", err)
	}
}

func TestVariantCreate_NamaDuplikat(t *testing.T) {
	svc := NewMenuService(&mockMenuStore{err: pgErr("23505")})
	err := svc.CreateVariant(context.Background(), &models.MenuVariant{MenuItemID: 1, Name: "Level 1"})
	if !errors.Is(err, ErrVariantNameTaken) {
		t.Errorf("harusnya ErrVariantNameTaken, dapat: %v", err)
	}
}

func TestVariantHargaEfektif(t *testing.T) {
	p := 17000
	if (models.MenuVariant{}).EffectivePrice(15000) != 15000 {
		t.Error("varian tanpa harga harus ikut harga menu")
	}
	if (models.MenuVariant{Price: &p}).EffectivePrice(15000) != 17000 {
		t.Error("varian dengan harga sendiri harus memakai harganya")
	}
}
