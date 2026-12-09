package models

import "time"

// Status pesanan. Nilai di database tetap bahasa Inggris; label UI berbahasa Indonesia.
const (
	StatusPending   = "pending"
	StatusCooking   = "cooking"
	StatusDone      = "done"
	StatusCancelled = "cancelled"

	PaymentCash    = "cash"     // Tunai
	PaymentQRIS    = "qris"     // QRIS
	PaymentNonCash = "non_cash" // data lama sebelum Sprint 2, tidak dipakai lagi
	PaymentGrab    = "grab"

	SourceDineIn   = "dine_in"  // makan di tempat, wajib nomor meja
	SourceTakeaway = "takeaway" // bawa pulang, wajib nama pelanggan
	SourceGrab     = "grab"     // bawa pulang lewat Grab, wajib kode Grab
)

// UndoWindow adalah batas waktu koki boleh menekan "Batalkan langkah" (FR-17).
const UndoWindow = 60 * time.Second

// Detail Item
type OrderItem struct {
	ID           int64  `json:"id"`
	OrderID      int64  `json:"order_id"`
	MenuName     string `json:"menu_name"`
	Quantity     int    `json:"quantity"`
	Note         string `json:"note"`
	MenuItemID   int64  `json:"menu_item_id"`
	VariantID    *int64 `json:"variant_id"`
	VariantName  string `json:"variant_name"`
	WithoutRice  bool   `json:"without_rice"` // dipesan tanpa nasi (harga sudah dipotong)
	PriceAtOrder int    `json:"price_at_order"`
}

// Pesanan
type Order struct {
	ID            int64       `json:"id"`
	QueueNumber   int         `json:"queue_number"`
	OrderDate     string      `json:"order_date"`
	Source        string      `json:"source"`
	GrabOrderID   string      `json:"grab_order_id"`
	TableNumber   string      `json:"table_number"`
	CustomerName  string      `json:"customer_name"`
	Status        string      `json:"status"`
	CancelReason  string      `json:"cancel_reason"`
	IsEdited      bool        `json:"is_edited"`
	CashierID     *int64      `json:"cashier_id"`
	Subtotal      int         `json:"subtotal"`
	Discount      int         `json:"discount"`
	Total         int         `json:"total"`
	PaymentMethod string      `json:"payment_method"`
	AmountPaid    int         `json:"amount_paid"`
	ChangeAmount  int         `json:"change_amount"`
	ConfirmedAt   *time.Time  `json:"confirmed_at"`
	CookingAt     *time.Time  `json:"cooking_at"`
	DoneAt        *time.Time  `json:"done_at"`
	PickedUpAt    *time.Time  `json:"picked_up_at"` // diserahkan ke pelanggan; nil = masih Siap diambil
	CancelledAt   *time.Time  `json:"cancelled_at"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	Items         []OrderItem `json:"items"`
}

// KitchenItem dan KitchenOrder adalah tampilan pesanan untuk koki:
// tanpa nominal uang, karena koki tidak berhak melihat data keuangan (NFR-04).
type KitchenItem struct {
	ID          int64  `json:"id"`
	MenuName    string `json:"menu_name"`
	VariantName string `json:"variant_name"`
	WithoutRice bool   `json:"without_rice"`
	Quantity    int    `json:"quantity"`
	Note        string `json:"note"`
}

type KitchenOrder struct {
	ID           int64         `json:"id"`
	QueueNumber  int           `json:"queue_number"`
	OrderDate    string        `json:"order_date"`
	Source       string        `json:"source"`
	GrabOrderID  string        `json:"grab_order_id"`
	TableNumber  string        `json:"table_number"`
	CustomerName string        `json:"customer_name"`
	Status       string        `json:"status"`
	IsEdited     bool          `json:"is_edited"`
	ConfirmedAt  *time.Time    `json:"confirmed_at"`
	CookingAt    *time.Time    `json:"cooking_at"`
	DoneAt       *time.Time    `json:"done_at"`
	PickedUpAt   *time.Time    `json:"picked_up_at"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	Items        []KitchenItem `json:"items"`
}

// ForKitchen membuang semua nominal uang dari pesanan.
func (o Order) ForKitchen() KitchenOrder {
	items := make([]KitchenItem, len(o.Items))
	for i, it := range o.Items {
		items[i] = KitchenItem{ID: it.ID, MenuName: it.MenuName, VariantName: it.VariantName, WithoutRice: it.WithoutRice, Quantity: it.Quantity, Note: it.Note}
	}
	return KitchenOrder{
		ID: o.ID, QueueNumber: o.QueueNumber, OrderDate: o.OrderDate, Source: o.Source,
		GrabOrderID: o.GrabOrderID, TableNumber: o.TableNumber, CustomerName: o.CustomerName, Status: o.Status, IsEdited: o.IsEdited,
		ConfirmedAt: o.ConfirmedAt, CookingAt: o.CookingAt, DoneAt: o.DoneAt, PickedUpAt: o.PickedUpAt,
		CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt, Items: items,
	}
}

// Paging
type PageMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// Hasil Paging
type OrderListResult struct {
	Data []Order  `json:"data"`
	Meta PageMeta `json:"meta"`
}

// KitchenListResult adalah hasil paging untuk koki.
type KitchenListResult struct {
	Data []KitchenOrder `json:"data"`
	Meta PageMeta       `json:"meta"`
}
