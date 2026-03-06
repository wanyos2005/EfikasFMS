package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool is the shared database connection pool.
var Pool *pgxpool.Pool

// Connect initialises the pgx connection pool.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	Pool = pool
	return pool, nil
}

// TenantSchema returns the PostgreSQL schema name for a given tenant slug.
// Every tenant gets an isolated schema: tenant_<slug>
func TenantSchema(tenantSlug string) string {
	return "tenant_" + tenantSlug
}

// SetSearchPath sets the search_path for a connection to the tenant schema.
// Call this on connections acquired from the pool when handling tenant requests.
func SetSearchPath(ctx context.Context, pool *pgxpool.Pool, tenantSlug string) (*pgxpool.Conn, error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire connection: %w", err)
	}

	schema := TenantSchema(tenantSlug)
	_, err = conn.Exec(ctx, fmt.Sprintf("SET search_path TO %s, public", schema))
	if err != nil {
		conn.Release()
		return nil, fmt.Errorf("set search_path to %s: %w", schema, err)
	}

	return conn, nil
}
