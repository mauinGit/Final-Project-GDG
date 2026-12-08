package config

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // data zona waktu ikut ter-compile, karena runtime Vercel tidak menyediakannya

	"github.com/joho/godotenv"
)

// Timezone adalah zona waktu operasional kedai (WIB).
const Timezone = "Asia/Jakarta"

type Config struct {
	DatabaseURL string

	DBUser     string
	DBPassword string
	DBName     string
	DBHost     string
	DBPort     string

	AppPort     string
	AppEnv      string
	CORSOrigins string
	JWTSecret   string

	// MaintenanceMessage tidak kosong berarti aplikasi sedang ditutup sementara.
	MaintenanceMessage string

	SeedKasirUsername string
	SeedKasirPassword string
	SeedKokiUsername  string
	SeedKokiPassword  string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),

		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),

		// PORT diisi otomatis oleh Vercel (dan hosting serupa) dan wajib dipakai;
		// APP_PORT untuk menjalankan server di komputer sendiri.
		AppPort:     firstNonEmpty(os.Getenv("PORT"), os.Getenv("APP_PORT")),
		AppEnv:      os.Getenv("APP_ENV"),
		CORSOrigins: os.Getenv("CORS_ORIGINS"),
		JWTSecret:   os.Getenv("JWT_SECRET"),

		MaintenanceMessage: os.Getenv("MAINTENANCE_MESSAGE"),

		SeedKasirUsername: firstNonEmpty(os.Getenv("SEED_KASIR_USERNAME"), "kasir"),
		SeedKasirPassword: os.Getenv("SEED_KASIR_PASSWORD"),
		SeedKokiUsername:  firstNonEmpty(os.Getenv("SEED_KOKI_USERNAME"), "koki"),
		// SEED_PEMASAK_PASSWORD adalah nama lama, tetap diterima agar .env lama tidak rusak.
		SeedKokiPassword: firstNonEmpty(os.Getenv("SEED_KOKI_PASSWORD"), os.Getenv("SEED_PEMASAK_PASSWORD")),
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}
	if cfg.CORSOrigins == "" {
		cfg.CORSOrigins = "http://localhost:" + cfg.AppPort
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	required := map[string]string{
		"JWT_SECRET":          c.JWTSecret,
		"SEED_KASIR_PASSWORD": c.SeedKasirPassword,
		"SEED_KOKI_PASSWORD":  c.SeedKokiPassword,
	}
	if c.DatabaseURL == "" {
		required["DB_USER"] = c.DBUser
		required["DB_PASSWORD"] = c.DBPassword
		required["DB_NAME"] = c.DBName
		required["DB_HOST"] = c.DBHost
		required["DB_PORT"] = c.DBPort
	}

	var missing []string
	for name, value := range required {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return fmt.Errorf("environment variable wajib belum diisi: %s (cek file .env)", strings.Join(missing, ", "))
	}

	if c.DatabaseURL == "" {
		if _, err := strconv.Atoi(c.DBPort); err != nil {
			return fmt.Errorf("DB_PORT harus berupa angka, dapat %q", c.DBPort)
		}
	}
	if _, err := strconv.Atoi(c.AppPort); err != nil {
		return fmt.Errorf("APP_PORT harus berupa angka, dapat %q", c.AppPort)
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET terlalu pendek (%d karakter), minimal 32 karakter", len(c.JWTSecret))
	}
	if c.AppEnv != "development" && c.AppEnv != "production" {
		return fmt.Errorf("APP_ENV harus 'development' atau 'production', dapat %q", c.AppEnv)
	}
	return nil
}

// ConnString mengembalikan alamat database. DATABASE_URL (dipakai di Vercel,
// misalnya dari Neon atau Supabase) didahulukan daripada DB_*.
func (c *Config) ConnString() string {
	if c.DatabaseURL != "" {
		return c.DatabaseURL
	}
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

// SecureCookies bernilai true di production (HTTPS), false saat development lokal (HTTP).
func (c *Config) SecureCookies() bool {
	return c.AppEnv == "production"
}

func (c *Config) AllowedOrigins() []string {
	parts := strings.Split(c.CORSOrigins, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

// UseLocalTimezone menjadikan WIB sebagai zona waktu default proses.
func UseLocalTimezone() error {
	loc, err := time.LoadLocation(Timezone)
	if err != nil {
		return fmt.Errorf("gagal memuat zona waktu %s: %w", Timezone, err)
	}
	time.Local = loc
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
