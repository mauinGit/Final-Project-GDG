package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"

	"FinalProjectBE/models"
)

var (
	ErrCategoryNameRequired  = errors.New("Nama kategori wajib diisi")
	ErrCategoryNameTooLong   = errors.New("Nama kategori maksimal 50 huruf")
	ErrCategoryNameTaken     = errors.New("Nama kategori sudah dipakai")
	ErrCategoryIcon          = errors.New("Gambar kategori harus Makanan, Minuman, atau Snack")
	ErrMenuNameRequired      = errors.New("Nama menu wajib diisi")
	ErrMenuNameTooLong       = errors.New("Nama menu maksimal 100 huruf")
	ErrMenuNameTaken         = errors.New("Nama menu sudah dipakai")
	ErrMenuPriceInvalid      = errors.New("Harga harus antara Rp0 dan Rp10.000.000")
	ErrNoRiceDiscountInvalid = errors.New("Potongan harga tanpa nasi tidak boleh lebih dari harga menu")
	ErrMenuCategoryEmpty     = errors.New("Kategori wajib dipilih")
	ErrVariantNameRequired   = errors.New("Nama varian wajib diisi")
	ErrVariantNameTooLong    = errors.New("Nama varian maksimal 50 huruf")
	ErrVariantNameTaken      = errors.New("Nama varian sudah dipakai di menu ini")
	ErrOrderListEmpty        = errors.New("Daftar urutan kosong")
)

const maxPrice = 10_000_000

type MenuStore interface {
	ListCategories(ctx context.Context, includeInactive bool) ([]models.Category, error)

	CreateCategory(ctx context.Context, c *models.Category) error
	UpdateCategory(ctx context.Context, c *models.Category) error
	DeleteCategory(ctx context.Context, id int64) error
	ReorderCategories(ctx context.Context, ids []int64) error

	CreateMenu(ctx context.Context, m *models.MenuItem) error
	FindMenuByID(ctx context.Context, id int64) (*models.MenuItem, error)
	UpdateMenu(ctx context.Context, m *models.MenuItem) error
	DeleteMenu(ctx context.Context, id int64) error
	SetMenuActive(ctx context.Context, id int64, active bool) error
	ReorderMenus(ctx context.Context, categoryID int64, ids []int64) error

	CreateVariant(ctx context.Context, v *models.MenuVariant) error
	UpdateVariant(ctx context.Context, v *models.MenuVariant) error
	DeleteVariant(ctx context.Context, id int64) error
	SetVariantActive(ctx context.Context, id int64, active bool) error
}

type MenuService struct {
	repo MenuStore
}

func NewMenuService(repo MenuStore) *MenuService {
	return &MenuService{repo: repo}
}

// List mengembalikan menu per kategori. includeInactive=true untuk halaman
// Kelola Menu; false untuk halaman pesanan, sehingga menu nonaktif tidak bisa dipilih.
func (s *MenuService) List(ctx context.Context, includeInactive bool) ([]models.Category, error) {
	return s.repo.ListCategories(ctx, includeInactive)
}

// ---------------------------------------------------------------- kategori

func (s *MenuService) CreateCategory(ctx context.Context, c *models.Category) error {
	if err := validateCategory(c); err != nil {
		return err
	}
	return mapUnique(s.repo.CreateCategory(ctx, c), ErrCategoryNameTaken)
}

func (s *MenuService) UpdateCategory(ctx context.Context, c *models.Category) error {
	if err := validateCategory(c); err != nil {
		return err
	}
	return mapUnique(s.repo.UpdateCategory(ctx, c), ErrCategoryNameTaken)
}

func (s *MenuService) DeleteCategory(ctx context.Context, id int64) error {
	return s.repo.DeleteCategory(ctx, id)
}

func (s *MenuService) ReorderCategories(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return ErrOrderListEmpty
	}
	return s.repo.ReorderCategories(ctx, ids)
}

// ---------------------------------------------------------------- menu

