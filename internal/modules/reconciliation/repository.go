package reconciliation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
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

// ─── Audit helper ─────────────────────────────────────────────────────────────

type auditEntry struct {
	EntityType string
	EntityID   string
	Action     string
	Payload    interface{}
	ActorID    string
	IPAddress  string
}

func writeAudit(ctx context.Context, conn *pgxpool.Conn, e auditEntry) {
	var payloadJSON []byte
	if e.Payload != nil {
		payloadJSON, _ = json.Marshal(e.Payload)
	}
	_, _ = conn.Exec(ctx,
		`INSERT INTO audit_log (entity_type, entity_id, action, payload, actor_id, ip_address)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		e.EntityType, e.EntityID, e.Action, payloadJSON, e.ActorID, e.IPAddress,
	)
}

// ─── Theoretical stock computation ───────────────────────────────────────────

// ComputeTheoretical calculates the theoretical stock position for a tank over a
// date range without persisting the result.
func (r *Repository) ComputeTheoretical(ctx context.Context, tenant, tankID, from, to string) (*TheoreticalStockResult, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	periodStart, err := time.Parse("2006-01-02", from)
	if err != nil {
		return nil, fmt.Errorf("invalid from date: %w", err)
	}
	periodEnd, err := time.Parse("2006-01-02", to)
	if err != nil {
		return nil, fmt.Errorf("invalid to date: %w", err)
	}
	// exclusive upper bounds for range queries
	periodStartNext := periodStart.AddDate(0, 0, 1)
	periodEndNext := periodEnd.AddDate(0, 0, 1)

	// 1. Tank info
	var stationID, name, fuelProduct string
	err = conn.QueryRow(ctx,
		`SELECT station_id, name, fuel_product FROM tanks WHERE id = $1`,
		tankID,
	).Scan(&stationID, &name, &fuelProduct)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("tank not found")
		}
		return nil, fmt.Errorf("get tank: %w", err)
	}

	// 2. Opening dip — most recent dip on or before period_start
	var openingVolume float64
	err = conn.QueryRow(ctx,
		`SELECT volume_litres FROM tank_dips
		 WHERE tank_id = $1 AND recorded_at < $2
		 ORDER BY recorded_at DESC LIMIT 1`,
		tankID, periodStartNext,
	).Scan(&openingVolume)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoOpeningDip
	}
	if err != nil {
		return nil, fmt.Errorf("get opening dip: %w", err)
	}

	// 3. Deliveries in period + weighted average cost price
	var deliveriesIn float64
	var avgCostPrice *float64
	err = conn.QueryRow(ctx, `
		SELECT
		    COALESCE(SUM(quantity_litres), 0),
		    CASE
		        WHEN SUM(CASE WHEN cost_price_per_litre IS NOT NULL THEN quantity_litres ELSE 0 END) > 0
		        THEN SUM(CASE WHEN cost_price_per_litre IS NOT NULL THEN quantity_litres * cost_price_per_litre ELSE 0 END)
		             / SUM(CASE WHEN cost_price_per_litre IS NOT NULL THEN quantity_litres ELSE 0 END)
		        ELSE NULL
		    END
		FROM deliveries
		WHERE tank_id = $1 AND delivered_at >= $2 AND delivered_at < $3`,
		tankID, periodStart, periodEndNext,
	).Scan(&deliveriesIn, &avgCostPrice)
	if err != nil {
		return nil, fmt.Errorf("sum deliveries: %w", err)
	}

	// 4. Sales out — fuel sold through nozzles linked to the same fuel_product
	//    within shifts that opened during the period for this station
	var salesOut float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(s.quantity_litres), 0)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE sh.station_id = $1
		  AND s.fuel_product = $2
		  AND s.status = 'completed'
		  AND sh.opened_at >= $3
		  AND sh.opened_at < $4`,
		stationID, fuelProduct, periodStart, periodEndNext,
	).Scan(&salesOut)
	if err != nil {
		return nil, fmt.Errorf("sum sales: %w", err)
	}

	// 5. Actual dip — most recent dip on or before period_end
	var actualStock float64
	err = conn.QueryRow(ctx,
		`SELECT volume_litres FROM tank_dips
		 WHERE tank_id = $1 AND recorded_at < $2
		 ORDER BY recorded_at DESC LIMIT 1`,
		tankID, periodEndNext,
	).Scan(&actualStock)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("get actual dip: %w", err)
	}
	// if no closing dip exists, actual_stock stays 0

	theoretical := openingVolume + deliveriesIn - salesOut
	variance := actualStock - theoretical

	var variancePct float64
	if theoretical != 0 {
		variancePct = variance / theoretical * 100
	}

	var shrinkageCost *float64
	if avgCostPrice != nil && variance < 0 {
		cost := math.Abs(variance) * *avgCostPrice
		shrinkageCost = &cost
	}

	return &TheoreticalStockResult{
		TankID:           tankID,
		TankName:         name,
		FuelProduct:      fuelProduct,
		StationID:        stationID,
		PeriodStart:      periodStart,
		PeriodEnd:        periodEnd,
		OpeningVolume:    openingVolume,
		DeliveriesIn:     deliveriesIn,
		SalesOut:         salesOut,
		TheoreticalStock: theoretical,
		ActualStock:      actualStock,
		VarianceLitres:   variance,
		VariancePct:      variancePct,
		AvgCostPrice:     avgCostPrice,
		ShrinkageCost:    shrinkageCost,
	}, nil
}

