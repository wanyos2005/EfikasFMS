package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/auth"
	"fuel-erp/internal/config"
	"fuel-erp/internal/db"
	"fuel-erp/internal/middleware"
	"fuel-erp/internal/modules/coa"
	"fuel-erp/internal/modules/expenses"
	"fuel-erp/internal/modules/financials"
	"fuel-erp/internal/modules/fleet"
	"fuel-erp/internal/modules/notify"
	"fuel-erp/internal/modules/org"
	"fuel-erp/internal/modules/pos"
	"fuel-erp/internal/modules/pricing"
	"fuel-erp/internal/modules/pumps"
	"fuel-erp/internal/modules/reconciliation"
	"fuel-erp/internal/modules/reports"
	"fuel-erp/internal/modules/shifts"
	"fuel-erp/internal/modules/stock"
	"fuel-erp/internal/modules/shop"
	"fuel-erp/internal/modules/suppliers"
	"fuel-erp/internal/modules/users"
	rdb "fuel-erp/internal/redis"
	"fuel-erp/internal/worker"
)

func main() {
	// Pretty console logging in development
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	if cfg.Env == "production" {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	} else {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	// Database
	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()
	log.Info().Msg("database connected")

	// Run public schema migrations on every startup (idempotent)
	if err := db.RunPublicMigrations(ctx, pool); err != nil {
		log.Fatal().Err(err).Msg("public migrations failed")
	}

	// Redis
	_, err = rdb.Connect(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	log.Info().Str("addr", cfg.RedisAddr).Msg("redis connected")

	// Auth
	auth.Init(cfg.JWTSecret)

	// Module 2.7 — Alert engine: inject credentials for SMS/email dispatch
	notify.InitAlerts(pool, cfg)

	// Background worker: retry, escalation, digest, overdue-invoice check
	go worker.New(pool, cfg).Start(ctx)

	// Router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.Logger)

	// Health check — no auth, no tenant required
	r.Get("/health", healthHandler)

	// API v1 — all routes require tenant header
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.TenantFromHeader)

		// Module 1.2 — Users & Auth
		// Registers /auth/login, /auth/pin-login (no JWT) plus /users and /me/* (JWT required)
		users.RegisterRoutes(r, pool, cfg.LoginMaxAttempts, cfg.PINHashCost)

		// Protected routes — JWT required
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate)

			// Module 1.1 — Organisation hierarchy
			org.RegisterRoutes(r, pool, cfg.PINHashCost)

			// Module 1.3 — Shifts
			shifts.RegisterRoutes(r, pool)

			// Module 1.4 — Meter readings & downtime
			pumps.RegisterRoutes(r, pool)

			// Module 1.5 — Pricing
			pricing.RegisterRoutes(r, pool)

			// Module 1.6 — POS
			pos.RegisterRoutes(r, pool)

			// Module 1.7 — Wet Stock
			stock.RegisterRoutes(r, pool)

			// Module 1.8 — Reports
			reports.RegisterRoutes(r, pool)

			// Module 1.9 — Notifications & Audit
			notify.RegisterRoutes(r, pool)

			// Module 2.1 — Fleet Account & Credit Customer Management
			fleet.RegisterRoutes(r, pool)

			// Module 2.2 — Cash & Expense Management
			expenses.RegisterRoutes(r, pool)

			// Module 2.3 — Advanced Wet Stock Reconciliation
			reconciliation.RegisterRoutes(r, pool)

			// Module 2.4 — Financial Management & Station P&L
			financials.RegisterRoutes(r, pool)

			// Module 2.6 — Supplier & Purchase Order Management
			suppliers.RegisterRoutes(r, pool)

			// Module 3.3 — Non-Fuel Product Catalog & Shop POS
			shop.RegisterRoutes(r, pool)
			coa.RegisterRoutes(r, pool)
		})
	})

	// HTTP server with graceful shutdown
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Info().Str("port", cfg.Port).Str("env", cfg.Env).Msg("server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	// Graceful shutdown on SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("server forced to shutdown")
	}
	log.Info().Msg("server stopped")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"success":true,"data":{"status":"ok"}}`))
}
