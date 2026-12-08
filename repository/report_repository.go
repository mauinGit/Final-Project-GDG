package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"FinalProjectBE/models"
)

type ReportRepository struct {
	db *pgxpool.Pool
}

func NewReportRepository(db *pgxpool.Pool) *ReportRepository {
	return &ReportRepository{db: db}
}

const dateLayout = "2006-01-02"

// Days merekap setiap tanggal dari `from` sampai `to` (inklusif), termasuk hari tanpa transaksi.
// Pemasukan = total pesanan yang tidak dibatalkan (FR-50); laba/rugi = pemasukan − pengeluaran.
func (r *ReportRepository) Days(ctx context.Context, from, to time.Time) ([]models.DaySummary, error) {
	rows, err := r.db.Query(ctx, `
		WITH days AS (
			SELECT d::date AS d FROM generate_series($1::date, $2::date, interval '1 day') AS d
		),
		o AS (
			SELECT order_date AS d,
			       COUNT(*)                                    AS n,
			       COUNT(*) FILTER (WHERE source = 'dine_in')  AS n_dine,
			       COUNT(*) FILTER (WHERE source = 'grab')     AS n_grab,
			       SUM(total)                                  AS inc,
			       SUM(total) FILTER (WHERE source = 'dine_in') AS inc_dine,
			       SUM(total) FILTER (WHERE source = 'grab')    AS inc_grab,
			       SUM(total) FILTER (WHERE payment_method = 'cash') AS inc_cash,
			       SUM(total) FILTER (WHERE payment_method = 'qris') AS inc_qris
			FROM orders
			WHERE order_date BETWEEN $1::date AND $2::date AND status <> 'cancelled'
			GROUP BY order_date
		),
		e AS (
			SELECT expense_date AS d, SUM(amount) AS amt
			FROM expenses
			WHERE expense_date BETWEEN $1::date AND $2::date
			GROUP BY expense_date
		)
		SELECT days.d::text,
		       COALESCE(o.n, 0), COALESCE(o.n_dine, 0), COALESCE(o.n_grab, 0),
		       COALESCE(o.inc, 0), COALESCE(o.inc_dine, 0), COALESCE(o.inc_grab, 0),
		       COALESCE(o.inc_cash, 0), COALESCE(o.inc_qris, 0),
		       COALESCE(e.amt, 0)
		FROM days
		LEFT JOIN o ON o.d = days.d
		LEFT JOIN e ON e.d = days.d
		ORDER BY days.d`,
		from.Format(dateLayout), to.Format(dateLayout))
	if err != nil {
		return nil, fmt.Errorf("gagal merekap harian: %w", err)
	}
	defer rows.Close()

	out := []models.DaySummary{}
	for rows.Next() {
		var s models.DaySummary
		if err := rows.Scan(&s.Date, &s.Orders, &s.OrdersDineIn, &s.OrdersGrab,
			&s.Income, &s.IncomeDineIn, &s.IncomeGrab, &s.IncomeCash, &s.IncomeQRIS, &s.Expenses); err != nil {
			return nil, err
		}
		s.Profit = s.Income - s.Expenses
		out = append(out, s)
	}
	return out, rows.Err()
}

// CancelledCount menghitung pesanan batal dalam periode.
func (r *ReportRepository) CancelledCount(ctx context.Context, from, to time.Time) (int, error) {
	var n int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM orders WHERE order_date BETWEEN $1::date AND $2::date AND status = 'cancelled'`,
		from.Format(dateLayout), to.Format(dateLayout)).Scan(&n)
	return n, err
}

// ExpensesByCategory menjumlahkan pengeluaran per kategori. Semua kategori selalu ada.
func (r *ReportRepository) ExpensesByCategory(ctx context.Context, from, to time.Time) (map[string]int, error) {
	out := map[string]int{}
	for _, c := range models.ExpenseCategories {
		out[c] = 0
	}
	rows, err := r.db.Query(ctx, `
		SELECT category, SUM(amount) FROM expenses
		WHERE expense_date BETWEEN $1::date AND $2::date
		GROUP BY category`, from.Format(dateLayout), to.Format(dateLayout))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c string
		var amt int
		if err := rows.Scan(&c, &amt); err != nil {
			return nil, err
		}
		out[c] = amt
	}
	return out, rows.Err()
}

// TopItems mengambil menu terlaris (per menu + varian) dalam periode (FR-55).
func (r *ReportRepository) TopItems(ctx context.Context, from, to time.Time, limit int) ([]models.TopItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT COALESCE(oi.menu_item_id, 0), oi.menu_name, COALESCE(oi.variant_name, ''),
		       SUM(oi.quantity) AS qty_sold,
		       SUM(oi.quantity * oi.price_at_order) AS revenue
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE o.order_date BETWEEN $1::date AND $2::date
		  AND o.status <> 'cancelled'
		GROUP BY 1, 2, 3
		ORDER BY qty_sold DESC, revenue DESC, 2
		LIMIT $3`, from.Format(dateLayout), to.Format(dateLayout), limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil menu terlaris: %w", err)
	}
	defer rows.Close()

	items := make([]models.TopItem, 0)
	for rows.Next() {
		var it models.TopItem
		if err := rows.Scan(&it.MenuItemID, &it.MenuName, &it.VariantName, &it.QuantitySold, &it.Revenue); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}
