package pricing

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Scan helper ──────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanPrice(row scannable) (*FuelPrice, error) {
	var p FuelPrice
	err := row.Scan(
		&p.ID, &p.StationID, &p.FuelProduct, &p.Price,
		&p.EffectiveAt, &p.SetBy, &p.ApprovedBy,
		&p.Status, &p.Notes, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

const priceColumns = `
	id, station_id, fuel_product, price,
	effective_at, set_by, approved_by,
	status, COALESCE(notes,''), created_at`

// ─── List current prices ──────────────────────────────────────────────────────

// ListCurrentPrices returns the most recent active price per fuel product
// for the given station. Uses DISTINCT ON to get one row per product.
func (r *Repository) ListCurrentPrices(ctx context.Context, tenant, stationID string) ([]FuelPrice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT DISTINCT ON (fuel_product)`+priceColumns+`
		FROM fuel_prices
		WHERE station_id = $1
		  AND status = 'active'
		  AND effective_at <= NOW()
		ORDER BY fuel_product, effective_at DESC
	`, stationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []FuelPrice
	for rows.Next() {
		p, err := scanPrice(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *p)
	}
	return list, rows.Err()
}

// ─── Set price (immediate) ────────────────────────────────────────────────────

// SetPrice creates a new active price for station+product, superseding any
// existing active price. Runs inside a transaction to keep the two steps atomic.
func (r *Repository) SetPrice(ctx context.Context, tenant, userID string, req SetPriceReq) (*FuelPrice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Supersede existing active price for this station+product
	_, err = tx.Exec(ctx, `
		UPDATE fuel_prices SET status = 'superseded'
		WHERE station_id = $1 AND fuel_product = $2 AND status = 'active'
	`, req.StationID, req.FuelProduct)
	if err != nil {
		return nil, fmt.Errorf("supersede old price: %w", err)
	}

	// Insert the new active price
	p, err := scanPrice(tx.QueryRow(ctx, `
		INSERT INTO fuel_prices
			(station_id, fuel_product, price, set_by, approved_by, status, notes)
		VALUES ($1, $2, $3, $4, $4, 'active', NULLIF($5,''))
		RETURNING`+priceColumns,
		req.StationID, req.FuelProduct, req.Price, userID, req.Notes,
	))
	if err != nil {
		return nil, fmt.Errorf("insert price: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return p, nil
}

// ─── Schedule price (pending approval) ───────────────────────────────────────

// SchedulePrice creates a pending price change. It does not affect the current
// active price — that only changes when the pending entry is approved.
func (r *Repository) SchedulePrice(ctx context.Context, tenant, userID string, req SchedulePriceReq) (*FuelPrice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	p, err := scanPrice(conn.QueryRow(ctx, `
		INSERT INTO fuel_prices
			(station_id, fuel_product, price, effective_at, set_by, status, notes)
		VALUES ($1, $2, $3, $4, $5, 'pending', NULLIF($6,''))
		RETURNING`+priceColumns,
		req.StationID, req.FuelProduct, req.Price, req.EffectiveAt, userID, req.Notes,
	))
	if err != nil {
		return nil, fmt.Errorf("schedule price: %w", err)
	}
	return p, nil
}

// ─── Approve price ────────────────────────────────────────────────────────────

// ApprovePrice transitions a pending price to active, superseding the current
// active price for the same station+product. Runs in a transaction.
func (r *Repository) ApprovePrice(ctx context.Context, tenant, changeID, approverID string) (*FuelPrice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Fetch the pending change to get station+product
	var stationID, fuelProduct string
	err = tx.QueryRow(ctx,
		`SELECT station_id, fuel_product FROM fuel_prices WHERE id=$1 AND status='pending'`,
		changeID,
	).Scan(&stationID, &fuelProduct)
	if err == pgx.ErrNoRows {
		return nil, nil // not found or not pending
	}
	if err != nil {
		return nil, fmt.Errorf("fetch pending price: %w", err)
	}

	// Supersede existing active price
	_, err = tx.Exec(ctx, `
		UPDATE fuel_prices SET status = 'superseded'
		WHERE station_id = $1 AND fuel_product = $2 AND status = 'active'
	`, stationID, fuelProduct)
	if err != nil {
		return nil, fmt.Errorf("supersede active price: %w", err)
	}

	// Activate the pending change
	p, err := scanPrice(tx.QueryRow(ctx, `
		UPDATE fuel_prices
		SET status = 'active', approved_by = $2
		WHERE id = $1
		RETURNING`+priceColumns,
		changeID, approverID,
	))
	if err != nil {
		return nil, fmt.Errorf("activate price: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return p, nil
}
