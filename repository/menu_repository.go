package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"FinalProjectBE/models"
)

var (
	ErrMenuItemNotFound  = errors.New("menu tidak ditemukan")
	ErrMenuImageNotFound = errors.New("foto menu tidak ditemukan")
	ErrCategoryNotFound  = errors.New("kategori tidak ditemukan")
	ErrVariantNotFound   = errors.New("varian tidak ditemukan")
	ErrCategoryNotEmpty  = errors.New("kategori masih berisi menu")
	ErrInvalidOrderList  = errors.New("daftar urutan tidak cocok dengan data")
)

// Semua query di sini mengabaikan baris yang sudah dihapus (deleted_at terisi).
// Baris itu tetap disimpan agar riwayat pesanan tidak rusak (FR-33).

type MenuRepository struct {
	pool *pgxpool.Pool
}

func NewMenuRepository(pool *pgxpool.Pool) *MenuRepository {
	return &MenuRepository{pool: pool}
}

// ---------------------------------------------------------------- daftar

// ListCategories mengembalikan kategori lengkap dengan menu dan variannya,
// terurut sesuai urutan tampil. Jika includeInactive false, menu dan varian
// yang sedang nonaktif tidak ikut.
func (r *MenuRepository) ListCategories(ctx context.Context, includeInactive bool) ([]models.Category, error) {
	cats := []models.Category{}
	catIndex := map[int64]int{}

	rows, err := r.pool.Query(ctx, `
		SELECT id, name, icon, sort_order FROM categories
		WHERE deleted_at IS NULL
		ORDER BY sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil kategori: %w", err)
	}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Icon, &c.SortOrder); err != nil {
			rows.Close()
			return nil, err
		}
		c.Menus = []models.MenuItem{}
		catIndex[c.ID] = len(cats)
		cats = append(cats, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	menus, err := r.queryMenus(ctx, `
		SELECT m.id, m.category_id, m.name, m.price, m.is_active, m.sort_order, m.created_at, m.updated_at,
			m.rice_optional, m.no_rice_discount,
			`+imageVersion+`
		FROM menu_items m
		JOIN categories c ON c.id = m.category_id AND c.deleted_at IS NULL
		WHERE m.deleted_at IS NULL AND ($1 OR m.is_active)
		ORDER BY m.sort_order, m.id`, includeInactive)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(menus))
	for i, m := range menus {
		ids[i] = m.ID
	}
	variants, err := r.variantsFor(ctx, ids, includeInactive)
	if err != nil {
		return nil, err
	}

	for _, m := range menus {
		m.Variants = variants[m.ID]
		if m.Variants == nil {
			m.Variants = []models.MenuVariant{}
		}
		idx, ok := catIndex[m.CategoryID]
		if !ok {
			continue
		}
		cats[idx].Menus = append(cats[idx].Menus, m)
	}
	return cats, nil
}

func (r *MenuRepository) queryMenus(ctx context.Context, query string, args ...any) ([]models.MenuItem, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil menu: %w", err)
	}
	defer rows.Close()

	menus := []models.MenuItem{}
	for rows.Next() {
		var m models.MenuItem
		var version *int64
		if err := rows.Scan(&m.ID, &m.CategoryID, &m.Name, &m.Price, &m.IsActive,
			&m.SortOrder, &m.CreatedAt, &m.UpdatedAt, &m.RiceOptional, &m.NoRiceDiscount, &version); err != nil {
			return nil, err
		}
		m.ImageURL = imageURL(m.ID, version)
		menus = append(menus, m)
	}
	return menus, rows.Err()
}

func (r *MenuRepository) variantsFor(ctx context.Context, menuIDs []int64, includeInactive bool) (map[int64][]models.MenuVariant, error) {
	result := map[int64][]models.MenuVariant{}
	if len(menuIDs) == 0 {
		return result, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, menu_item_id, name, price, is_active, sort_order
		FROM menu_variants
		WHERE menu_item_id = ANY($1) AND deleted_at IS NULL AND ($2 OR is_active)
		ORDER BY sort_order, id`, menuIDs, includeInactive)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil varian: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var v models.MenuVariant
		if err := rows.Scan(&v.ID, &v.MenuItemID, &v.Name, &v.Price, &v.IsActive, &v.SortOrder); err != nil {
			return nil, err
		}
		result[v.MenuItemID] = append(result[v.MenuItemID], v)
	}
	return result, rows.Err()
}