func (s *MenuService) CreateMenu(ctx context.Context, m *models.MenuItem) error {
	if err := validateMenu(m); err != nil {
		return err
	}
	return mapUnique(s.repo.CreateMenu(ctx, m), ErrMenuNameTaken)
}

func (s *MenuService) GetMenu(ctx context.Context, id int64) (*models.MenuItem, error) {
	return s.repo.FindMenuByID(ctx, id)
}

func (s *MenuService) UpdateMenu(ctx context.Context, m *models.MenuItem) error {
	if err := validateMenu(m); err != nil {
		return err
	}
	if err := mapUnique(s.repo.UpdateMenu(ctx, m), ErrMenuNameTaken); err != nil {
		return err
	}
	full, err := s.repo.FindMenuByID(ctx, m.ID)
	if err != nil {
		return err
	}
	*m = *full
	return nil
}

// DeleteMenu menghapus menu secara soft delete: riwayat pesanan tetap utuh (FR-33).
func (s *MenuService) DeleteMenu(ctx context.Context, id int64) error {
	return s.repo.DeleteMenu(ctx, id)
}

func (s *MenuService) SetMenuActive(ctx context.Context, id int64, active bool) error {
	return s.repo.SetMenuActive(ctx, id, active)
}

func (s *MenuService) ReorderMenus(ctx context.Context, categoryID int64, ids []int64) error {
	if len(ids) == 0 {
		return ErrOrderListEmpty
	}
	return s.repo.ReorderMenus(ctx, categoryID, ids)
}

// ---------------------------------------------------------------- varian

func (s *MenuService) CreateVariant(ctx context.Context, v *models.MenuVariant) error {
	if err := validateVariant(v); err != nil {
		return err
	}
	return mapUnique(s.repo.CreateVariant(ctx, v), ErrVariantNameTaken)
}

func (s *MenuService) UpdateVariant(ctx context.Context, v *models.MenuVariant) error {
	if err := validateVariant(v); err != nil {
		return err
	}
	return mapUnique(s.repo.UpdateVariant(ctx, v), ErrVariantNameTaken)
}

func (s *MenuService) DeleteVariant(ctx context.Context, id int64) error {
	return s.repo.DeleteVariant(ctx, id)
}

func (s *MenuService) SetVariantActive(ctx context.Context, id int64, active bool) error {
	return s.repo.SetVariantActive(ctx, id, active)
}

// ---------------------------------------------------------------- validasi

func validateCategory(c *models.Category) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return ErrCategoryNameRequired
	}
	if utf8.RuneCountInString(c.Name) > 50 {
		return ErrCategoryNameTooLong
	}
	if c.Icon == "" {
		c.Icon = models.GuessCategoryIcon(c.Name)
	}
	if !slices.Contains(models.CategoryIcons, c.Icon) {
		return ErrCategoryIcon
	}
	return nil
}

func validateMenu(m *models.MenuItem) error {
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		return ErrMenuNameRequired
	}
	if utf8.RuneCountInString(m.Name) > 100 {
		return ErrMenuNameTooLong
	}
	if m.CategoryID <= 0 {
		return ErrMenuCategoryEmpty
	}
	if m.Price < 0 || m.Price > maxPrice {
		return ErrMenuPriceInvalid
	}
	if !m.RiceOptional {
		m.NoRiceDiscount = 0
	}
	if m.NoRiceDiscount < 0 || m.NoRiceDiscount > m.Price {
		return ErrNoRiceDiscountInvalid
	}
	return nil
}

func validateVariant(v *models.MenuVariant) error {
	v.Name = strings.TrimSpace(v.Name)
	if v.Name == "" {
		return ErrVariantNameRequired
	}
	if utf8.RuneCountInString(v.Name) > 50 {
		return ErrVariantNameTooLong
	}
	if v.Price != nil && (*v.Price < 0 || *v.Price > maxPrice) {
		return ErrMenuPriceInvalid
	}
	return nil
}

// mapUnique menerjemahkan pelanggaran indeks unik PostgreSQL (23505) menjadi error domain.
func mapUnique(err error, domainErr error) error {
	if isUniqueViolation(err) {
		return domainErr
	}
	return err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
