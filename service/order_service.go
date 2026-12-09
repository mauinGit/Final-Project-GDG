package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
)

var (
	ErrEmptyItems        = errors.New("pesanan masih kosong, pilih minimal satu menu")
	ErrInvalidQuantity   = errors.New("jumlah item harus lebih dari nol")
	ErrInvalidStatus     = errors.New("status tidak dikenal")
	ErrIllegalTransition = errors.New("perubahan status tidak diperbolehkan")
	ErrNotEditable       = errors.New("pesanan sudah mulai dimasak, tidak bisa diubah atau dibatalkan")
	ErrInvalidDateFilter = errors.New("format tanggal harus YYYY-MM-DD")
	ErrMenuNotExist      = errors.New("menu yang dipesan tidak ditemukan")
	ErrInsufficientPaid  = errors.New("uang diterima kurang dari total")
	ErrMenuInactive      = errors.New("menu sedang tidak tersedia")
	ErrVariantRequired   = errors.New("pilih varian untuk menu ini")
	ErrRiceNotOptional   = errors.New("menu ini tidak punya pilihan tanpa nasi")
	ErrVariantNotExist   = errors.New("varian yang dipilih tidak tersedia")
	ErrInvalidSource     = errors.New("sumber pesanan tidak dikenal")
	ErrGrabCodeRequired  = errors.New("kode pesanan Grab wajib diisi")
	ErrGrabCodeInvalid   = errors.New("kode pesanan Grab hanya boleh berisi huruf, angka, dan tanda strip (-)")
	ErrInvalidTotal      = errors.New("total pesanan Grab tidak valid")
	ErrCancelReason      = errors.New("tulis alasan pembatalan")
	ErrCancelReasonLong  = errors.New("alasan pembatalan maksimal 200 karakter")
	ErrCustomerTooLong   = errors.New("nama pelanggan maksimal 100 karakter")
	ErrCustomerRequired  = errors.New("nama pelanggan wajib diisi untuk pesanan bawa pulang")
	ErrTableRequired     = errors.New("nomor meja wajib diisi untuk pesanan makan di tempat")
	ErrTableInvalid      = errors.New("nomor meja hanya boleh huruf dan angka, maksimal 10 karakter")
	ErrInvalidPayment    = errors.New("metode pembayaran harus Tunai atau QRIS")
)

const maxOrderTotal = 100_000_000

var (
	grabCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{1,49}$`)
	tablePattern    = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{0,9}$`)
)

type OrderStore interface {
	Create(ctx context.Context, order *models.Order) (*models.Order, error)
	Update(ctx context.Context, order *models.Order) (*models.Order, error)
	FindAll(ctx context.Context, f repository.OrderFilter) ([]models.Order, int, error)
	FindByID(ctx context.Context, id int64) (*models.Order, error)
	Transition(ctx context.Context, id int64, from, to, reason string) (*models.Order, error)
	Undo(ctx context.Context, id int64, window time.Duration) (*models.Order, error)
	SetPickedUp(ctx context.Context, id int64, picked bool) (*models.Order, error)
	FindMenuPrices(ctx context.Context, ids []int64) (map[int64]models.MenuItem, error)
}

type OrderService struct {
	repo OrderStore
}

func NewOrderService(repo OrderStore) *OrderService {
	return &OrderService{repo: repo}
}

// OrderInput menampung isian kasir saat membuat atau mengubah pesanan.
type OrderInput struct {
	Source       string // dine_in (default), takeaway, atau grab
	GrabOrderID  string
	TableNumber  string // wajib untuk dine_in
	CustomerName string // wajib untuk takeaway
	Items        []models.OrderItem
	// PaymentMethod: cash (default) atau qris. Pesanan Grab selalu dibayar lewat Grab.
	PaymentMethod string
	// AmountPaid adalah uang tunai yang diterima. Diabaikan untuk QRIS dan Grab.
	AmountPaid int
	// GrabTotal mengganti total pesanan Grab bila nilainya di aplikasi Grab berbeda (FR-44).
	GrabTotal *int
	CashierID int64
}

// NormalizeGrabCode merapikan kode Grab: tanpa spasi di tepi, huruf besar.
func NormalizeGrabCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func (s *OrderService) CreateOrder(ctx context.Context, in OrderInput) (*models.Order, error) {
	if in.Source == "" {
		in.Source = models.SourceDineIn
	}
	order, err := s.build(ctx, in)
	if err != nil {
		return nil, err
	}
	order.Status = models.StatusPending
	if in.CashierID > 0 {
		id := in.CashierID
		order.CashierID = &id
	}
	return s.repo.Create(ctx, order)
}

