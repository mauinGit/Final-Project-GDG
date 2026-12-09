package routes

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"FinalProjectBE/controllers"
	"FinalProjectBE/middleware"
	"FinalProjectBE/models"
	"FinalProjectBE/service"
)

type Deps struct {
	Auth      *controllers.AuthController
	Order     *controllers.OrderController
	Health    *controllers.HealthController
	Menu      *controllers.MenuController
	MenuImage *controllers.MenuImageController
	Report    *controllers.ReportController
	Expense   *controllers.ExpenseController
	Pages     *controllers.PageController

	AuthService    *service.AuthService
	Assets         fs.FS // isi folder frontend/assets
	JWTSecret      string
	SecureCookies  bool
	Log            *slog.Logger
	AllowedOrigins []string
	Maintenance    string // pesan mode perbaikan; kosong = mati
}

const (
	kasir = models.RoleKasir
	koki  = models.RoleKoki
)

func SetupRouter(d Deps) *gin.Engine {
	r := gin.New()

	r.Use(middleware.RequestID())
	r.Use(middleware.Logger(d.Log))
	r.Use(middleware.Recovery(d.Log))

	globalLimiter := middleware.NewRateLimiter(rate.Limit(20), 40)
	r.Use(globalLimiter.Middleware())

	r.Use(middleware.CORS(d.AllowedOrigins))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.Maintenance(d.Maintenance))

	// ---------------- halaman ----------------
	// no-cache: browser wajib memeriksa ulang, agar tablet kedai langsung memakai versi terbaru setelah update.
	assets := r.Group("/assets", func(c *gin.Context) { c.Header("Cache-Control", "no-cache") })
	assets.StaticFS("/", http.FS(d.Assets))

	page := func(roles ...string) gin.HandlerFunc {
		return middleware.PageGuard(d.AuthService, d.JWTSecret, d.SecureCookies, roles...)
	}
	r.GET("/", d.Pages.Root)
	r.GET("/login", d.Pages.Login)
	r.GET("/kasir", page(kasir), d.Pages.Serve("kasir.html"))
	r.GET("/kasir/menu", page(kasir), d.Pages.Serve("menu.html"))
	r.GET("/kasir/akun", page(kasir), d.Pages.Serve("akun.html"))
	r.GET("/kasir/dashboard", page(kasir), d.Pages.Serve("dashboard.html"))
	// Riwayat sudah digabung ke Laporan; alamat lama tetap diarahkan agar bookmark tidak rusak.
	r.GET("/kasir/riwayat", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/kasir/laporan") })
	r.GET("/kasir/pengeluaran", page(kasir), d.Pages.Serve("pengeluaran.html"))
	r.GET("/kasir/laporan", page(kasir), d.Pages.Serve("laporan.html"))
	r.GET("/struk/:id", page(kasir), d.Pages.Serve("struk.html"))
	// Kasir boleh melihat antrean dapur (hanya baca). Tombol status tetap khusus koki di server.
	r.GET("/dapur", page(kasir, koki), d.Pages.Serve("dapur.html"))
	r.GET("/dapur/riwayat", page(kasir, koki), d.Pages.Serve("riwayat.html"))

	r.GET("/healthz", d.Health.Healthz)
	r.GET("/readyz", d.Health.Readyz)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ---------------- API ----------------
	api := r.Group("/api")
	api.Use(middleware.Authenticate(d.JWTSecret), middleware.CSRF())
	{
		loginLimiter := middleware.NewRateLimiter(rate.Limit(0.2), 5)
		api.POST("/auth/login", loginLimiter.Middleware(), d.Auth.Login)

		refreshLimiter := middleware.NewRateLimiter(rate.Limit(1), 10)
		api.POST("/auth/refresh", refreshLimiter.Middleware(), d.Auth.Refresh)
		api.POST("/auth/logout", d.Auth.Logout)

		authed := api.Group("", middleware.RequireAuth())
		authed.GET("/auth/me", d.Auth.Me)

		// Pesanan: dapur membaca antrean dan mengubah status.
		authed.GET("/orders", middleware.RequireRole(kasir, koki), d.Order.List)
		authed.GET("/orders/:id", middleware.RequireRole(kasir, koki), d.Order.GetByID)
		authed.PATCH("/orders/:id/status", middleware.RequireRole(koki), d.Order.UpdateStatus)
		authed.POST("/orders/:id/undo", middleware.RequireRole(koki), d.Order.Undo)

		k := authed.Group("", middleware.RequireRole(kasir))
		{
			k.POST("/auth/password", d.Auth.ChangePassword)
			k.GET("/users", d.Auth.ListKoki)
			k.PUT("/users/:id/password", d.Auth.ResetPassword)

			k.POST("/orders", d.Order.Create)
			k.PUT("/orders/:id", d.Order.Update)
			k.POST("/orders/:id/cancel", d.Order.Cancel)
			k.POST("/orders/:id/pickup", d.Order.PickUp)
			k.DELETE("/orders/:id/pickup", d.Order.UndoPickUp)

			k.GET("/menu", d.Menu.List)
			k.POST("/menu", d.Menu.CreateMenu)
			k.PUT("/menu/order", d.Menu.ReorderMenus)
			k.GET("/menu/:id", d.Menu.GetMenu)
			k.PATCH("/menu/:id", d.Menu.UpdateMenu)
			k.DELETE("/menu/:id", d.Menu.DeleteMenu)
			k.PATCH("/menu/:id/active", d.Menu.SetMenuActive)
			k.POST("/menu/:id/variants", d.Menu.CreateVariant)
			k.GET("/menu/:id/image", d.MenuImage.Get)
			k.PUT("/menu/:id/image", d.MenuImage.Upload)
			k.DELETE("/menu/:id/image", d.MenuImage.Delete)

			k.PATCH("/variants/:id", d.Menu.UpdateVariant)
			k.DELETE("/variants/:id", d.Menu.DeleteVariant)
			k.PATCH("/variants/:id/active", d.Menu.SetVariantActive)

			k.POST("/categories", d.Menu.CreateCategory)
			k.PUT("/categories/order", d.Menu.ReorderCategories)
			k.PATCH("/categories/:id", d.Menu.UpdateCategory)
			k.DELETE("/categories/:id", d.Menu.DeleteCategory)

			k.GET("/reports/daily", d.Report.Daily)
			k.GET("/reports/daily/export", d.Report.DailyCSV)
			k.GET("/reports/monthly", d.Report.Monthly)
			k.GET("/reports/monthly/export", d.Report.MonthlyCSV)
			k.GET("/reports/range", d.Report.Range)
			k.GET("/reports/range/export", d.Report.RangeCSV)

			k.GET("/expenses", d.Expense.List)
			k.POST("/expenses", d.Expense.Create)
			k.PATCH("/expenses/:id", d.Expense.Update)
			k.DELETE("/expenses/:id", d.Expense.Delete)
		}
	}

	// Alamat yang tidak dikenal: API menjawab JSON, halaman diarahkan ke beranda peran.
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") || c.Request.Method != http.MethodGet {
			c.JSON(http.StatusNotFound, gin.H{"error": "Alamat tidak ditemukan"})
			return
		}
		c.Redirect(http.StatusFound, "/")
	})

	return r
}
