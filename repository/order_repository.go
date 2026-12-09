package repository

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"FinalProjectBE/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrOrderNotFound   = errors.New("pesanan tidak ditemukan")
	ErrOrderNotPending = errors.New("pesanan sudah diproses dapur")
	ErrStatusChanged   = errors.New("status pesanan sudah berubah")
	ErrUndoExpired     = errors.New("batas waktu membatalkan langkah sudah lewat")
	ErrGrabCodeTaken   = errors.New("kode pesanan Grab sudah pernah dipakai")
	ErrOrderNotDone    = errors.New("pesanan belum selesai dimasak")
)

// queueLockKey menjaga agar dua kasir yang menyimpan bersamaan tidak mendapat nomor yang sama.
const queueLockKey = 7210532

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

const orderColumns = `id, queue_number, order_date::text, source, COALESCE(grab_order_id, ''),
	COALESCE(table_number, ''), COALESCE(customer_name, ''), status, COALESCE(cancel_reason, ''), is_edited, cashier_id,
	subtotal, discount, total, payment_method, amount_paid, change_amount,
	confirmed_at, cooking_at, done_at, cancelled_at, created_at, updated_at, picked_up_at`

func scanOrder(row pgx.Row) (*models.Order, error) {
	var o models.Order
	o.Items = []models.OrderItem{}
	err := row.Scan(&o.ID, &o.QueueNumber, &o.OrderDate, &o.Source, &o.GrabOrderID,
		&o.TableNumber, &o.CustomerName, &o.Status, &o.CancelReason, &o.IsEdited, &o.CashierID,
		&o.Subtotal, &o.Discount, &o.Total, &o.PaymentMethod, &o.AmountPaid, &o.ChangeAmount,
		&o.ConfirmedAt, &o.CookingAt, &o.DoneAt, &o.CancelledAt, &o.CreatedAt, &o.UpdatedAt, &o.PickedUpAt)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func isGrabCodeConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "idx_orders_grab_order_id"
}

// Create menyimpan pesanan beserta item-itemnya dalam satu transaksi.
// Nomor pesanan dan tanggal (WIB) ditentukan di sini, di bawah kunci, agar tidak kembar.
func (r *OrderRepository) Create(ctx context.Context, order *models.Order) (*models.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, queueLockKey); err != nil {
		return nil, err
	}

	row := tx.QueryRow(ctx, `
		WITH today AS (SELECT (now() AT TIME ZONE 'Asia/Jakarta')::date AS d)
		INSERT INTO orders
		  (queue_number, order_date, source, grab_order_id, customer_name, status,
		   subtotal, discount, total, payment_method, amount_paid, change_amount, cashier_id, table_number)
		SELECT COALESCE((SELECT MAX(queue_number) FROM orders WHERE order_date = today.d), 0) + 1,
		       today.d, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		FROM today
		RETURNING `+orderColumns,
		order.Source, nullable(order.GrabOrderID), nullable(order.CustomerName), order.Status,
		order.Subtotal, order.Discount, order.Total,
		order.PaymentMethod, order.AmountPaid, order.ChangeAmount, order.CashierID, nullable(order.TableNumber))
	saved, err := scanOrder(row)
	if err != nil {
		if isGrabCodeConflict(err) {
			return nil, ErrGrabCodeTaken
		}
		return nil, err
	}

	if err := insertItems(ctx, tx, saved.ID, order.Items); err != nil {
		return nil, err
	}
	saved.Items = order.Items

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return saved, nil
}

func insertItems(ctx context.Context, tx pgx.Tx, orderID int64, items []models.OrderItem) error {
	query := `INSERT INTO order_items
	            (order_id, menu_item_id, menu_name, variant_id, variant_name, quantity, note, price_at_order, without_rice)
	          VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, NULLIF($7, ''), $8, $9)
	          RETURNING id`
	for i := range items {
		items[i].OrderID = orderID
		it := items[i]
		if err := tx.QueryRow(ctx, query,
			orderID, it.MenuItemID, it.MenuName, it.VariantID, it.VariantName,
			it.Quantity, it.Note, it.PriceAtOrder, it.WithoutRice).Scan(&items[i].ID); err != nil {
			return err
		}
	}
	return nil
}