// ─── Reconciliation CRUD ──────────────────────────────────────────────────────

const reconColumns = `
	id, station_id, tank_id, period_start, period_end, status,
	opening_volume, deliveries_in, sales_out, theoretical_stock, actual_stock,
	variance_litres, variance_pct, avg_cost_price, shrinkage_cost,
	submitted_by, submitted_at, reviewed_by, reviewed_at, COALESCE(review_notes,''),
	created_at, updated_at
`

func scanRecon(row pgx.Row) (*StockReconciliation, error) {
	var rec StockReconciliation
	err := row.Scan(
		&rec.ID, &rec.StationID, &rec.TankID,
		&rec.PeriodStart, &rec.PeriodEnd, &rec.Status,
		&rec.OpeningVolume, &rec.DeliveriesIn, &rec.SalesOut,
		&rec.TheoreticalStock, &rec.ActualStock,
		&rec.VarianceLitres, &rec.VariancePct,
		&rec.AvgCostPrice, &rec.ShrinkageCost,
		&rec.SubmittedBy, &rec.SubmittedAt,
		&rec.ReviewedBy, &rec.ReviewedAt, &rec.ReviewNotes,
		&rec.CreatedAt, &rec.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// CreateReconciliation computes theoretical stock, then persists a draft record.
func (r *Repository) CreateReconciliation(ctx context.Context, tenant string, req CreateReconReq, userID, ip string) (*StockReconciliation, error) {
	result, err := r.ComputeTheoretical(ctx, tenant, req.TankID, req.PeriodStart, req.PeriodEnd)
	if err != nil {
		return nil, err
	}

	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rec, err := scanRecon(conn.QueryRow(ctx, `
		INSERT INTO stock_reconciliations (
		    station_id, tank_id, period_start, period_end,
		    opening_volume, deliveries_in, sales_out,
		    theoretical_stock, actual_stock,
		    variance_litres, variance_pct,
		    avg_cost_price, shrinkage_cost
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING `+reconColumns,
		result.StationID, req.TankID, req.PeriodStart, req.PeriodEnd,
		result.OpeningVolume, result.DeliveriesIn, result.SalesOut,
		result.TheoreticalStock, result.ActualStock,
		result.VarianceLitres, result.VariancePct,
		result.AvgCostPrice, result.ShrinkageCost,
	))
	if err != nil {
		return nil, fmt.Errorf("insert reconciliation: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "stock_reconciliation",
		EntityID:   rec.ID,
		Action:     "create",
		ActorID:    userID,
		IPAddress:  ip,
	})
	return rec, nil
}

func (r *Repository) GetReconciliation(ctx context.Context, tenant, id string) (*StockReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rec, err := scanRecon(conn.QueryRow(ctx,
		`SELECT `+reconColumns+` FROM stock_reconciliations WHERE id = $1`, id,
	))
	if err != nil {
		return nil, err
	}

	// Fetch shrinkage allocations
	rows, err := conn.Query(ctx,
		`SELECT id, reconciliation_id, category, litres, COALESCE(notes,''), created_at
		 FROM shrinkage_allocations WHERE reconciliation_id = $1 ORDER BY created_at`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("list shrinkage: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var s ShrinkageAllocation
		if err := rows.Scan(&s.ID, &s.ReconciliationID, &s.Category, &s.Litres, &s.Notes, &s.CreatedAt); err != nil {
			return nil, err
		}
		rec.Shrinkage = append(rec.Shrinkage, s)
	}
	return rec, rows.Err()
}

func (r *Repository) ListReconciliations(ctx context.Context, tenant, stationID, tankID, status, from, to string) ([]StockReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT ` + reconColumns + ` FROM stock_reconciliations WHERE 1=1`
	args := []interface{}{}
	i := 1

	if stationID != "" {
		q += fmt.Sprintf(` AND station_id = $%d`, i)
		args = append(args, stationID)
		i++
	}
	if tankID != "" {
		q += fmt.Sprintf(` AND tank_id = $%d`, i)
		args = append(args, tankID)
		i++
	}
	if status != "" {
		q += fmt.Sprintf(` AND status = $%d`, i)
		args = append(args, status)
		i++
	}
	if from != "" {
		q += fmt.Sprintf(` AND period_start >= $%d`, i)
		args = append(args, from)
		i++
	}
	if to != "" {
		q += fmt.Sprintf(` AND period_end <= $%d`, i)
		args = append(args, to)
		i++
	}
	_ = i
	q += ` ORDER BY period_start DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list reconciliations: %w", err)
	}
	defer rows.Close()

	var list []StockReconciliation
	for rows.Next() {
		rec, err := scanRecon(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rec)
	}
	return list, rows.Err()
}

// ─── Workflow transitions ─────────────────────────────────────────────────────

func (r *Repository) SubmitReconciliation(ctx context.Context, tenant, id, userID, ip string) (*StockReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var currentStatus string
	if err := conn.QueryRow(ctx, `SELECT status FROM stock_reconciliations WHERE id = $1`, id).Scan(&currentStatus); err != nil {
		return nil, err
	}
	if currentStatus != "draft" {
		return nil, ErrReconciliationNotDraft
	}

	rec, err := scanRecon(conn.QueryRow(ctx, `
		UPDATE stock_reconciliations
		SET status = 'submitted', submitted_by = $2, submitted_at = NOW(), updated_at = NOW()
		WHERE id = $1
		RETURNING `+reconColumns,
		id, userID,
	))
	if err != nil {
		return nil, fmt.Errorf("submit reconciliation: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{EntityType: "stock_reconciliation", EntityID: id, Action: "submit", ActorID: userID, IPAddress: ip})
	return rec, nil
}

func (r *Repository) ApproveReconciliation(ctx context.Context, tenant, id, userID, notes, ip string) (*StockReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var currentStatus string
	if err := conn.QueryRow(ctx, `SELECT status FROM stock_reconciliations WHERE id = $1`, id).Scan(&currentStatus); err != nil {
		return nil, err
	}
	if currentStatus != "submitted" {
		return nil, ErrReconciliationNotSubmitted
	}

	rec, err := scanRecon(conn.QueryRow(ctx, `
		UPDATE stock_reconciliations
		SET status = 'approved', reviewed_by = $2, reviewed_at = NOW(),
		    review_notes = NULLIF($3,''), updated_at = NOW()
		WHERE id = $1
		RETURNING `+reconColumns,
		id, userID, notes,
	))
	if err != nil {
		return nil, fmt.Errorf("approve reconciliation: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{EntityType: "stock_reconciliation", EntityID: id, Action: "approve", ActorID: userID, IPAddress: ip})
	return rec, nil
}

func (r *Repository) RejectReconciliation(ctx context.Context, tenant, id, userID, notes, ip string) (*StockReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var currentStatus string
	if err := conn.QueryRow(ctx, `SELECT status FROM stock_reconciliations WHERE id = $1`, id).Scan(&currentStatus); err != nil {
		return nil, err
	}
	if currentStatus != "submitted" {
		return nil, ErrReconciliationNotSubmitted
	}

	rec, err := scanRecon(conn.QueryRow(ctx, `
		UPDATE stock_reconciliations
		SET status = 'rejected', reviewed_by = $2, reviewed_at = NOW(),
		    review_notes = NULLIF($3,''), updated_at = NOW()
		WHERE id = $1
		RETURNING `+reconColumns,
		id, userID, notes,
	))
	if err != nil {
		return nil, fmt.Errorf("reject reconciliation: %w", err)
	}

	writeAudit(ctx, conn, auditEntry{EntityType: "stock_reconciliation", EntityID: id, Action: "reject", ActorID: userID, IPAddress: ip})
	return rec, nil
}

// ─── Shrinkage allocations ────────────────────────────────────────────────────

func (r *Repository) AddShrinkageAllocation(ctx context.Context, tenant, reconciliationID string, req AddShrinkageReq) (*ShrinkageAllocation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var s ShrinkageAllocation
	err = conn.QueryRow(ctx, `
		INSERT INTO shrinkage_allocations (reconciliation_id, category, litres, notes)
		VALUES ($1, $2, $3, NULLIF($4,''))
		RETURNING id, reconciliation_id, category, litres, COALESCE(notes,''), created_at`,
		reconciliationID, req.Category, req.Litres, req.Notes,
	).Scan(&s.ID, &s.ReconciliationID, &s.Category, &s.Litres, &s.Notes, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert shrinkage allocation: %w", err)
	}
	return &s, nil
}

// ─── Analytics ────────────────────────────────────────────────────────────────

func (r *Repository) GetVarianceTrend(ctx context.Context, tenant, tankID string, months int) ([]VarianceTrendEntry, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	if months <= 0 || months > 60 {
		months = 12
	}

	rows, err := conn.Query(ctx, `
		SELECT
		    TO_CHAR(period_start, 'YYYY-MM') AS month,
		    SUM(theoretical_stock)           AS theoretical_vol,
		    SUM(actual_stock)                AS actual_vol,
		    SUM(variance_litres)             AS variance_litres,
		    CASE WHEN SUM(theoretical_stock) != 0
		         THEN SUM(variance_litres) / SUM(theoretical_stock) * 100
		         ELSE 0 END                  AS variance_pct
		FROM stock_reconciliations
		WHERE tank_id = $1 AND status = 'approved'
		GROUP BY month
		ORDER BY month DESC
		LIMIT $2`,
		tankID, months,
	)
	if err != nil {
		return nil, fmt.Errorf("variance trend: %w", err)
	}
	defer rows.Close()

	var trend []VarianceTrendEntry
	for rows.Next() {
		var e VarianceTrendEntry
		if err := rows.Scan(&e.Month, &e.TheoreticalVol, &e.ActualVol, &e.VarianceLitres, &e.VariancePct); err != nil {
			return nil, err
		}
		trend = append(trend, e)
	}
	return trend, rows.Err()
}

func (r *Repository) GetSupplierPerformance(ctx context.Context, tenant, stationID, from, to string) ([]SupplierDelivery, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT id, tank_id, supplier, COALESCE(delivery_note,''), fuel_product,
		         quantity_litres, cost_price_per_litre,
		         CASE WHEN cost_price_per_litre IS NOT NULL THEN quantity_litres * cost_price_per_litre ELSE NULL END,
		         delivered_at
		  FROM deliveries WHERE station_id = $1`
	args := []interface{}{stationID}
	i := 2

	if from != "" {
		q += fmt.Sprintf(` AND delivered_at >= $%d`, i)
		args = append(args, from)
		i++
	}
	if to != "" {
		q += fmt.Sprintf(` AND delivered_at < $%d`, i)
		args = append(args, to)
	}
	q += ` ORDER BY delivered_at DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("supplier performance: %w", err)
	}
	defer rows.Close()

	var list []SupplierDelivery
	for rows.Next() {
		var d SupplierDelivery
		if err := rows.Scan(
			&d.DeliveryID, &d.TankID, &d.Supplier, &d.DeliveryNote, &d.FuelProduct,
			&d.DeliveredLitres, &d.CostPerLitre, &d.TotalCost, &d.DeliveredAt,
		); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *Repository) GetYTDShrinkageCost(ctx context.Context, tenant, stationID string, year int) (*YTDShrinkageCost, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var result YTDShrinkageCost
	result.Year = year
	err = conn.QueryRow(ctx, `
		SELECT
		    COALESCE(SUM(ABS(variance_litres)), 0),
		    COALESCE(SUM(COALESCE(shrinkage_cost, 0)), 0)
		FROM stock_reconciliations
		WHERE station_id = $1
		  AND EXTRACT(YEAR FROM period_start) = $2
		  AND status = 'approved'
		  AND variance_litres < 0`,
		stationID, year,
	).Scan(&result.TotalShrinkageLitres, &result.TotalShrinkageCost)
	if err != nil {
		return nil, fmt.Errorf("ytd shrinkage cost: %w", err)
	}
	return &result, nil
}
