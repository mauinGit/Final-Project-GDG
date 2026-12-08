//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"FinalProjectBE/internal/testdb"
	"FinalProjectBE/models"
)

// setupTestDB mengembalikan database kosong yang sudah dimigrasi.
// Lihat package testdb untuk cara memilih database.
func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.New(t)
}

// seedUser menyisipkan satu user untuk keperluan test.
func seedUser(t *testing.T, pool *pgxpool.Pool, username, role string) int64 {
	t.Helper()

	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO users (username, name, password_hash, role) VALUES ($1, $1, 'hash', $2) RETURNING id`,
		username, role).Scan(&id)
	if err != nil {
		t.Fatalf("gagal seed user: %v", err)
	}
	return id
}

// seedCategory membuat kategori dan mengembalikan ID-nya.
func seedCategory(t *testing.T, repo *MenuRepository, name string) int64 {
	t.Helper()
	c := &models.Category{Name: name}
	if err := repo.CreateCategory(context.Background(), c); err != nil {
		t.Fatalf("gagal membuat kategori: %v", err)
	}
	return c.ID
}

func isUniqueViolationErr(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolationErr(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
