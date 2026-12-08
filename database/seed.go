package database

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"FinalProjectBE/models"
	"FinalProjectBE/utils"
)

// SeedConfig berisi akun awal. Kata sandinya wajib diganti saat serah terima.
type SeedConfig struct {
	KasirUsername string
	KasirPassword string
	KokiUsername  string
	KokiPassword  string
}

type seedMenu struct {
	name     string
	price    int
	variants []string // nama varian; harga varian mengikuti harga menu
}

type seedCategory struct {
	name  string
	menus []seedMenu
}

// Contoh menu Kedai Mang Robin. Harga hanya contoh, silakan diubah lewat halaman Kelola Menu.
var sampleMenu = []seedCategory{
	{name: "Ayam", menus: []seedMenu{
		{name: "Ayam Spicy", price: 15000, variants: []string{"Level 1", "Level 2", "Level 3"}},
	}},
	{name: "Kwetiau", menus: []seedMenu{
		{name: "Kwetiau Nyemek", price: 15000},
		{name: "Kwetiau Goreng", price: 15000},
	}},
	{name: "Minuman", menus: []seedMenu{
		{name: "Es Teh Manis", price: 4000},
		{name: "Es Jeruk", price: 5000},
		{name: "Air Mineral", price: 4000},
	}},
}

func runSeed(ctx context.Context, tx pgx.Tx, cfg SeedConfig) error {
	accounts := []struct {
		username, name, password, role string
	}{
		{cfg.KasirUsername, "Kasir", cfg.KasirPassword, "kasir"},
		{cfg.KokiUsername, "Koki", cfg.KokiPassword, "koki"},
	}

	// Akun hanya dibuat kalau belum ada satu pun akun untuk peran itu.
	for _, a := range accounts {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE role = $1)`, a.role).Scan(&exists); err != nil {
			return fmt.Errorf("seed: gagal memeriksa akun %s: %w", a.role, err)
		}
		if exists {
			continue
		}
		hash, err := utils.HashPassword(a.password)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO users (username, name, password_hash, role) VALUES ($1, $2, $3, $4)`,
			a.username, a.name, hash, a.role); err != nil {
			return fmt.Errorf("seed: gagal membuat akun %s: %w", a.role, err)
		}
		slog.Info("seed: akun dibuat", "username", a.username, "peran", a.role)
	}

	// Contoh menu hanya diisi kalau database menu masih kosong sama sekali.
	var hasMenu bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM categories) OR EXISTS(SELECT 1 FROM menu_items)`).Scan(&hasMenu); err != nil {
		return fmt.Errorf("seed: gagal memeriksa menu: %w", err)
	}
	if hasMenu {
		return nil
	}

	for ci, cat := range sampleMenu {
		var catID int64
		if err := tx.QueryRow(ctx,
			`INSERT INTO categories (name, icon, sort_order) VALUES ($1, $2, $3) RETURNING id`,
			cat.name, models.GuessCategoryIcon(cat.name), ci+1).Scan(&catID); err != nil {
			return fmt.Errorf("seed: gagal membuat kategori %s: %w", cat.name, err)
		}
		for mi, m := range cat.menus {
			var menuID int64
			if err := tx.QueryRow(ctx,
				`INSERT INTO menu_items (category_id, name, price, sort_order) VALUES ($1, $2, $3, $4) RETURNING id`,
				catID, m.name, m.price, mi+1).Scan(&menuID); err != nil {
				return fmt.Errorf("seed: gagal membuat menu %s: %w", m.name, err)
			}
			for vi, v := range m.variants {
				if _, err := tx.Exec(ctx,
					`INSERT INTO menu_variants (menu_item_id, name, sort_order) VALUES ($1, $2, $3)`,
					menuID, v, vi+1); err != nil {
					return fmt.Errorf("seed: gagal membuat varian %s: %w", v, err)
				}
			}
		}
	}
	slog.Info("seed: contoh menu dibuat")
	return nil
}
