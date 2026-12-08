package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"FinalProjectBE/models"
)

var (
	ErrExpenseDate        = errors.New("tanggal pengeluaran tidak valid")
	ErrExpenseFuture      = errors.New("tanggal pengeluaran tidak boleh setelah hari ini")
	ErrExpenseCategory    = errors.New("pilih kategori: Bahan Baku, Operasional, atau Lainnya")
	ErrExpenseDescription = errors.New("keterangan wajib diisi, maksimal 200 karakter")
	ErrExpenseAmount      = errors.New("nominal harus lebih dari Rp0 dan maksimal Rp100.000.000")
)

type ExpenseStore interface {
	List(ctx context.Context, from, to time.Time) ([]models.Expense, error)
	Create(ctx context.Context, e *models.Expense) (*models.Expense, error)
	Update(ctx context.Context, e *models.Expense) (*models.Expense, error)
	Delete(ctx context.Context, id int64) error
}

type ExpenseService struct {
	repo ExpenseStore
}

func NewExpenseService(repo ExpenseStore) *ExpenseService {
	return &ExpenseService{repo: repo}
}

type ExpenseInput struct {
	Date        string
	Category    string
	Description string
	Amount      int
}

// List mengambil pengeluaran satu bulan (month = YYYY-MM) atau satu hari (date = YYYY-MM-DD, default hari ini).
// ListRange mengambil pengeluaran dari tanggal from sampai to (inklusif).
func (s *ExpenseService) ListRange(ctx context.Context, from, to string) ([]models.Expense, error) {
	f, t, err := parseRange(from, to)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, f, t)
}

func (s *ExpenseService) List(ctx context.Context, date, month string) ([]models.Expense, error) {
	if month != "" {
		from, to, err := parseMonth(month)
		if err != nil {
			return nil, err
		}
		return s.repo.List(ctx, from, to)
	}
	d, err := parseReportDate(date)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, d, d)
}

func (s *ExpenseService) Create(ctx context.Context, in ExpenseInput, userID int64) (*models.Expense, error) {
	e, err := validateExpense(in)
	if err != nil {
		return nil, err
	}
	if userID > 0 {
		e.UserID = &userID
	}
	return s.repo.Create(ctx, e)
}

func (s *ExpenseService) Update(ctx context.Context, id int64, in ExpenseInput) (*models.Expense, error) {
	e, err := validateExpense(in)
	if err != nil {
		return nil, err
	}
	e.ID = id
	return s.repo.Update(ctx, e)
}

func (s *ExpenseService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func validateExpense(in ExpenseInput) (*models.Expense, error) {
	date := strings.TrimSpace(in.Date)
	if date == "" {
		date = startOfDay(time.Now()).Format(dateLayout)
	}
	d, err := time.ParseInLocation(dateLayout, date, time.Local)
	if err != nil {
		return nil, ErrExpenseDate
	}
	if d.After(startOfDay(time.Now())) {
		return nil, ErrExpenseFuture
	}
	if _, ok := models.ExpenseCategoryLabel[in.Category]; !ok {
		return nil, ErrExpenseCategory
	}
	desc := strings.TrimSpace(in.Description)
	if desc == "" || len([]rune(desc)) > 200 {
		return nil, ErrExpenseDescription
	}
	if in.Amount <= 0 || in.Amount > maxOrderTotal {
		return nil, ErrExpenseAmount
	}
	return &models.Expense{ExpenseDate: d.Format(dateLayout), Category: in.Category, Description: desc, Amount: in.Amount}, nil
}
