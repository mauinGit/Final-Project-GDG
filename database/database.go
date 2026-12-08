package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"FinalProjectBE/config"
)

// Connect membuat connection pool. Setiap koneksi memakai zona waktu WIB,
// sehingga CURRENT_DATE dan created_at::date dihitung menurut tanggal di kedai.
func Connect(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	pcfg, err := pgxpool.ParseConfig(cfg.ConnString())
	if err != nil {
		return nil, fmt.Errorf("alamat database tidak valid: %w", err)
	}
	pcfg.ConnConfig.RuntimeParams["timezone"] = config.Timezone

	// Di Vercel setiap instance fungsi punya pool sendiri, jadi koneksi dibuat sedikit.
	pcfg.MaxConns = 5
	pcfg.MaxConnIdleTime = 2 * time.Minute

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, pcfg)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("gagal terhubung ke database: %w", err)
	}
	return pool, nil
}
