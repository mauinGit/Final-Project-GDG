package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"FinalProjectBE/models"
)

var ErrExpenseNotFound = errors.New("pengeluaran tidak ditemukan")

type ExpenseRepository struct {
	db *pgxpool.Pool
}

func NewExpenseRepository(db *pgxpool.Pool) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

const expenseColumns = `id, expense_date::text, category, description, amount, user_id, created_at, updated_at`

func scanExpense(row pgx.Row) (*models.Expense, error) {
	var e models.Expense
	err := row.Scan(&e.ID, &e.ExpenseDate, &e.Category, &e.Description, &e.Amount, &e.UserID, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrExpenseNotFound
	}
	return &e, err
}

// List mengambil pengeluaran dari `from` sampai `to` (inklusif), terbaru di atas.
func (r *ExpenseRepository) List(ctx context.Context, from, to time.Time) ([]models.Expense, error) {
	rows, err := r.db.Query(ctx, `SELECT `+expenseColumns+` FROM expenses
		WHERE expense_date BETWEEN $1::date AND $2::date
		ORDER BY expense_date DESC, id DESC`, from.Format(dateLayout), to.Format(dateLayout))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Expense{}
	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *e)
	}
	return out, rows.Err()
}

func (r *ExpenseRepository) Create(ctx context.Context, e *models.Expense) (*models.Expense, error) {
	return scanExpense(r.db.QueryRow(ctx, `
		INSERT INTO expenses (expense_date, category, description, amount, user_id)
		VALUES ($1::date, $2, $3, $4, $5)
		RETURNING `+expenseColumns, e.ExpenseDate, e.Category, e.Description, e.Amount, e.UserID))
}

func (r *ExpenseRepository) Update(ctx context.Context, e *models.Expense) (*models.Expense, error) {
	return scanExpense(r.db.QueryRow(ctx, `
		UPDATE expenses SET expense_date = $2::date, category = $3, description = $4, amount = $5, updated_at = now()
		WHERE id = $1
		RETURNING `+expenseColumns, e.ID, e.ExpenseDate, e.Category, e.Description, e.Amount))
}

func (r *ExpenseRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM expenses WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrExpenseNotFound
	}
	return nil
}