// Update mengganti isi pesanan yang masih Menunggu (FR-20) dan menandainya "Diubah".
func (r *OrderRepository) Update(ctx context.Context, order *models.Order) (*models.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		UPDATE orders
		SET customer_name = $2, grab_order_id = $3, subtotal = $4, discount = $5, total = $6,
		    amount_paid = $7, change_amount = $8, table_number = $9, payment_method = $10,
		    is_edited = true, updated_at = now()
		WHERE id = $1 AND status = 'pending'
		RETURNING `+orderColumns,
		order.ID, nullable(order.CustomerName), nullable(order.GrabOrderID),
		order.Subtotal, order.Discount, order.Total, order.AmountPaid, order.ChangeAmount,
		nullable(order.TableNumber), order.PaymentMethod)
	saved, err := scanOrder(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, r.whyNotChanged(ctx, order.ID, ErrOrderNotPending)
		}
		if isGrabCodeConflict(err) {
			return nil, ErrGrabCodeTaken
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM order_items WHERE order_id = $1`, order.ID); err != nil {
		return nil, err
	}
	if err := insertItems(ctx, tx, saved.ID, order.Items); err != nil {
		return nil, err
	}
	saved.Items = order.Items

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return saved, nil
}

// whyNotChanged membedakan pesanan yang tidak ada dari pesanan yang statusnya sudah berubah.
func (r *OrderRepository) whyNotChanged(ctx context.Context, id int64, otherwise error) error {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM orders WHERE id = $1)`, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrOrderNotFound
	}
	return otherwise
}

// SetPickedUp menandai pesanan Selesai sudah diambil pelanggan (picked=true) atau membatalkan tanda itu.
func (r *OrderRepository) SetPickedUp(ctx context.Context, id int64, picked bool) (*models.Order, error) {
	o, err := scanOrder(r.db.QueryRow(ctx, `
		UPDATE orders SET
		  picked_up_at = CASE WHEN $2 THEN COALESCE(picked_up_at, now()) ELSE NULL END,
		  updated_at = now()
		WHERE id = $1 AND status = 'done'
		RETURNING `+orderColumns, id, picked))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, r.whyNotChanged(ctx, id, ErrOrderNotDone)
	}
	if err != nil {
		return nil, err
	}
	return o, r.attachItems(ctx, []*models.Order{o})
}

// Transition memindahkan status dari `from` ke `to` secara atomik dan mencatat waktunya.
// Jika status sudah bukan `from` (misalnya kasir dan koki menekan bersamaan), hasilnya ErrStatusChanged.
func (r *OrderRepository) Transition(ctx context.Context, id int64, from, to, reason string) (*models.Order, error) {
	var stamp string
	switch to {
	case models.StatusCooking:
		stamp = "cooking_at = now(),"
	case models.StatusDone:
		stamp = "done_at = now(),"
	case models.StatusCancelled:
		stamp = "cancelled_at = now(), cancel_reason = $4,"
	default:
		return nil, fmt.Errorf("status tujuan tidak dikenal: %s", to)
	}

	args := []any{id, from, to}
	if to == models.StatusCancelled {
		args = append(args, reason)
	}
	row := r.db.QueryRow(ctx, `
		UPDATE orders SET `+stamp+` status = $3, updated_at = now()
		WHERE id = $1 AND status = $2
		RETURNING `+orderColumns, args...)
	o, err := scanOrder(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, r.whyNotChanged(ctx, id, ErrStatusChanged)
		}
		return nil, err
	}
	return o, r.attachItems(ctx, []*models.Order{o})
}

// Undo mengembalikan satu langkah status yang baru saja ditekan koki (FR-17).
func (r *OrderRepository) Undo(ctx context.Context, id int64, window time.Duration) (*models.Order, error) {
	secs := window.Seconds()
	row := r.db.QueryRow(ctx, `
		UPDATE orders SET
		  status     = CASE status WHEN 'cooking' THEN 'pending' ELSE 'cooking' END,
		  cooking_at = CASE status WHEN 'cooking' THEN NULL ELSE cooking_at END,
		  done_at    = NULL,
		  picked_up_at = NULL,
		  updated_at = now()
		WHERE id = $1 AND (
		  (status = 'cooking' AND cooking_at > now() - make_interval(secs => $2)) OR
		  (status = 'done'    AND done_at    > now() - make_interval(secs => $2))
		)
		RETURNING `+orderColumns, id, secs)
	o, err := scanOrder(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, r.whyNotChanged(ctx, id, ErrUndoExpired)
		}
		return nil, err
	}
	return o, r.attachItems(ctx, []*models.Order{o})
}

type OrderFilter struct {
	Status string
	Date   string
	// From dan To (YYYY-MM-DD, inklusif) membatasi rentang tanggal pesanan.
	From   string
	To     string
	Source string
	// Search mencari nomor pesanan (mis. "12" atau "#012"), Kode Pesanan Grab,
	// nama pelanggan, atau nomor meja.
	Search string
	// Ready hanya mengambil pesanan Selesai yang belum diambil pelanggan.
	Ready bool
	// Active hanya mengambil pesanan Menunggu dan Sedang Dimasak,
	// diurutkan dari yang paling lama (FIFO) untuk antrean dapur.
	Active bool
	Page   int
	Limit  int
}

func likePattern(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.ToUpper(s))
	return "%" + s + "%"
}

// tablePrefix menangkap "Meja 7", "meja7", atau "MJ 7" agar cukup nomor mejanya yang dicari.
var tablePrefix = regexp.MustCompile(`(?i)^(meja|mj)\s*`)

// searchCond menyusun syarat pencarian: nomor pesanan ("12" / "#012"), nomor meja ("7" / "Meja 7"),
// nama pelanggan, Kode Grab, atau nama menu di dalam pesanan. Huruf besar/kecil tidak berpengaruh.
func searchCond(q string, n *int, args *[]any) string {
	arg := func(v any) string {
		*args = append(*args, v)
		*n++
		return fmt.Sprintf("$%d", *n-1)
	}

	if m := tablePrefix.FindString(q); m != "" && len(q) > len(m) {
		return "UPPER(table_number) = UPPER(" + arg(strings.TrimSpace(q[len(m):])) + ")"
	}

	like := arg(likePattern(q))
	conds := []string{
		"UPPER(grab_order_id) LIKE " + like,
		"UPPER(customer_name) LIKE " + like,
		"UPPER(table_number) = UPPER(" + arg(q) + ")",
		"EXISTS (SELECT 1 FROM order_items oi WHERE oi.order_id = orders.id AND UPPER(oi.menu_name) LIKE " + like + ")",
	}
	num := strings.TrimLeft(strings.TrimPrefix(q, "#"), "0")
	if v, err := strconv.Atoi(num); err == nil && v > 0 && len(num) <= 5 {
		conds = append([]string{"queue_number = " + arg(v)}, conds...)
	}
	return strings.Join(conds, " OR ")
}

func (r *OrderRepository) FindAll(ctx context.Context, f OrderFilter) ([]models.Order, int, error) {
	where := " WHERE 1=1"
	args := []interface{}{}
	n := 1
	add := func(cond string, v any) {
		where += fmt.Sprintf(" AND "+cond, n)
		args = append(args, v)
		n++
	}

	if f.Status != "" {
		add("status = $%d", f.Status)
	}
	if f.Date != "" {
		add("order_date = $%d::date", f.Date)
	}
	if f.From != "" {
		add("order_date >= $%d::date", f.From)
	}
	if f.To != "" {
		add("order_date <= $%d::date", f.To)
	}
	if f.Source != "" {
		add("source = $%d", f.Source)
	}
	if q := strings.TrimSpace(f.Search); q != "" {
		where += " AND (" + searchCond(q, &n, &args) + ")"
	}
	if f.Active {
		where += " AND status IN ('pending', 'cooking')"
	}
	if f.Ready {
		where += " AND status = 'done' AND picked_up_at IS NULL"
	}

	order := " ORDER BY created_at DESC, id DESC"
	switch {
	case f.Active:
		order = " ORDER BY created_at ASC, id ASC"
	case f.Status == models.StatusDone:
		order = " ORDER BY COALESCE(done_at, updated_at) DESC, id DESC"
	}

	var totalItems int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM orders`+where, args...).Scan(&totalItems); err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.Limit
	query := `SELECT ` + orderColumns + ` FROM orders` + where + order +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", n, n+1)
	args = append(args, f.Limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	ptrs := []*models.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		ptrs = append(ptrs, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if err := r.attachItems(ctx, ptrs); err != nil {
		return nil, 0, err
	}
	orders := make([]models.Order, len(ptrs))
	for i, p := range ptrs {
		orders[i] = *p
	}
	return orders, totalItems, nil
}

// attachItems memuat item untuk sekumpulan pesanan dengan satu query.
func (r *OrderRepository) attachItems(ctx context.Context, orders []*models.Order) error {
	if len(orders) == 0 {
		return nil
	}
	index := make(map[int64]*models.Order, len(orders))
	ids := make([]int64, len(orders))
	for i, o := range orders {
		index[o.ID] = o
		ids[i] = o.ID
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, order_id, COALESCE(menu_item_id, 0), menu_name, variant_id,
		       COALESCE(variant_name, ''), quantity, COALESCE(note, ''), price_at_order, without_rice
		FROM order_items WHERE order_id = ANY($1) ORDER BY id`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var it models.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.MenuItemID, &it.MenuName,
			&it.VariantID, &it.VariantName, &it.Quantity, &it.Note, &it.PriceAtOrder, &it.WithoutRice); err != nil {
			return err
		}
		o := index[it.OrderID]
		o.Items = append(o.Items, it)
	}
	return rows.Err()
}

func (r *OrderRepository) FindByID(ctx context.Context, id int64) (*models.Order, error) {
	o, err := scanOrder(r.db.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return o, r.attachItems(ctx, []*models.Order{o})
}

// FindMenuPrices mengambil menu yang belum dihapus beserta seluruh variannya
// (termasuk yang nonaktif, agar service bisa memberi pesan yang tepat).
func (r *OrderRepository) FindMenuPrices(ctx context.Context, ids []int64) (map[int64]models.MenuItem, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, price, is_active, rice_optional, no_rice_discount
		 FROM menu_items WHERE id = ANY($1) AND deleted_at IS NULL`, ids)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]models.MenuItem)
	for rows.Next() {
		var m models.MenuItem
		if err := rows.Scan(&m.ID, &m.Name, &m.Price, &m.IsActive, &m.RiceOptional, &m.NoRiceDiscount); err != nil {
			rows.Close()
			return nil, err
		}
		m.Variants = []models.MenuVariant{}
		result[m.ID] = m
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	vrows, err := r.db.Query(ctx,
		`SELECT id, menu_item_id, name, price, is_active, sort_order
		 FROM menu_variants WHERE menu_item_id = ANY($1) AND deleted_at IS NULL
		 ORDER BY sort_order, id`, ids)
	if err != nil {
		return nil, err
	}
	defer vrows.Close()
	for vrows.Next() {
		var v models.MenuVariant
		if err := vrows.Scan(&v.ID, &v.MenuItemID, &v.Name, &v.Price, &v.IsActive, &v.SortOrder); err != nil {
			return nil, err
		}
		if m, ok := result[v.MenuItemID]; ok {
			m.Variants = append(m.Variants, v)
			result[v.MenuItemID] = m
		}
	}
	return result, vrows.Err()
}
