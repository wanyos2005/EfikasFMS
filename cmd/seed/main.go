// cmd/seed — One-time seed for the very first tenant and super admin.
//
// Usage:
//
//	go run ./cmd/seed \
//	  -tenant-slug acme \
//	  -tenant-name "Acme Fuel" \
//	  -admin-name Kelly \
//	  -admin-email kelly@acme.com \
//	  -admin-password "Secret123!"
//
// Safety: aborts immediately if ANY tenant already exists in the database,
// so it cannot accidentally overwrite a live environment.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/auth"
	"fuel-erp/internal/config"
	"fuel-erp/internal/db"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	tenantSlug := flag.String("tenant-slug", "", "Tenant slug, used as schema name prefix (e.g. acme)")
	tenantName := flag.String("tenant-name", "", "Tenant display name (e.g. Acme Fuel)")
	tenantPlan := flag.String("tenant-plan", "starter", "Subscription plan: starter | growth | enterprise")
	adminName := flag.String("admin-name", "", "Super admin full name")
	adminEmail := flag.String("admin-email", "", "Super admin email address")
	adminPass := flag.String("admin-password", "", "Super admin password (must pass policy)")
	flag.Parse()

	// Validate all required flags are present
	var missing []string
	if *tenantSlug == "" {
		missing = append(missing, "-tenant-slug")
	}
	if *tenantName == "" {
		missing = append(missing, "-tenant-name")
	}
	if *adminName == "" {
		missing = append(missing, "-admin-name")
	}
	if *adminEmail == "" {
		missing = append(missing, "-admin-email")
	}
	if *adminPass == "" {
		missing = append(missing, "-admin-password")
	}
	if len(missing) > 0 {
		log.Fatal().Strs("missing_flags", missing).Msg("required flags not provided")
	}

	// Validate password meets the app's policy before hitting the DB
	if err := auth.ValidatePassword(*adminPass); err != nil {
		log.Fatal().Err(err).Msg("password does not meet policy")
	}

	// Load config — reads DATABASE_URL (and other vars) from .env
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	// Ensure public schema tables exist (idempotent — uses IF NOT EXISTS)
	if err := db.RunPublicMigrations(ctx, pool); err != nil {
		log.Fatal().Err(err).Msg("public migrations failed")
	}

	// Hard stop if any tenant already exists — never seed over live data
	var existing int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM public.tenants").Scan(&existing); err != nil {
		log.Fatal().Err(err).Msg("failed to check existing tenants")
	}
	if existing > 0 {
		log.Fatal().
			Int("existing_tenants", existing).
			Msg("tenants already exist — seed aborted to protect live data")
	}

	// ── Step 1: create tenant row in public.tenants ───────────────────────────

	var tenantID string
	err = pool.QueryRow(ctx,
		`INSERT INTO public.tenants (slug, name, plan) VALUES ($1, $2, $3) RETURNING id`,
		*tenantSlug, *tenantName, *tenantPlan,
	).Scan(&tenantID)
	if err != nil {
		log.Fatal().Err(err).Str("slug", *tenantSlug).Msg("failed to create tenant")
	}
	log.Info().Str("id", tenantID).Str("slug", *tenantSlug).Msg("tenant row created")

	// ── Step 2: provision private schema + run all tenant migrations ──────────

	if err := db.ProvisionTenant(ctx, pool, *tenantSlug); err != nil {
		log.Fatal().Err(err).Str("slug", *tenantSlug).Msg("failed to provision tenant schema")
	}

	// ── Step 3: hash password ─────────────────────────────────────────────────

	hash, err := auth.HashPassword(*adminPass, cfg.PINHashCost)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to hash password")
	}

	// ── Step 4: insert super_admin into the tenant schema ─────────────────────
	// Acquire a connection with search_path set to the tenant schema.

	conn, err := db.SetSearchPath(ctx, pool, *tenantSlug)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to set tenant search path")
	}
	defer conn.Release()

	// must_change_credential defaults to true in the table — Kelly must set a
	// new password on first login, consistent with the roadmap requirement.
	var userID string
	err = conn.QueryRow(ctx,
		`INSERT INTO users (name, email, role, password_hash)
		 VALUES ($1, $2, 'super_admin', $3)
		 RETURNING id`,
		*adminName, *adminEmail, hash,
	).Scan(&userID)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create super admin user")
	}

	log.Info().
		Str("user_id", userID).
		Str("name", *adminName).
		Str("email", *adminEmail).
		Str("role", "super_admin").
		Str("tenant", *tenantSlug).
		Msg("super admin created — seed complete")

	fmt.Println()
	fmt.Println("  Tenant :", *tenantName, "("+*tenantSlug+")")
	fmt.Println("  Admin  :", *adminName, "<"+*adminEmail+">")
	fmt.Println("  Schema :", db.TenantSchema(*tenantSlug))
	fmt.Println()
	fmt.Println("  Next steps:")
	fmt.Println("    1. POST /api/v1/auth/login")
	fmt.Println("       Header: X-Tenant:", *tenantSlug)
	fmt.Println(`       Body:   {"email":"` + *adminEmail + `","password":"<your-password>"}`)
	fmt.Println("    2. Change password on first login (must_change_credential = true)")
}

//kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/auth/login  -H "Content-Type: application/json"  -H "X-Tenant: acme"  -d '{"email":"kelly@acme.com","password":"Secret123!"}' | jq
//{
// "success": true,
// "data": {
// "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4
//cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4",
// "expires_in": 43200,
//"user": {
// "id": "34cb8e8e-9a77-467c-aeba-866c5485879c",
//"name": "Kelly",
//"email": "kelly@acme.com",
//"role": "super_admin",
//"must_change_credential": true,
//"is_active": true,
//"created_at": "2026-02-27T17:47:50.230075Z",
//"updated_at": "2026-02-27T17:47:50.230075Z"
//}

//cashier token, pin login eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY
