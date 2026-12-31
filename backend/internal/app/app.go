// Package app wires configuration, database, services and HTTP routes together.
package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/auth"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/config"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/customers"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/database"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/inventory"
	mw "github.com/NakibulDA/E-Commerce_Vartique/backend/internal/middleware"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/orders"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/payments"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/products"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/reports"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/roles"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/sales"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/settings"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/users"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Run is the process entry point. Commands: serve (default), migrate, rollback, seed, seed-demo.
func Run() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	seedDir := flag.String("seeds", "../database/seeds", "directory with seed *.sql files")
	flag.Parse()
	cmd := flag.Arg(0)
	if cmd == "" {
		cmd = "serve"
	}
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}
	db, err := database.Connect(cfg.DatabaseURL, os.Getenv("DB_DEBUG") == "true")
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	must := func(err error) {
		if err != nil {
			slog.Error(cmd+" failed", "err", err)
			os.Exit(1)
		}
	}
	switch cmd {
	case "migrate":
		must(database.Migrate(db))
	case "rollback":
		must(database.Rollback(db))
	case "seed":
		must(database.Migrate(db))
		must(database.Seed(context.Background(), db, *seedDir))
	case "seed-demo":
		must(database.Migrate(db))
		must(database.Seed(context.Background(), db, *seedDir))
		must(SeedDemoUsers(db, cfg))
	case "serve":
		if cfg.AutoMigrate {
			must(database.Migrate(db))
		}
		must(BootstrapAdmin(db, cfg))
		serve(cfg, db)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (use serve, migrate, rollback, seed, seed-demo)\n", cmd)
		os.Exit(2)
	}
}

func serve(cfg *config.Config, db *gorm.DB) {
	r := Router(cfg, db)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: r, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		slog.Info("api listening", "port", cfg.Port, "env", cfg.Env, "payments", cfg.PaymentProvider())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server", "err", err)
			os.Exit(1)
		}
	}()
	// Release stock held by abandoned card checkouts.
	svc := &orders.Service{DB: db, Pay: provider(cfg)}
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				svc.ReleaseStale(ctx, 30*time.Minute)
				db.Exec(`DELETE FROM refresh_tokens WHERE expires_at < now() - interval '7 days'`)
			}
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	slog.Info("server stopped")
}

func provider(cfg *config.Config) payments.Provider {
	if cfg.PaymentProvider() == "stripe" {
		return &payments.Stripe{Secret: cfg.StripeSecretKey, Publishable: cfg.StripePublicKey}
	}
	return payments.Mock{}
}

// Router builds the HTTP handler (also used by integration tests).
func Router(cfg *config.Config, db *gorm.DB) *gin.Engine {
	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	_ = r.SetTrustedProxies(cfg.TrustedProxies)
	r.MaxMultipartMemory = 8 << 20
	r.Use(gin.Recovery(), mw.Logger(), mw.SecurityHeaders(), mw.CORS(cfg.CORSOrigins))

	tokens := auth.NewTokens(cfg.JWTSecret, cfg.AccessTTL)
	perms := mw.NewPerms(db)
	pay := provider(cfg)
	orderSvc := &orders.Service{DB: db, Pay: pay}

	r.GET("/healthz", func(c *gin.Context) {
		sqlDB, _ := db.DB()
		if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.Static("/uploads", cfg.UploadDir)
	mountDocs(r)

	v1 := r.Group("/api/v1", mw.Authenticate(db, tokens, perms))

	ah := &auth.Handler{DB: db, Tokens: tokens, RefreshTTL: cfg.RefreshTTL, PermsFor: perms.For}
	a := v1.Group("/auth")
	a.POST("/register", mw.RateLimit(10, time.Minute), ah.Register)
	a.POST("/login", mw.RateLimit(10, time.Minute), ah.Login)
	a.POST("/refresh", mw.RateLimit(30, time.Minute), ah.Refresh)
	a.POST("/logout", ah.Logout)
	a.GET("/me", mw.Required(), ah.Me)
	a.POST("/change-password", mw.Required(), ah.ChangePassword)

	ph := &products.Handler{DB: db, UploadDir: cfg.UploadDir}
	sh := &settings.Handler{DB: db}
	oh := &orders.Handler{Svc: orderSvc, WebhookSecret: cfg.StripeWebhook, AllowMockPay: pay.Name() == "mock" && !cfg.IsProd()}
	ch := &customers.Handler{DB: db}

	// Public storefront API (authentication optional).
	ph.RegisterPublic(v1)
	sh.RegisterPublic(v1)
	oh.RegisterPublic(v1)
	v1.GET("/payments/config", func(c *gin.Context) {
		httpx.OK(c, gin.H{"provider": pay.Name(), "publishable_key": cfg.StripePublicKey, "test_mode": pay.Name() == "mock"})
	})

	// Customer self-service.
	ch.RegisterMe(v1.Group("/me", mw.RequireRole("CUSTOMER")))

	// Staff API: every route below requires ADMIN or MANAGER, then a specific permission.
	staff := v1.Group("", mw.RequireRole("ADMIN", "MANAGER"))
	ph.RegisterStaff(staff)
	(&inventory.Handler{DB: db}).Register(staff)
	oh.RegisterStaff(staff)
	ch.RegisterStaff(staff)
	(&sales.Handler{Orders: orderSvc}).Register(staff)
	(&reports.Handler{DB: db}).Register(staff)
	(&users.Handler{DB: db}).Register(staff.Group("/users", mw.RequirePerm("users.manage")))
	(&roles.Handler{DB: db, Invalidate: perms.Invalidate}).Register(staff.Group("/roles", mw.RequirePerm("roles.manage")))
	sh.Register(staff.Group("", mw.RequirePerm("settings.manage")))

	r.NoRoute(spa(cfg.StaticDir))
	return r
}

// spa serves the built React app (when STATIC_DIR is set) with index.html fallback for client routes.
func spa(dir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") || dir == "" {
			httpx.Fail(c, httpx.ErrNotFound)
			return
		}
		p := filepath.Join(dir, filepath.Clean("/"+c.Request.URL.Path))
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			c.File(p)
			return
		}
		c.File(filepath.Join(dir, "index.html"))
	}
}

