package models

import (
	"regexp"
	"strings"
	"time"
)

// Ikon kategori dipakai sebagai gambar cadangan untuk menu yang tidak punya foto.
const (
	IconMakanan = "makanan" // ayam goreng
	IconMinuman = "minuman" // botol
	IconSnack   = "snack"   // kentang goreng
)

var CategoryIcons = []string{IconMakanan, IconMinuman, IconSnack}

var (
	drinkWords = regexp.MustCompile(`minum|drink|jus|juice|kopi|coffee|teh|tea|^es |es|susu|soda`)
	snackWords = regexp.MustCompile(`snack|camilan|cemilan|gorengan|kentang|jajan|cemil|dessert|pencuci`)
)

// GuessCategoryIcon menebak ikon dari nama kategori, misal "Minuman" → minuman.
func GuessCategoryIcon(name string) string {
	n := strings.ToLower(name)
	switch {
	case drinkWords.MatchString(n):
		return IconMinuman
	case snackWords.MatchString(n):
		return IconSnack
	}
	return IconMakanan
}

type Category struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Icon      string     `json:"icon"`
	SortOrder int        `json:"sort_order"`
	Menus     []MenuItem `json:"menus"`
}

type MenuItem struct {
	ID         int64   `json:"id"`
	CategoryID int64   `json:"category_id"`
	Name       string  `json:"name"`
	Price      int     `json:"price"`
	IsActive   bool    `json:"is_active"`
	SortOrder  int     `json:"sort_order"`
	ImageURL   *string `json:"image_url"` // nil bila belum ada foto
	// RiceOptional: kasir boleh memesan menu ini tanpa nasi; harganya dipotong NoRiceDiscount.
	RiceOptional   bool          `json:"rice_optional"`
	NoRiceDiscount int           `json:"no_rice_discount"`
	Variants       []MenuVariant `json:"variants"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type MenuVariant struct {
	ID         int64  `json:"id"`
	MenuItemID int64  `json:"menu_item_id"`
	Name       string `json:"name"`
	Price      *int   `json:"price"` // nil berarti mengikuti harga menu
	IsActive   bool   `json:"is_active"`
	SortOrder  int    `json:"sort_order"`
}

// EffectivePrice mengembalikan harga varian, atau harga menu bila varian tidak punya harga sendiri.
func (v MenuVariant) EffectivePrice(menuPrice int) int {
	if v.Price != nil {
		return *v.Price
	}
	return menuPrice
}
