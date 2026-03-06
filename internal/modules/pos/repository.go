package pos

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
	"fuel-erp/internal/modules/fleet"
)

type Repository struct {
	pool      *pgxpool.Pool
	fleetRepo *fleet.Repository
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, fleetRepo: fleet.NewRepository(pool)}
}

// ─── Scan helpers ─────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanSale(row scannable) (*Sale, error) {
	var s Sale
	err := row.Scan(
		&s.ID, &s.ReceiptNumber, &s.ShiftID, &s.NozzleID, &s.CashierID,
		&s.FuelProduct, &s.QuantityLitres, &s.UnitPrice, &s.TotalAmount,
		&s.PaymentMethod, &s.Status,
		&s.FleetAccountID, &s.FleetVehicleID,
		&s.VoidedBy, &s.VoidedAt, &s.VoidReason,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

const saleColumns = `
	id, receipt_number, shift_id, nozzle_id, cashier_id,
	fuel_product, quantity_litres, unit_price, total_amount,
	payment_method, status,
	fleet_account_id, fleet_vehicle_id,
	voided_by, voided_at, COALESCE(void_reason,''),
	created_at, updated_at
`

// ─── Create sale ──────────────────────────────────────────────────────────────

func (r *Repository) CreateSale(ctx context.Context, tenant, cashierID string, req CreateSaleReq) (*Sale, error) {
	// Validate fleet account for credit sales before touching the DB
	if req.PaymentMethod == PaymentCredit {
		if req.FleetAccountID == nil {
			return nil, errors.New("fleet_account_id is required for credit sales")
		}
		totalAmount := req.QuantityLitres * req.UnitPrice
		if err := r.fleetRepo.ChargeAccount(ctx, tenant, *req.FleetAccountID, req.FleetVehicleID, totalAmount, req.FuelProduct); err != nil {
			return nil, err
		}
	}

	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Generate receipt number using the sequence
	var receiptNum string
	err = conn.QueryRow(ctx, `SELECT 'RCP-' || LPAD(nextval('receipt_seq')::TEXT, 6, '0')`).Scan(&receiptNum)
	if err != nil {
		return nil, fmt.Errorf("generate receipt number: %w", err)
	}

	if req.PaymentMethod == "" {
		req.PaymentMethod = PaymentCash
	}

	sale, err := scanSale(conn.QueryRow(ctx, `
		INSERT INTO sales
			(receipt_number, shift_id, nozzle_id, cashier_id,
			 fuel_product, quantity_litres, unit_price, payment_method,
			 fleet_account_id, fleet_vehicle_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING`+saleColumns,
		receiptNum, req.ShiftID, req.NozzleID, cashierID,
		req.FuelProduct, req.QuantityLitres, req.UnitPrice, req.PaymentMethod,
		req.FleetAccountID, req.FleetVehicleID,
	))
	if err != nil {
		return nil, fmt.Errorf("create sale: %w", err)
	}
	return sale, nil
}

// ─── List sales by shift ──────────────────────────────────────────────────────

func (r *Repository) ListSales(ctx context.Context, tenant, shiftID string) ([]Sale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx,
		`SELECT`+saleColumns+`FROM sales WHERE shift_id = $1 ORDER BY created_at`, shiftID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Sale
	for rows.Next() {
		s, err := scanSale(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *s)
	}
	return list, rows.Err()
}

// ─── Get sale ─────────────────────────────────────────────────────────────────

func (r *Repository) GetSale(ctx context.Context, tenant, id string) (*Sale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	sale, err := scanSale(conn.QueryRow(ctx,
		`SELECT`+saleColumns+`FROM sales WHERE id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sale, nil
}

// ─── Void sale ────────────────────────────────────────────────────────────────

func (r *Repository) VoidSale(ctx context.Context, tenant, id, voidedByID string, req VoidSaleReq) (*Sale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	sale, err := scanSale(conn.QueryRow(ctx, `
		UPDATE sales SET
			status      = 'void',
			voided_by   = $2,
			voided_at   = NOW(),
			void_reason = NULLIF($3,''),
			updated_at  = NOW()
		WHERE id = $1 AND status = 'completed'
		RETURNING`+saleColumns,
		id, voidedByID, req.Reason,
	))
	if err == pgx.ErrNoRows {
		return nil, nil // not found or already voided
	}
	if err != nil {
		return nil, fmt.Errorf("void sale: %w", err)
	}
	return sale, nil
}

// ─── Drive-off ────────────────────────────────────────────────────────────────

func (r *Repository) CreateDriveOff(ctx context.Context, tenant, cashierID string, req CreateDriveOffReq) (*DriveOff, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var d DriveOff
	err = conn.QueryRow(ctx, `
		INSERT INTO drive_offs
			(shift_id, nozzle_id, cashier_id, fuel_product,
			 quantity_litres, unit_price, vehicle_reg, description)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),NULLIF($8,''))
		RETURNING id, shift_id, nozzle_id, cashier_id,
		          fuel_product, quantity_litres, unit_price, estimated_amount,
		          COALESCE(vehicle_reg,''), COALESCE(description,''), created_at
	`,
		req.ShiftID, req.NozzleID, cashierID, req.FuelProduct,
		req.QuantityLitres, req.UnitPrice, req.VehicleReg, req.Description,
	).Scan(
		&d.ID, &d.ShiftID, &d.NozzleID, &d.CashierID,
		&d.FuelProduct, &d.QuantityLitres, &d.UnitPrice, &d.EstimatedAmount,
		&d.VehicleReg, &d.Description, &d.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create drive-off: %w", err)
	}
	return &d, nil
}
