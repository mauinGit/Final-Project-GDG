// Package app merakit seluruh aplikasi menjadi satu http.Handler.
// Dipakai oleh main.go, baik saat jalan lokal maupun di Vercel.
package app

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"FinalProjectBE/config"
	"FinalProjectBE/controllers"
	"FinalProjectBE/database"
	_ "FinalProjectBE/docs" // mendaftarkan spesifikasi Swagger
	"FinalProjectBE/frontend"
	"FinalProjectBE/logger"
	"FinalProjectBE/migrations"
	"FinalProjectBE/repository"
	"FinalProjectBE/routes"
	"FinalProjectBE/service"
)

type App struct {
	Config *config.Config
	Pool   *pgxpool.Pool
	Router *gin.Engine
	Log    *slog.Logger
}

// New memuat konfigurasi, menyambung ke database, menjalankan migrasi dan
// seed, lalu menyusun router.
func New(ctx context.Context) (*App, error) {
	if err := config.UseLocalTimezone(); err != nil {
		return nil, err
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("gagal memuat konfigurasi: %w", err)
	}
	log := logger.New(cfg.AppEnv)
	slog.SetDefault(log)
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	pool, err := database.Connect(ctx, cfg)
	if err != nil {
		return nil, err
	}

	seed := database.SeedConfig{
		KasirUsername: cfg.SeedKasirUsername,
		KasirPassword: cfg.SeedKasirPassword,
		KokiUsername:  cfg.SeedKokiUsername,
		KokiPassword:  cfg.SeedKokiPassword,
	}
	if err := database.Bootstrap(ctx, pool, migrations.FS, seed); err != nil {
		pool.Close()
		return nil, err
	}

	router, err := NewRouter(pool, cfg, log)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &App{Config: cfg, Pool: pool, Router: router, Log: log}, nil
}

// NewRouter menyusun dependensi dan router di atas pool yang sudah siap.
func NewRouter(pool *pgxpool.Pool, cfg *config.Config, log *slog.Logger) (*gin.Engine, error) {
	pages, err := fs.Sub(frontend.FS, "pages")
	if err != nil {
		return nil, err
	}
	assets, err := fs.Sub(frontend.FS, "assets")
	if err != nil {
		return nil, err
	}

	userRepo := repository.NewUserRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	reportRepo := repository.NewReportRepository(pool)
	refreshRepo := repository.NewRefreshTokenRepository(pool)
	expenseRepo := repository.NewExpenseRepository(pool)

	authService := service.NewAuthService(userRepo, refreshRepo, cfg.JWTSecret)
	orderService := service.NewOrderService(orderRepo)
	menuService := service.NewMenuService(menuRepo)
	reportService := service.NewReportService(reportRepo, orderRepo, expenseRepo)
	expenseService := service.NewExpenseService(expenseRepo)

	secure := cfg.SecureCookies()
	return routes.SetupRouter(routes.Deps{
		Auth:      controllers.NewAuthController(authService, secure),
		Order:     controllers.NewOrderController(orderService),
		Health:    controllers.NewHealthController(pool),
		Menu:      controllers.NewMenuController(menuService),
		MenuImage: controllers.NewMenuImageController(service.NewMenuImageService(menuRepo)),
		Report:    controllers.NewReportController(reportService),
		Expense:   controllers.NewExpenseController(expenseService),
		Pages:     controllers.NewPageController(pages, authService, cfg.JWTSecret, secure),

		AuthService:    authService,
		Assets:         assets,
		JWTSecret:      cfg.JWTSecret,
		SecureCookies:  secure,
		Log:            log,
		AllowedOrigins: cfg.AllowedOrigins(),
		Maintenance:    cfg.MaintenanceMessage,
	}), nil
}