// UpdateOrder mengubah pesanan yang masih Menunggu (FR-20). Jenis pesanan tidak bisa diganti.
func (s *OrderService) UpdateOrder(ctx context.Context, id int64, in OrderInput) (*models.Order, error) {
	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.Status != models.StatusPending {
		return nil, ErrNotEditable
	}
	in.Source = current.Source
	order, err := s.build(ctx, in)
	if err != nil {
		return nil, err
	}
	order.ID = id
	updated, err := s.repo.Update(ctx, order)
	if errors.Is(err, repository.ErrOrderNotPending) {
		return nil, ErrNotEditable
	}
	return updated, err
}

// build memvalidasi isian dan menghitung harga dari data menu, bukan dari input kasir.
func (s *OrderService) build(ctx context.Context, in OrderInput) (*models.Order, error) {
	in.CustomerName = strings.TrimSpace(in.CustomerName)
	if len([]rune(in.CustomerName)) > 100 {
		return nil, ErrCustomerTooLong
	}
	if len(in.Items) == 0 {
		return nil, ErrEmptyItems
	}

	order := &models.Order{Source: in.Source, CustomerName: in.CustomerName}
	switch in.Source {
	case models.SourceDineIn:
		order.TableNumber = strings.ToUpper(strings.TrimSpace(in.TableNumber))
		if order.TableNumber == "" {
			return nil, ErrTableRequired
		}
		if !tablePattern.MatchString(order.TableNumber) {
			return nil, ErrTableInvalid
		}
	case models.SourceTakeaway:
		if order.CustomerName == "" {
			return nil, ErrCustomerRequired
		}
	case models.SourceGrab:
		order.PaymentMethod = models.PaymentGrab
		order.GrabOrderID = NormalizeGrabCode(in.GrabOrderID)
		if order.GrabOrderID == "" {
			return nil, ErrGrabCodeRequired
		}
		if !grabCodePattern.MatchString(order.GrabOrderID) {
			return nil, ErrGrabCodeInvalid
		}
	default:
		return nil, ErrInvalidSource
	}

	items, subtotal, err := s.priceItems(ctx, in.Items)
	if err != nil {
		return nil, err
	}
	order.Items = items
	order.Subtotal = subtotal
	order.Total = subtotal

	if in.Source == models.SourceGrab {
		if in.GrabTotal != nil {
			if *in.GrabTotal < 0 || *in.GrabTotal > maxOrderTotal {
				return nil, ErrInvalidTotal
			}
			order.Total = *in.GrabTotal
		}
		return order, nil
	}

	switch in.PaymentMethod {
	case "", models.PaymentCash:
		order.PaymentMethod = models.PaymentCash
		if in.AmountPaid < order.Total {
			return nil, ErrInsufficientPaid
		}
		order.AmountPaid = in.AmountPaid
		order.ChangeAmount = in.AmountPaid - order.Total
	case models.PaymentQRIS:
		order.PaymentMethod = models.PaymentQRIS
		order.AmountPaid = order.Total
	default:
		return nil, ErrInvalidPayment
	}
	return order, nil
}

