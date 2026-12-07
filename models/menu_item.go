package models

import "time"

type Category struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	SortOrder int        `json:"sort_order"`
	Menus     []MenuItem `json:"menus"`
}

type MenuItem struct {
	ID         int64         `json:"id"`
	CategoryID int64         `json:"category_id"`
	Name       string        `json:"name"`
	Price      int           `json:"price"`
	IsActive   bool          `json:"is_active"`
	SortOrder  int           `json:"sort_order"`
	Variants   []MenuVariant `json:"variants"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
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