// ---------------------------------------------------------------- kategori

func (r *MenuRepository) CreateCategory(ctx context.Context, c *models.Category) error {
	if c.Icon == "" {
		c.Icon = models.GuessCategoryIcon(c.Name)
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO categories (name, icon, sort_order)
		VALUES ($1, $2, (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM categories WHERE deleted_at IS NULL))
		RETURNING id, sort_order`, c.Name, c.Icon).Scan(&c.ID, &c.SortOrder)
	if err != nil {
		return fmt.Errorf("gagal menyimpan kategori: %w", err)
	}
	c.Menus = []models.MenuItem{}
	return nil
}

func (r *MenuRepository) UpdateCategory(ctx context.Context, c *models.Category) error {
	err := r.pool.QueryRow(ctx, `
		UPDATE categories SET name = $1, icon = $2, updated_at = now()
		WHERE id = $3 AND deleted_at IS NULL
		RETURNING sort_order`, c.Name, c.Icon, c.ID).Scan(&c.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrCategoryNotFound
	}
	if err != nil {
		return fmt.Errorf("gagal memperbarui kategori: %w", err)
	}
	return nil
}

// DeleteCategory menghapus kategori (soft delete). Kategori yang masih berisi
// menu ditolak agar menu tidak ikut hilang tanpa disadari.
func (r *MenuRepository) DeleteCategory(ctx context.Context, id int64) error {
	var inUse bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM menu_items WHERE category_id = $1 AND deleted_at IS NULL)`, id).
		Scan(&inUse); err != nil {
		return err
	}
	if inUse {
		return ErrCategoryNotEmpty
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE categories SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus kategori: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

// ReorderCategories menyimpan urutan baru. ids harus berisi seluruh kategori aktif.
func (r *MenuRepository) ReorderCategories(ctx context.Context, ids []int64) error {
	return r.reorder(ctx, ids,
		`SELECT id FROM categories WHERE deleted_at IS NULL`,
		`UPDATE categories SET sort_order = $1, updated_at = now() WHERE id = $2`)
}

// ---------------------------------------------------------------- menu

func (r *MenuRepository) categoryExists(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id int64) error {
	var ok bool
	if err := q.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM categories WHERE id = $1 AND deleted_at IS NULL)`, id).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrCategoryNotFound
	}
	return nil
}

func (r *MenuRepository) CreateMenu(ctx context.Context, m *models.MenuItem) error {
	if err := r.categoryExists(ctx, r.pool, m.CategoryID); err != nil {
		return err
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO menu_items (category_id, name, price, rice_optional, no_rice_discount, sort_order)
		VALUES ($1, $2, $3, $4, $5,
			(SELECT COALESCE(MAX(sort_order), 0) + 1 FROM menu_items WHERE category_id = $1 AND deleted_at IS NULL))
		RETURNING id, is_active, sort_order, created_at, updated_at`,
		m.CategoryID, m.Name, m.Price, m.RiceOptional, m.NoRiceDiscount).
		Scan(&m.ID, &m.IsActive, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return fmt.Errorf("gagal menyimpan menu: %w", err)
	}
	m.Variants = []models.MenuVariant{}
	return nil
}

