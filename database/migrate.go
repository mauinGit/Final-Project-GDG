package database

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// bootstrapLockKey adalah kunci advisory lock agar migrasi dan seed tidak
// berjalan bersamaan ketika beberapa instance serverless menyala sekaligus.
const bootstrapLockKey = 7210531

// Bootstrap menjalankan migrasi yang belum pernah dijalankan lalu mengisi data
// awal, semuanya dalam satu transaksi yang dikunci. Aman dipanggil berulang.
func Bootstrap(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS, seed SeedConfig) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi bootstrap: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bootstrapLockKey); err != nil {
		return fmt.Errorf("gagal mengunci bootstrap: %w", err)
	}

	if err := runMigrations(ctx, tx, migrations); err != nil {
		return err
	}
	if err := runSeed(ctx, tx, seed); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit bootstrap: %w", err)
	}
	return nil
}

// RunMigrations hanya menjalankan migrasi (dipakai oleh test).
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bootstrapLockKey); err != nil {
		return err
	}
	if err := runMigrations(ctx, tx, migrations); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func runMigrations(ctx context.Context, tx pgx.Tx, migrations fs.FS) error {
	if _, err := tx.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("gagal menyiapkan tabel migrasi: %w", err)
	}

	rows, err := tx.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("gagal membaca riwayat migrasi: %w", err)
	}
	applied := make(map[string]bool)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return fmt.Errorf("gagal membaca versi migrasi: %w", err)
		}
		applied[v] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		return fmt.Errorf("gagal membaca daftar migrasi: %w", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		if applied[name] {
			continue
		}
		sqlBytes, err := fs.ReadFile(migrations, name)
		if err != nil {
			return fmt.Errorf("gagal membaca %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("gagal menjalankan migrasi %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			return fmt.Errorf("gagal mencatat migrasi %s: %w", name, err)
		}
	}
	return nil
}
