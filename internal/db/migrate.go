package db

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"fuel-erp/migrations"
)

// RunPublicMigrations creates system-level tables in the public schema.
// Safe to call on every startup — all statements use IF NOT EXISTS.
func RunPublicMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := migrations.Public.ReadDir("public")
	if err != nil {
		return fmt.Errorf("read public migrations dir: %w", err)
	}

	names := sortedSQLFiles(entries)
	for _, name := range names {
		sql, err := migrations.Public.ReadFile("public/" + name)
		if err != nil {
			return fmt.Errorf("read public/%s: %w", name, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("run public/%s: %w", name, err)
		}
		log.Debug().Str("file", name).Msg("public migration applied")
	}

	log.Info().Int("files", len(names)).Msg("public schema migrations applied")
	return nil
}

// ProvisionTenant creates a private PostgreSQL schema for a new tenant and
// runs all SQL files in migrations/tenant/ inside it, in alphabetical order.
// Safe to call multiple times — all statements use IF NOT EXISTS.
func ProvisionTenant(ctx context.Context, pool *pgxpool.Pool, slug string) error {
	schema := TenantSchema(slug)

	// 1. Create the schema
	_, err := pool.Exec(ctx, fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %q", schema))
	if err != nil {
		return fmt.Errorf("create schema %s: %w", schema, err)
	}

	// 2. Acquire a connection scoped to the tenant schema
	conn, err := SetSearchPath(ctx, pool, slug)
	if err != nil {
		return fmt.Errorf("set search_path for %s: %w", slug, err)
	}
	defer conn.Release()

	// 3. Run all tenant migration files in order
	entries, err := migrations.Tenant.ReadDir("tenant")
	if err != nil {
		return fmt.Errorf("read tenant migrations dir: %w", err)
	}

	names := sortedSQLFiles(entries)
	for _, name := range names {
		sql, err := migrations.Tenant.ReadFile("tenant/" + name)
		if err != nil {
			return fmt.Errorf("read tenant/%s: %w", name, err)
		}
		if _, err := conn.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("run tenant/%s for %s: %w", name, slug, err)
		}
		log.Debug().Str("file", name).Str("tenant", slug).Msg("tenant migration applied")
	}

	log.Info().Str("tenant", slug).Int("files", len(names)).Msg("tenant schema provisioned")
	return nil
}

// sortedSQLFiles returns the names of .sql files from a directory listing,
// sorted alphabetically (001_, 002_, ... ordering is preserved by name prefix).
func sortedSQLFiles(entries []fs.DirEntry) []string {
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}