func (r *MenuRepository) FindMenuByID(ctx context.Context, id int64) (*models.MenuItem, error) {
	menus, err := r.queryMenus(ctx, `
		SELECT m.id, m.category_id, m.name, m.price, m.is_active, m.sort_order, m.created_at, m.updated_at,
			m.rice_optional, m.no_rice_discount,
			`+imageVersion+`
		FROM menu_items m WHERE m.id = $1 AND m.deleted_at IS NULL`, id)
	if err != nil {
		return nil, err
	}
	if len(menus) == 0 {
		return nil, ErrMenuItemNotFound
	}
	m := menus[0]
	variants, err := r.variantsFor(ctx, []int64{m.ID}, true)
	if err != nil {
		return nil, err
	}
	m.Variants = variants[m.ID]
	if m.Variants == nil {
		m.Variants = []models.MenuVariant{}
	}
	return &m, nil
}

// UpdateMenu mengubah nama, harga, dan kategori. Menu yang pindah kategori
// ditaruh di urutan paling akhir kategori barunya.
func (r *MenuRepository) UpdateMenu(ctx context.Context, m *models.MenuItem) error {
	if err := r.categoryExists(ctx, r.pool, m.CategoryID); err != nil {
		return err
	}
	err := r.pool.QueryRow(ctx, `
		UPDATE menu_items SET
			name = $1,
			price = $2,
			sort_order = CASE WHEN category_id = $3 THEN sort_order
				ELSE (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM menu_items WHERE category_id = $3 AND deleted_at IS NULL)
			END,
			category_id = $3,
			rice_optional = $5,
			no_rice_discount = $6,
			updated_at = now()
		WHERE id = $4 AND deleted_at IS NULL
		RETURNING is_active, sort_order, created_at, updated_at`,
		m.Name, m.Price, m.CategoryID, m.ID, m.RiceOptional, m.NoRiceDiscount).
		Scan(&m.IsActive, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMenuItemNotFound
	}
	if err != nil {
		return fmt.Errorf("gagal memperbarui menu: %w", err)
	}
	return nil
}

// DeleteMenu menghapus menu beserta variannya (soft delete).
func (r *MenuRepository) DeleteMenu(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		`UPDATE menu_items SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus menu: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMenuItemNotFound
	}
	if _, err := tx.Exec(ctx,
		`UPDATE menu_variants SET deleted_at = now() WHERE menu_item_id = $1 AND deleted_at IS NULL`, id); err != nil {
		return fmt.Errorf("gagal menghapus varian menu: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *MenuRepository) SetMenuActive(ctx context.Context, id int64, active bool) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE menu_items SET is_active = $1, updated_at = now() WHERE id = $2 AND deleted_at IS NULL`, active, id)
	if err != nil {
		return fmt.Errorf("gagal mengubah status menu: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMenuItemNotFound
	}
	return nil
}

// ReorderMenus menyimpan urutan menu di dalam satu kategori.
func (r *MenuRepository) ReorderMenus(ctx context.Context, categoryID int64, ids []int64) error {
	if err := r.categoryExists(ctx, r.pool, categoryID); err != nil {
		return err
	}
	return r.reorder(ctx, ids,
		fmt.Sprintf(`SELECT id FROM menu_items WHERE category_id = %d AND deleted_at IS NULL`, categoryID),
		`UPDATE menu_items SET sort_order = $1, updated_at = now() WHERE id = $2`)
}

// ---------------------------------------------------------------- varian

func (r *MenuRepository) CreateVariant(ctx context.Context, v *models.MenuVariant) error {
	var exists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM menu_items WHERE id = $1 AND deleted_at IS NULL)`, v.MenuItemID).
		Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrMenuItemNotFound
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO menu_variants (menu_item_id, name, price, sort_order)
		VALUES ($1, $2, $3,
			(SELECT COALESCE(MAX(sort_order), 0) + 1 FROM menu_variants WHERE menu_item_id = $1 AND deleted_at IS NULL))
		RETURNING id, is_active, sort_order`,
		v.MenuItemID, v.Name, v.Price).Scan(&v.ID, &v.IsActive, &v.SortOrder)
	if err != nil {
		return fmt.Errorf("gagal menyimpan varian: %w", err)
	}
	return nil
}

