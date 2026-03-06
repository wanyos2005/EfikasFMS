package stock

import (
	"context"
	"fmt"
	"time"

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

// ─── Tanks ────────────────────────────────────────────────────────────────────

const tankColumns = `id, station_id, name, fuel_product, capacity_litres, is_active, created_at, updated_at`

func scanTank(row pgx.Row) (*Tank, error) {
	var t Tank
	err := row.Scan(
		&t.ID, &t.StationID, &t.Name, &t.FuelProduct,
		&t.CapacityLitres, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) ListTanks(ctx context.Context, tenant, stationID string) ([]Tank, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var (
		rows pgx.Rows
		qErr error
	)
	if stationID != "" {
		rows, qErr = conn.Query(ctx,
			`SELECT `+tankColumns+` FROM tanks WHERE station_id = $1 ORDER BY name`,
			stationID,
		)
	} else {
		rows, qErr = conn.Query(ctx,
			`SELECT `+tankColumns+` FROM tanks ORDER BY name`,
		)
	}
	if qErr != nil {
		return nil, fmt.Errorf("list tanks: %w", qErr)
	}
	defer rows.Close()

	var tanks []Tank
	for rows.Next() {
		t, err := scanTank(rows)
		if err != nil {
			return nil, err
		}
		tanks = append(tanks, *t)
	}
	return tanks, rows.Err()
}

func (r *Repository) CreateTank(ctx context.Context, tenant, stationID string, req CreateTankReq) (*Tank, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tank, err := scanTank(conn.QueryRow(ctx, `
		INSERT INTO tanks (station_id, name, fuel_product, capacity_litres)
		VALUES ($1, $2, $3, $4)
		RETURNING `+tankColumns,
		stationID, req.Name, req.FuelProduct, req.CapacityLitres,
	))
	if err != nil {
		return nil, fmt.Errorf("create tank: %w", err)
	}
	return tank, nil
}

// ─── Tank dips ────────────────────────────────────────────────────────────────

const dipColumns = `id, tank_id, shift_id, dip_cm, volume_litres, recorded_by, recorded_at, created_at`

func scanDip(row pgx.Row) (*TankDip, error) {
	var d TankDip
	err := row.Scan(
		&d.ID, &d.TankID, &d.ShiftID,
		&d.DipCm, &d.VolumeLitres,
		&d.RecordedBy, &d.RecordedAt, &d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) ListDips(ctx context.Context, tenant, tankID string, limit int) ([]TankDip, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx,
		`SELECT `+dipColumns+` FROM tank_dips WHERE tank_id = $1
		 ORDER BY recorded_at DESC LIMIT $2`,
		tankID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list dips: %w", err)
	}
	defer rows.Close()

	var dips []TankDip
	for rows.Next() {
		d, err := scanDip(rows)
		if err != nil {
			return nil, err
		}
		dips = append(dips, *d)
	}
	return dips, rows.Err()
}

func (r *Repository) CreateDip(ctx context.Context, tenant, recorderID string, req CreateDipReq) (*TankDip, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// shift_id is optional — pass NULL if blank
	var shiftID *string
	if req.ShiftID != "" {
		shiftID = &req.ShiftID
	}

	dip, err := scanDip(conn.QueryRow(ctx, `
		INSERT INTO tank_dips (tank_id, shift_id, dip_cm, volume_litres, recorded_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+dipColumns,
		req.TankID, shiftID, req.DipCm, req.VolumeLitres, recorderID,
	))
	if err != nil {
		return nil, fmt.Errorf("create dip: %w", err)
	}
	return dip, nil
}

// ─── Deliveries ───────────────────────────────────────────────────────────────

const deliveryColumns = `
	id, station_id, tank_id, fuel_product, quantity_litres,
	supplier, COALESCE(delivery_note,''), delivered_at, received_by, cost_price_per_litre,
	purchase_order_id, COALESCE(po_matching_status,'unmatched'), po_variance_litres, created_at`

func scanDelivery(row pgx.Row) (*Delivery, error) {
	var d Delivery
	err := row.Scan(
		&d.ID, &d.StationID, &d.TankID, &d.FuelProduct, &d.QuantityLitres,
		&d.Supplier, &d.DeliveryNote, &d.DeliveredAt, &d.ReceivedBy, &d.CostPricePerLitre,
		&d.PurchaseOrderID, &d.POMatchingStatus, &d.POVarianceLitres, &d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) ListDeliveries(ctx context.Context, tenant, stationID string, limit int) ([]Delivery, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var (
		rows pgx.Rows
		qErr error
	)
	if stationID != "" {
		rows, qErr = conn.Query(ctx,
			`SELECT `+deliveryColumns+` FROM deliveries
			 WHERE station_id = $1
			 ORDER BY delivered_at DESC LIMIT $2`,
			stationID, limit,
		)
	} else {
		rows, qErr = conn.Query(ctx,
			`SELECT `+deliveryColumns+` FROM deliveries
			 ORDER BY delivered_at DESC LIMIT $1`,
			limit,
		)
	}
	if qErr != nil {
		return nil, fmt.Errorf("list deliveries: %w", qErr)
	}
	defer rows.Close()

	var deliveries []Delivery
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, *d)
	}
	return deliveries, rows.Err()
}

func (r *Repository) CreateDelivery(ctx context.Context, tenant, stationID, receiverID string, req CreateDeliveryReq) (*Delivery, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Parse delivered_at; fall back to NOW()
	deliveredAt := time.Now()
	if req.DeliveredAt != "" {
		if t, err := time.Parse(time.RFC3339, req.DeliveredAt); err == nil {
			deliveredAt = t
		}
	}

	var costPrice interface{}
	if req.CostPricePerLitre > 0 {
		costPrice = req.CostPricePerLitre
	}

	// PO linking defaults
	var poID interface{}
	poMatchingStatus := "unmatched"
	var poVarianceLitres interface{}

	if req.PurchaseOrderID != "" {
		poID = req.PurchaseOrderID

		// Inline PO-matching SQL to avoid circular import with suppliers package.
		// Lock the PO row, validate status, find line item, update received_litres, determine match.
		matchStatus, varianceLitres, matchErr := matchDeliveryToPO(
			ctx, conn, req.PurchaseOrderID, req.TankID, req.FuelProduct, req.QuantityLitres,
		)
		if matchErr == nil {
			poMatchingStatus = matchStatus
			if varianceLitres != 0 {
				v := varianceLitres
				poVarianceLitres = v
			}
		}
		// If matching fails (e.g. wrong PO status), delivery still records as unmatched
	}

	delivery, err := scanDelivery(conn.QueryRow(ctx, `
		INSERT INTO deliveries
			(station_id, tank_id, fuel_product, quantity_litres,
			 supplier, delivery_note, delivered_at, received_by, cost_price_per_litre,
			 purchase_order_id, po_matching_status, po_variance_litres)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8,$9,$10,$11,$12)
		RETURNING `+deliveryColumns,
		stationID, req.TankID, req.FuelProduct, req.QuantityLitres,
		req.Supplier, req.DeliveryNote, deliveredAt, receiverID, costPrice,
		poID, poMatchingStatus, poVarianceLitres,
	))
	if err != nil {
		return nil, fmt.Errorf("create delivery: %w", err)
	}
	return delivery, nil
}

// matchDeliveryToPO performs PO matching inline (avoids circular import with suppliers package).
// It locks the PO, validates status, updates received_litres on the matching line item,
// recalculates PO status, and returns the matching outcome.
func matchDeliveryToPO(
	ctx context.Context, conn *pgxpool.Conn,
	poID, tankID, fuelProduct string, quantityLitres float64,
) (matchingStatus string, varianceLitres float64, err error) {
	// Lock PO and get current status
	var status string
	err = conn.QueryRow(ctx,
		`SELECT status FROM purchase_orders WHERE id=$1 FOR UPDATE`, poID,
	).Scan(&status)
	if err != nil {
		return "unmatched", 0, fmt.Errorf("lock po: %w", err)
	}
	if status != "approved" && status != "partially_delivered" {
		return "unmatched", 0, fmt.Errorf("po not in approved/partially_delivered status")
	}

	// Find matching line item
	var lineID string
	var orderedQty float64
	err = conn.QueryRow(ctx, `
		SELECT id, quantity_litres
		FROM po_line_items
		WHERE po_id=$1 AND tank_id=$2 AND fuel_product=$3
		LIMIT 1`,
		poID, tankID, fuelProduct,
	).Scan(&lineID, &orderedQty)
	if err != nil {
		return "unmatched", 0, fmt.Errorf("po line item not found: %w", err)
	}

	// Update received_litres
	_, err = conn.Exec(ctx,
		`UPDATE po_line_items SET received_litres = received_litres + $2 WHERE id = $1`,
		lineID, quantityLitres,
	)
	if err != nil {
		return "unmatched", 0, fmt.Errorf("update received_litres: %w", err)
	}

	// Determine match status: within 5% of ordered → matched
	variance := quantityLitres - orderedQty
	matchingStatus = "matched"
	if orderedQty > 0 && absFloat(variance/orderedQty) >= 0.05 {
		matchingStatus = "variance"
	}

	// Recompute PO status: fully_delivered if all line items satisfied
	var remaining int
	_ = conn.QueryRow(ctx, `
		SELECT COUNT(*) FROM po_line_items
		WHERE po_id=$1 AND (quantity_litres - received_litres) > 0`, poID,
	).Scan(&remaining)

	newPOStatus := "partially_delivered"
	if remaining == 0 {
		newPOStatus = "fully_delivered"
	}
	_, _ = conn.Exec(ctx,
		`UPDATE purchase_orders SET status=$2, updated_at=NOW() WHERE id=$1`, poID, newPOStatus,
	)

	return matchingStatus, variance, nil
}

func absFloat(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// ─── Delivery cost price patch ────────────────────────────────────────────────

func writeAudit(ctx context.Context, conn *pgxpool.Conn, entityType, entityID, action, actorID, ip string) {
	_, _ = conn.Exec(ctx,
		`INSERT INTO audit_log (entity_type, entity_id, action, actor_id, ip_address)
		 VALUES ($1, $2, $3, $4, $5)`,
		entityType, entityID, action, actorID, ip,
	)
}

func (r *Repository) UpdateDeliveryCostPrice(ctx context.Context, tenant, deliveryID string, req UpdateDeliveryCostReq, userID, ip string) (*Delivery, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var costPrice interface{}
	if req.CostPricePerLitre > 0 {
		costPrice = req.CostPricePerLitre
	}

	delivery, err := scanDelivery(conn.QueryRow(ctx,
		`UPDATE deliveries SET cost_price_per_litre = $2 WHERE id = $1 RETURNING `+deliveryColumns,
		deliveryID, costPrice,
	))
	if err != nil {
		return nil, fmt.Errorf("update delivery cost: %w", err)
	}
	writeAudit(ctx, conn, "delivery", deliveryID, "update_cost", userID, ip)
	return delivery, nil
}
