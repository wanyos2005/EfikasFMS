package org

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
)

var ErrPumpHasAssociatedData = errors.New("pump has nozzles with sales history")

// Repository handles all database operations for Module 1.1.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// auditEntry describes one immutable audit record to be written.
type auditEntry struct {
	EntityType string
	EntityID   string
	Action     string      // "create" | "update" | "deactivate" | "reactivate"
	Payload    interface{} // optional map of {field: {old, new}}
	ActorID    string      // user UUID string, or "system" for automated events
	IPAddress  string
}

// writeAudit inserts one row into audit_log. Errors are logged but never
// returned — a failed audit write must not roll back the business operation.
func writeAudit(ctx context.Context, conn *pgxpool.Conn, e auditEntry) {
	var payloadJSON []byte
	if e.Payload != nil {
		payloadJSON, _ = json.Marshal(e.Payload)
	}
	_, _ = conn.Exec(ctx, `
		INSERT INTO audit_log (entity_type, entity_id, action, payload, actor_id, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, e.EntityType, e.EntityID, e.Action, payloadJSON, e.ActorID, e.IPAddress)
}

// ─── Tenant operations (public schema) ───────────────────────────────────────

func (r *Repository) CreateTenant(ctx context.Context, req CreateTenantReq) (*Tenant, error) {
	var t Tenant
	err := r.pool.QueryRow(ctx, `
		INSERT INTO tenants (slug, name, plan)
		VALUES ($1, $2, $3)
		RETURNING id, slug, name, plan, is_active, created_at, updated_at
	`, req.Slug, req.Name, req.Plan).Scan(
		&t.ID, &t.Slug, &t.Name, &t.Plan, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert tenant: %w", err)
	}
	return &t, nil
}

func (r *Repository) ListTenants(ctx context.Context) ([]Tenant, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, slug, name, plan, is_active, created_at, updated_at
		FROM tenants
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []Tenant
	for rows.Next() {
		var t Tenant
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Plan, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, rows.Err()
}

func (r *Repository) GetTenantBySlug(ctx context.Context, slug string) (*Tenant, error) {
	var t Tenant
	err := r.pool.QueryRow(ctx, `
		SELECT id, slug, name, plan, is_active, created_at, updated_at
		FROM tenants WHERE slug = $1
	`, slug).Scan(&t.ID, &t.Slug, &t.Name, &t.Plan, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

// ─── Branch operations (tenant schema) ───────────────────────────────────────

func (r *Repository) ListBranches(ctx context.Context, tenant string) ([]Branch, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, name, is_active, created_at, updated_at
		FROM branches
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Branch
	for rows.Next() {
		var b Branch
		if err := rows.Scan(&b.ID, &b.Name, &b.IsActive, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func (r *Repository) GetBranch(ctx context.Context, tenant, id string) (*Branch, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var b Branch
	err = conn.QueryRow(ctx, `
		SELECT id, name, is_active, created_at, updated_at
		FROM branches WHERE id = $1
	`, id).Scan(&b.ID, &b.Name, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &b, err
}

func (r *Repository) CreateBranch(ctx context.Context, tenant string, req CreateBranchReq, userID, ip string) (*Branch, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var b Branch
	err = conn.QueryRow(ctx, `
		INSERT INTO branches (name)
		VALUES ($1)
		RETURNING id, name, is_active, created_at, updated_at
	`, req.Name).Scan(&b.ID, &b.Name, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert branch: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "branch", EntityID: b.ID,
		Action: "create", ActorID: userID, IPAddress: ip,
	})
	return &b, nil
}

func (r *Repository) UpdateBranch(ctx context.Context, tenant, id string, req UpdateBranchReq, userID, ip string) (*Branch, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var b Branch
	err = conn.QueryRow(ctx, `
		UPDATE branches
		SET name      = COALESCE($2, name),
		    is_active = COALESCE($3, is_active),
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, is_active, created_at, updated_at
	`, id, req.Name, req.IsActive).Scan(&b.ID, &b.Name, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update branch: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "branch", EntityID: b.ID,
		Action: "update", ActorID: userID, IPAddress: ip,
	})
	return &b, nil
}

// ─── Station operations ───────────────────────────────────────────────────────

func (r *Repository) ListAllStations(ctx context.Context, tenant string) ([]Station, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, branch_id, name, address, gps_lat, gps_lng,
		       licence_number, phone, email, operating_hours,
		       currency, vat_rate, receipt_header, receipt_footer,
		       receipt_number_format, is_active, created_at, updated_at
		FROM stations
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Station, 0)
	for rows.Next() {
		s, err := scanStation(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *Repository) ListStationsByBranch(ctx context.Context, tenant, branchID string) ([]Station, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, branch_id, name, address, gps_lat, gps_lng,
		       licence_number, phone, email, operating_hours,
		       currency, vat_rate, receipt_header, receipt_footer,
		       receipt_number_format, is_active, created_at, updated_at
		FROM stations
		WHERE branch_id = $1
		ORDER BY name
	`, branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Station
	for rows.Next() {
		s, err := scanStation(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *Repository) GetStation(ctx context.Context, tenant, id string) (*Station, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	row := conn.QueryRow(ctx, `
		SELECT id, branch_id, name, address, gps_lat, gps_lng,
		       licence_number, phone, email, operating_hours,
		       currency, vat_rate, receipt_header, receipt_footer,
		       receipt_number_format, is_active, created_at, updated_at
		FROM stations WHERE id = $1
	`, id)

	s, err := scanStation(row)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) CreateStation(ctx context.Context, tenant string, req CreateStationReq, userID, ip string) (*Station, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	row := conn.QueryRow(ctx, `
		INSERT INTO stations (
			branch_id, name, address, gps_lat, gps_lng,
			licence_number, phone, email, operating_hours,
			currency, vat_rate, receipt_header, receipt_footer, receipt_number_format
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING id, branch_id, name, address, gps_lat, gps_lng,
		          licence_number, phone, email, operating_hours,
		          currency, vat_rate, receipt_header, receipt_footer,
		          receipt_number_format, is_active, created_at, updated_at
	`,
		req.BranchID, req.Name, req.Address, req.GPSLat, req.GPSLng,
		req.LicenceNumber, req.Phone, req.Email, req.OperatingHours,
		req.Currency, req.VATRate, req.ReceiptHeader, req.ReceiptFooter, req.ReceiptNumberFormat,
	)

	s, err := scanStation(row)
	if err != nil {
		return nil, fmt.Errorf("insert station: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "station", EntityID: s.ID,
		Action: "create", ActorID: userID, IPAddress: ip,
	})
	return &s, nil
}

func (r *Repository) UpdateStation(ctx context.Context, tenant, id string, req UpdateStationReq, userID, ip string) (*Station, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	row := conn.QueryRow(ctx, `
		UPDATE stations SET
			name                  = COALESCE($2,  name),
			address               = COALESCE($3,  address),
			gps_lat               = COALESCE($4,  gps_lat),
			gps_lng               = COALESCE($5,  gps_lng),
			licence_number        = COALESCE($6,  licence_number),
			phone                 = COALESCE($7,  phone),
			email                 = COALESCE($8,  email),
			operating_hours       = COALESCE($9,  operating_hours),
			currency              = COALESCE($10, currency),
			vat_rate              = COALESCE($11, vat_rate),
			receipt_header        = COALESCE($12, receipt_header),
			receipt_footer        = COALESCE($13, receipt_footer),
			receipt_number_format = COALESCE($14, receipt_number_format),
			is_active             = COALESCE($15, is_active),
			updated_at            = NOW()
		WHERE id = $1
		RETURNING id, branch_id, name, address, gps_lat, gps_lng,
		          licence_number, phone, email, operating_hours,
		          currency, vat_rate, receipt_header, receipt_footer,
		          receipt_number_format, is_active, created_at, updated_at
	`,
		id, req.Name, req.Address, req.GPSLat, req.GPSLng,
		req.LicenceNumber, req.Phone, req.Email, req.OperatingHours,
		req.Currency, req.VATRate, req.ReceiptHeader, req.ReceiptFooter,
		req.ReceiptNumberFormat, req.IsActive,
	)

	s, err := scanStation(row)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update station: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "station", EntityID: s.ID,
		Action: "update", ActorID: userID, IPAddress: ip,
	})
	return &s, nil
}

// ─── Pump operations ──────────────────────────────────────────────────────────

func (r *Repository) ListPumpsByStation(ctx context.Context, tenant, stationID string) ([]Pump, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, station_id, name, serial_number, is_active, created_at, updated_at
		FROM pumps WHERE station_id = $1 ORDER BY name
	`, stationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Pump
	for rows.Next() {
		var p Pump
		if err := rows.Scan(&p.ID, &p.StationID, &p.Name, &p.SerialNumber, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetPump(ctx context.Context, tenant, id string) (*Pump, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var p Pump
	err = conn.QueryRow(ctx, `
		SELECT id, station_id, name, serial_number, is_active, created_at, updated_at
		FROM pumps WHERE id = $1
	`, id).Scan(&p.ID, &p.StationID, &p.Name, &p.SerialNumber, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &p, err
}

func (r *Repository) CreatePump(ctx context.Context, tenant string, req CreatePumpReq, userID, ip string) (*Pump, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var p Pump
	err = conn.QueryRow(ctx, `
		INSERT INTO pumps (station_id, name, serial_number)
		VALUES ($1, $2, $3)
		RETURNING id, station_id, name, serial_number, is_active, created_at, updated_at
	`, req.StationID, req.Name, req.SerialNumber).
		Scan(&p.ID, &p.StationID, &p.Name, &p.SerialNumber, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert pump: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "pump", EntityID: p.ID,
		Action: "create", ActorID: userID, IPAddress: ip,
	})
	return &p, nil
}

func (r *Repository) UpdatePump(ctx context.Context, tenant, id string, req UpdatePumpReq, userID, ip string) (*Pump, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var p Pump
	err = conn.QueryRow(ctx, `
		UPDATE pumps SET
			name          = COALESCE($2, name),
			serial_number = COALESCE($3, serial_number),
			is_active     = COALESCE($4, is_active),
			updated_at    = NOW()
		WHERE id = $1
		RETURNING id, station_id, name, serial_number, is_active, created_at, updated_at
	`, id, req.Name, req.SerialNumber, req.IsActive).
		Scan(&p.ID, &p.StationID, &p.Name, &p.SerialNumber, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update pump: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "pump", EntityID: p.ID,
		Action: "update", ActorID: userID, IPAddress: ip,
	})
	return &p, nil
}

func (r *Repository) DeletePump(ctx context.Context, tenant, id, userID, ip string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `DELETE FROM pumps WHERE id = $1`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrPumpHasAssociatedData
		}
		return fmt.Errorf("delete pump: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{
		EntityType: "pump", EntityID: id,
		Action: "delete", ActorID: userID, IPAddress: ip,
	})
	return nil
}

// ─── Nozzle operations ────────────────────────────────────────────────────────

func (r *Repository) ListNozzlesByStation(ctx context.Context, tenant, stationID string) ([]Nozzle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT n.id, n.pump_id, n.label, n.fuel_product, n.source, n.is_active, n.created_at, n.updated_at
		FROM nozzles n
		JOIN pumps p ON p.id = n.pump_id
		WHERE p.station_id = $1 AND n.is_active = true
		ORDER BY n.label
	`, stationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Nozzle
	for rows.Next() {
		var n Nozzle
		if err := rows.Scan(&n.ID, &n.PumpID, &n.Label, &n.FuelProduct, &n.Source, &n.IsActive, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *Repository) ListNozzlesByPump(ctx context.Context, tenant, pumpID string) ([]Nozzle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, pump_id, label, fuel_product, source, is_active, created_at, updated_at
		FROM nozzles WHERE pump_id = $1 ORDER BY label
	`, pumpID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Nozzle
	for rows.Next() {
		var n Nozzle
		if err := rows.Scan(&n.ID, &n.PumpID, &n.Label, &n.FuelProduct, &n.Source, &n.IsActive, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *Repository) GetNozzle(ctx context.Context, tenant, id string) (*Nozzle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var n Nozzle
	err = conn.QueryRow(ctx, `
		SELECT id, pump_id, label, fuel_product, source, is_active, created_at, updated_at
		FROM nozzles WHERE id = $1
	`, id).Scan(&n.ID, &n.PumpID, &n.Label, &n.FuelProduct, &n.Source, &n.IsActive, &n.CreatedAt, &n.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &n, err
}

func (r *Repository) CreateNozzle(ctx context.Context, tenant string, req CreateNozzleReq, userID, ip string) (*Nozzle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var n Nozzle
	err = conn.QueryRow(ctx, `
		INSERT INTO nozzles (pump_id, label, fuel_product)
		VALUES ($1, $2, $3)
		RETURNING id, pump_id, label, fuel_product, source, is_active, created_at, updated_at
	`, req.PumpID, req.Label, req.FuelProduct).
		Scan(&n.ID, &n.PumpID, &n.Label, &n.FuelProduct, &n.Source, &n.IsActive, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert nozzle: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "nozzle", EntityID: n.ID,
		Action: "create", ActorID: userID, IPAddress: ip,
	})
	return &n, nil
}

func (r *Repository) UpdateNozzle(ctx context.Context, tenant, id string, req UpdateNozzleReq, userID, ip string) (*Nozzle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var n Nozzle
	err = conn.QueryRow(ctx, `
		UPDATE nozzles SET
			label        = COALESCE($2, label),
			fuel_product = COALESCE($3, fuel_product),
			is_active    = COALESCE($4, is_active),
			updated_at   = NOW()
		WHERE id = $1
		RETURNING id, pump_id, label, fuel_product, source, is_active, created_at, updated_at
	`, id, req.Label, req.FuelProduct, req.IsActive).
		Scan(&n.ID, &n.PumpID, &n.Label, &n.FuelProduct, &n.Source, &n.IsActive, &n.CreatedAt, &n.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update nozzle: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "nozzle", EntityID: n.ID,
		Action: "update", ActorID: userID, IPAddress: ip,
	})
	return &n, nil
}

// ─── Scan helpers ─────────────────────────────────────────────────────────────

// scanStation reads a Station from any pgx row (query row or single row).
// Centralised here so the 18-column SELECT is only written once.
type scannable interface {
	Scan(dest ...any) error
}

func scanStation(row scannable) (Station, error) {
	var s Station
	err := row.Scan(
		&s.ID, &s.BranchID, &s.Name, &s.Address,
		&s.GPSLat, &s.GPSLng, &s.LicenceNumber, &s.Phone, &s.Email,
		&s.OperatingHours, &s.Currency, &s.VATRate,
		&s.ReceiptHeader, &s.ReceiptFooter, &s.ReceiptNumberFormat,
		&s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}