func (r *MenuRepository) UpdateVariant(ctx context.Context, v *models.MenuVariant) error {
	err := r.pool.QueryRow(ctx, `
		UPDATE menu_variants SET name = $1, price = $2, updated_at = now()
		WHERE id = $3 AND deleted_at IS NULL
		RETURNING menu_item_id, is_active, sort_order`,
		v.Name, v.Price, v.ID).Scan(&v.MenuItemID, &v.IsActive, &v.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrVariantNotFound
	}
	if err != nil {
		return fmt.Errorf("gagal memperbarui varian: %w", err)
	}
	return nil
}

func (r *MenuRepository) DeleteVariant(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE menu_variants SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus varian: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrVariantNotFound
	}
	return nil
}

func (r *MenuRepository) SetVariantActive(ctx context.Context, id int64, active bool) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE menu_variants SET is_active = $1, updated_at = now() WHERE id = $2 AND deleted_at IS NULL`, active, id)
	if err != nil {
		return fmt.Errorf("gagal mengubah status varian: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrVariantNotFound
	}
	return nil
}

// ---------------------------------------------------------------- bantuan

// reorder memastikan ids berisi tepat semua baris dari currentQuery,
// lalu menulis sort_order 1..n dalam satu transaksi.
func (r *MenuRepository) reorder(ctx context.Context, ids []int64, currentQuery, updateQuery string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, currentQuery)
	if err != nil {
		return err
	}
	current := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		current[id] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	if len(ids) != len(current) {
		return ErrInvalidOrderList
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if !current[id] || seen[id] {
			return ErrInvalidOrderList
		}
		seen[id] = true
	}

	for i, id := range ids {
		if _, err := tx.Exec(ctx, updateQuery, i+1, id); err != nil {
			return fmt.Errorf("gagal menyimpan urutan: %w", err)
		}
	}
	return tx.Commit(ctx)
}

// ---------------------------------------------------------------- foto menu

// imageVersion mengambil waktu ubah foto (detik) sebagai penanda versi URL,
// sehingga browser boleh menyimpan foto lama selamanya tanpa salah tampil.
const imageVersion = `(SELECT EXTRACT(EPOCH FROM i.updated_at)::bigint FROM menu_images i WHERE i.menu_item_id = m.id)`

func imageURL(menuID int64, version *int64) *string {
	if version == nil {
		return nil
	}
	u := fmt.Sprintf("/api/menu/%d/image?v=%d", menuID, *version)
	return &u
}

// SetMenuImage menyimpan atau mengganti foto menu.
func (r *MenuRepository) SetMenuImage(ctx context.Context, menuID int64, contentType string, data []byte) error {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO menu_images (menu_item_id, content_type, data, updated_at)
		SELECT id, $2, $3, clock_timestamp() FROM menu_items WHERE id = $1 AND deleted_at IS NULL
		ON CONFLICT (menu_item_id) DO UPDATE
			SET content_type = EXCLUDED.content_type, data = EXCLUDED.data, updated_at = EXCLUDED.updated_at`,
		menuID, contentType, data)
	if err != nil {
		return fmt.Errorf("gagal menyimpan foto menu: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMenuItemNotFound
	}
	return nil
}

// DeleteMenuImage menghapus foto menu; menu kembali memakai ikon kategori.
func (r *MenuRepository) DeleteMenuImage(ctx context.Context, menuID int64) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM menu_images WHERE menu_item_id = $1`, menuID); err != nil {
		return fmt.Errorf("gagal menghapus foto menu: %w", err)
	}
	return nil
}

// GetMenuImage mengambil foto menu. ErrMenuImageNotFound bila belum ada.
func (r *MenuRepository) GetMenuImage(ctx context.Context, menuID int64) (string, []byte, error) {
	var ct string
	var data []byte
	err := r.pool.QueryRow(ctx,
		`SELECT content_type, data FROM menu_images WHERE menu_item_id = $1`, menuID).Scan(&ct, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrMenuImageNotFound
	}
	if err != nil {
		return "", nil, fmt.Errorf("gagal mengambil foto menu: %w", err)
	}
	return ct, data, nil
}