// BootstrapAdmin creates the first admin from ADMIN_EMAIL / ADMIN_PASSWORD when no admin exists.
func BootstrapAdmin(db *gorm.DB, cfg *config.Config) error {
	var n int64
	db.Raw(`SELECT count(*) FROM users u JOIN roles r ON r.id = u.role_id WHERE r.name = 'ADMIN' AND u.deleted_at IS NULL`).Scan(&n)
	if n > 0 || cfg.AdminEmail == "" {
		if n == 0 {
			slog.Warn("no admin user exists; set ADMIN_EMAIL and ADMIN_PASSWORD to create one")
		}
		return nil
	}
	if len(cfg.AdminPassword) < 10 {
		return fmt.Errorf("ADMIN_PASSWORD must be at least 10 characters")
	}
	return createUser(db, cfg.AdminEmail, cfg.AdminPassword, "Store", "Admin", "ADMIN")
}

func createUser(db *gorm.DB, email, pw, first, last, role string) error {
	var exists int64
	db.Raw(`SELECT count(*) FROM users WHERE lower(email) = lower(?) AND deleted_at IS NULL`, email).Scan(&exists)
	if exists > 0 {
		return nil
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var rid int64
		tx.Raw(`SELECT id FROM roles WHERE name = ?`, role).Scan(&rid)
		u := models.User{Email: strings.ToLower(email), PasswordHash: hash, FirstName: first, LastName: last, RoleID: rid, IsActive: true}
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		slog.Info("user created", "email", u.Email, "role", role)
		if role == "CUSTOMER" {
			return tx.Create(&models.Customer{UserID: &u.ID, FirstName: first, LastName: last, Email: u.Email}).Error
		}
		return nil
	})
}

// SeedDemoUsers creates one account per role for local testing. Refuses to run in production.
func SeedDemoUsers(db *gorm.DB, cfg *config.Config) error {
	if cfg.IsProd() {
		return fmt.Errorf("seed-demo is disabled in production")
	}
	pw := os.Getenv("DEMO_PASSWORD")
	if len(pw) < 8 {
		return fmt.Errorf("set DEMO_PASSWORD (min 8 characters) to create demo accounts")
	}
	for _, u := range [][4]string{{"admin@vartiqueworld.test", "Avery", "Admin", "ADMIN"}, {"manager@vartiqueworld.test", "Morgan", "Manager", "MANAGER"}, {"customer@vartiqueworld.test", "Casey", "Customer", "CUSTOMER"}} {
		if err := createUser(db, u[0], pw, u[1], u[2], u[3]); err != nil {
			return err
		}
	}
	return nil
}