func (s *OrderService) priceItems(ctx context.Context, input []models.OrderItem) ([]models.OrderItem, int, error) {
	ids := make([]int64, 0, len(input))
	for _, it := range input {
		if it.Quantity <= 0 {
			return nil, 0, ErrInvalidQuantity
		}
		if it.MenuItemID <= 0 {
			return nil, 0, ErrMenuNotExist
		}
		ids = append(ids, it.MenuItemID)
	}

	menus, err := s.repo.FindMenuPrices(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	subtotal := 0
	items := make([]models.OrderItem, len(input))
	for i, it := range input {
		menu, ok := menus[it.MenuItemID]
		if !ok {
			return nil, 0, fmt.Errorf("%w (id: %d)", ErrMenuNotExist, it.MenuItemID)
		}
		if !menu.IsActive {
			return nil, 0, fmt.Errorf("%w: %s", ErrMenuInactive, menu.Name)
		}

		price := menu.Price
		var variantID *int64
		variantName := ""
		activeVariants := 0
		for _, v := range menu.Variants {
			if v.IsActive {
				activeVariants++
			}
		}
		if it.VariantID != nil && *it.VariantID > 0 {
			var chosen *models.MenuVariant
			for vi := range menu.Variants {
				if menu.Variants[vi].ID == *it.VariantID {
					chosen = &menu.Variants[vi]
					break
				}
			}
			if chosen == nil || !chosen.IsActive {
				return nil, 0, fmt.Errorf("%w (%s)", ErrVariantNotExist, menu.Name)
			}
			price = chosen.EffectivePrice(menu.Price)
			id := chosen.ID
			variantID = &id
			variantName = chosen.Name
		} else if activeVariants > 0 {
			return nil, 0, fmt.Errorf("%w: %s", ErrVariantRequired, menu.Name)
		}

		// Tanpa nasi: hanya untuk menu yang punya pilihan itu; harga dipotong, tidak pernah di bawah nol.
		if it.WithoutRice {
			if !menu.RiceOptional {
				return nil, 0, fmt.Errorf("%w: %s", ErrRiceNotOptional, menu.Name)
			}
			price -= menu.NoRiceDiscount
			if price < 0 {
				price = 0
			}
		}

		items[i] = models.OrderItem{
			MenuItemID:   menu.ID,
			MenuName:     menu.Name,   // snapshot nama
			VariantID:    variantID,   //
			VariantName:  variantName, // snapshot nama varian
			WithoutRice:  it.WithoutRice,
			PriceAtOrder: price, // snapshot harga
			Quantity:     it.Quantity,
			Note:         strings.TrimSpace(it.Note),
		}
		subtotal += price * it.Quantity
	}
	if subtotal > maxOrderTotal {
		return nil, 0, ErrInvalidTotal
	}
	return items, subtotal, nil
}

func (s *OrderService) ListOrders(ctx context.Context, f repository.OrderFilter) (*models.OrderListResult, error) {
	if f.Status != "" && !isValidStatus(f.Status) {
		return nil, ErrInvalidStatus
	}
	if f.Source != "" && f.Source != models.SourceDineIn && f.Source != models.SourceTakeaway && f.Source != models.SourceGrab {
		return nil, ErrInvalidSource
	}
	for _, d := range []string{f.Date, f.From, f.To} {
		if d == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return nil, ErrInvalidDateFilter
		}
	}

	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = 10
	}
	if f.Limit > 100 {
		f.Limit = 100
	}

	orders, totalItems, err := s.repo.FindAll(ctx, f)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = (totalItems + f.Limit - 1) / f.Limit
	}

	return &models.OrderListResult{
		Data: orders,
		Meta: models.PageMeta{Page: f.Page, Limit: f.Limit, TotalItems: totalItems, TotalPages: totalPages},
	}, nil
}

func (s *OrderService) GetOrder(ctx context.Context, id int64) (*models.Order, error) {
	return s.repo.FindByID(ctx, id)
}

// UpdateStatus dipakai koki: Menunggu → Sedang Dimasak → Selesai, tanpa lompatan.
func (s *OrderService) UpdateStatus(ctx context.Context, id int64, newStatus string) (*models.Order, error) {
	if !isValidStatus(newStatus) {
		return nil, ErrInvalidStatus
	}
	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !isAllowedTransition(current.Status, newStatus) {
		return nil, ErrIllegalTransition
	}
	return s.repo.Transition(ctx, id, current.Status, newStatus, "")
}

// UndoStatus membatalkan langkah terakhir koki bila masih dalam batas waktu (FR-17).
func (s *OrderService) UndoStatus(ctx context.Context, id int64) (*models.Order, error) {
	return s.repo.Undo(ctx, id, models.UndoWindow)
}

// CancelOrder dipakai kasir, hanya selama pesanan masih Menunggu, dengan alasan singkat (FR-21).
func (s *OrderService) CancelOrder(ctx context.Context, id int64, reason string) (*models.Order, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, ErrCancelReason
	}
	if len([]rune(reason)) > 200 {
		return nil, ErrCancelReasonLong
	}
	o, err := s.repo.Transition(ctx, id, models.StatusPending, models.StatusCancelled, reason)
	if errors.Is(err, repository.ErrStatusChanged) {
		return nil, ErrNotEditable
	}
	return o, err
}

// MarkPickedUp menandai pesanan Selesai sudah diserahkan ke pelanggan (atau membatalkan tandanya),
// sehingga hilang dari daftar "Siap diambil". Hanya untuk pesanan berstatus Selesai.
func (s *OrderService) MarkPickedUp(ctx context.Context, id int64, picked bool) (*models.Order, error) {
	return s.repo.SetPickedUp(ctx, id, picked)
}

func isValidStatus(status string) bool {
	switch status {
	case models.StatusPending, models.StatusCooking, models.StatusDone, models.StatusCancelled:
		return true
	default:
		return false
	}
}

func isAllowedTransition(from, to string) bool {
	switch from {
	case models.StatusPending:
		// Pembatalan hanya lewat CancelOrder (khusus kasir), bukan lewat ubah status oleh koki.
		return to == models.StatusCooking
	case models.StatusCooking:
		return to == models.StatusDone
	default:
		return false
	}
}
