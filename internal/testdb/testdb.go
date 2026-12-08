// Package testdb menyiapkan database PostgreSQL bersih untuk integration test.
//
// Jika TEST_DATABASE_URL diisi, database itu dipakai (skema public dikosongkan
// di awal setiap test, jadi JANGAN arahkan ke database berisi data penting).
// Jika kosong, PostgreSQL dinyalakan lewat testcontainers (butuh Docker).
package testdb

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"FinalProjectBE/config"
	"FinalProjectBE/database"
	"FinalProjectBE/migrations"
)

// New mengembalikan pool ke database kosong yang sudah dimigrasi.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	// Samakan zona waktu proses test dengan aplikasi (WIB), agar "hari ini" di Go dan di database sama.
	if err := config.UseLocalTimezone(); err != nil {
		t.Fatal(err)
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = startContainer(t)
	}

	pcfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("TEST_DATABASE_URL tidak valid: %v", err)
	}
	pcfg.ConnConfig.RuntimeParams["timezone"] = config.Timezone
	pool, err := pgxpool.NewWithConfig(ctx, pcfg)
	if err != nil {
		t.Fatalf("gagal membuat pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("gagal mengosongkan database test: %v", err)
	}
	if err := database.RunMigrations(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("gagal migrasi: %v", err)
	}
	return pool
}

func startContainer(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("kedai_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("gagal menyalakan container postgres (atau isi TEST_DATABASE_URL): %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("gagal mengambil connection string: %v", err)
	}
	return dsn
}
