package shifts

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

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Scan helpers ─────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanShift(row scannable) (*Shift, error) {
	var s Shift
	err := row.Scan(
		&s.ID, &s.StationID, &s.CashierID, &s.TemplateID, &s.TemplateName,
		&s.Status, &s.OpenedAt, &s.ClosedAt,
		&s.OpeningCash, &s.ClosingCash,
		&s.Notes, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// shiftSelectCols is the column list for reading shifts joined with template name.
// Use with: FROM shifts s LEFT JOIN shift_templates st ON st.id = s.template_id
const shiftSelectCols = `
	s.id, s.station_id, s.cashier_id, s.template_id,
	COALESCE(st.name, ''), s.status,
	s.opened_at, s.closed_at,
	s.opening_cash, s.closing_cash,
	COALESCE(s.notes, ''), s.created_at, s.updated_at`

// shiftReturnCTE appends to a CTE named "s" to produce the same columns.
const shiftReturnCTE = `
	SELECT ` + shiftSelectCols + `
	FROM s
	LEFT JOIN shift_templates st ON st.id = s.template_id`

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var ErrShiftAlreadyOpen = errors.New("shift already open for this station")

// ─── Open shift ───────────────────────────────────────────────────────────────

func (r *Repository) OpenShift(ctx context.Context, tenant, stationID, cashierID string, req OpenShiftReq) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		WITH s AS (
			INSERT INTO shifts (station_id, cashier_id, opening_cash, notes, template_id)
			VALUES ($1, $2, $3, NULLIF($4, ''), $5)
			RETURNING *
		)`+shiftReturnCTE,
		stationID, cashierID, req.OpeningCash, req.Notes, req.TemplateID,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrShiftAlreadyOpen
		}
		return nil, fmt.Errorf("open shift: %w", err)
	}
	return s, nil
}

// ─── Get shift ────────────────────────────────────────────────────────────────

func (r *Repository) GetShift(ctx context.Context, tenant, id string) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		SELECT`+shiftSelectCols+`
		FROM shifts s
		LEFT JOIN shift_templates st ON st.id = s.template_id
		WHERE s.id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// ─── List shifts ──────────────────────────────────────────────────────────────

func (r *Repository) ListShifts(ctx context.Context, tenant string, f ListFilter) ([]Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT`+shiftSelectCols+`
		FROM shifts s
		LEFT JOIN shift_templates st ON st.id = s.template_id
		WHERE ($1::UUID IS NULL OR s.station_id = $1)
		  AND ($2::TEXT IS NULL OR s.status     = $2)
		ORDER BY s.opened_at DESC`,
		nullIfEmpty(string(f.StationID)),
		nullIfEmpty(string(f.Status)),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Shift, 0)
	for rows.Next() {
		s, err := scanShift(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *s)
	}
	return list, rows.Err()
}

// ─── Close shift ──────────────────────────────────────────────────────────────

func (r *Repository) CloseShift(ctx context.Context, tenant, id string, req CloseShiftReq) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		WITH s AS (
			UPDATE shifts SET
				status       = 'closed',
				closed_at    = NOW(),
				closing_cash = $2,
				notes        = CASE WHEN $3 = '' THEN notes ELSE $3 END,
				updated_at   = NOW()
			WHERE id = $1 AND status = 'open'
			RETURNING *
		)`+shiftReturnCTE,
		id, req.ClosingCash, req.Notes,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("close shift: %w", err)
	}
	return s, nil
}

// ─── Reopen shift ─────────────────────────────────────────────────────────────

func (r *Repository) ReopenShift(ctx context.Context, tenant, id string) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		WITH s AS (
			UPDATE shifts SET
				status     = 'open',
				closed_at  = NULL,
				updated_at = NOW()
			WHERE id = $1 AND status = 'closed'
			RETURNING *
		)`+shiftReturnCTE,
		id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrShiftAlreadyOpen
		}
		return nil, fmt.Errorf("reopen shift: %w", err)
	}
	return s, nil
}

// ─── Shift Templates ──────────────────────────────────────────────────────────

func scanTemplate(row scannable) (*ShiftTemplate, error) {
	var t ShiftTemplate
	err := row.Scan(
		&t.ID, &t.StationID, &t.Name,
		&t.StartTime, &t.EndTime,
		&t.OrderIndex, &t.IsActive,
		&t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

const templateCols = `
	id, station_id, name,
	to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI'),
	order_index, is_active,
	COALESCE(created_by::TEXT, ''), created_at, updated_at`

func (r *Repository) CreateTemplate(ctx context.Context, tenant, createdBy string, req CreateTemplateReq) (*ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	t, err := scanTemplate(conn.QueryRow(ctx, `
		INSERT INTO shift_templates (station_id, name, start_time, end_time, order_index, created_by)
		VALUES ($1, $2, $3::TIME, $4::TIME, $5, $6::UUID)
		RETURNING`+templateCols,
		req.StationID, req.Name, req.StartTime, req.EndTime, req.OrderIndex, nullIfEmpty(createdBy),
	))
	if err != nil {
		return nil, fmt.Errorf("create template: %w", err)
	}
	return t, nil
}

func (r *Repository) ListTemplates(ctx context.Context, tenant, stationID string) ([]ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT`+templateCols+`
		FROM shift_templates
		WHERE ($1::UUID IS NULL OR station_id = $1)
		ORDER BY station_id, order_index, name`,
		nullIfEmpty(stationID),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]ShiftTemplate, 0)
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *t)
	}
	return list, rows.Err()
}

func (r *Repository) GetTemplate(ctx context.Context, tenant, id string) (*ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	t, err := scanTemplate(conn.QueryRow(ctx,
		`SELECT`+templateCols+` FROM shift_templates WHERE id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *Repository) UpdateTemplate(ctx context.Context, tenant, id string, req UpdateTemplateReq) (*ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	t, err := scanTemplate(conn.QueryRow(ctx, `
		UPDATE shift_templates SET
			name        = COALESCE($2,          name),
			start_time  = COALESCE($3::TIME,    start_time),
			end_time    = COALESCE($4::TIME,    end_time),
			order_index = COALESCE($5,          order_index),
			is_active   = COALESCE($6,          is_active),
			updated_at  = NOW()
		WHERE id = $1
		RETURNING`+templateCols,
		id, req.Name, req.StartTime, req.EndTime, req.OrderIndex, req.IsActive,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update template: %w", err)
	}
	return t, nil
}

func (r *Repository) DeleteTemplate(ctx context.Context, tenant, id string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx,
		`UPDATE shift_templates SET is_active = false, updated_at = NOW() WHERE id = $1`, id,
	)
	return err
}

// ─── Pump Assignments ─────────────────────────────────────────────────────────

func scanAssignment(row scannable) (*PumpAssignment, error) {
	var a PumpAssignment
	err := row.Scan(
		&a.ID, &a.ShiftID, &a.PumpID, &a.CashierID, &a.AssignedAt,
		&a.PumpName, &a.CashierName,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// AssignPump upserts a cashier→pump assignment for the given shift.
// Re-assigning the same pump to a different cashier is allowed.
func (r *Repository) AssignPump(ctx context.Context, tenant, shiftID string, req AssignPumpReq) (*PumpAssignment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	a, err := scanAssignment(conn.QueryRow(ctx, `
		WITH ins AS (
			INSERT INTO shift_pump_assignments (shift_id, pump_id, cashier_id)
			VALUES ($1, $2, $3)
			ON CONFLICT (shift_id, pump_id) DO UPDATE
				SET cashier_id  = EXCLUDED.cashier_id,
				    assigned_at = NOW()
			RETURNING *
		)
		SELECT ins.id, ins.shift_id, ins.pump_id, ins.cashier_id, ins.assigned_at,
		       p.name, COALESCE(u.name, u.employee_id, '')
		FROM ins
		JOIN pumps p ON p.id = ins.pump_id
		JOIN users u ON u.id = ins.cashier_id`,
		shiftID, req.PumpID, req.CashierID,
	))
	if err != nil {
		return nil, fmt.Errorf("assign pump: %w", err)
	}
	return a, nil
}

func (r *Repository) ListAssignments(ctx context.Context, tenant, shiftID string) ([]PumpAssignment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT spa.id, spa.shift_id, spa.pump_id, spa.cashier_id, spa.assigned_at,
		       p.name, COALESCE(u.name, u.employee_id, '')
		FROM shift_pump_assignments spa
		JOIN pumps p ON p.id = spa.pump_id
		JOIN users u ON u.id = spa.cashier_id
		WHERE spa.shift_id = $1
		ORDER BY p.name`, shiftID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]PumpAssignment, 0)
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

func (r *Repository) RemoveAssignment(ctx context.Context, tenant, id string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx,
		`DELETE FROM shift_pump_assignments WHERE id = $1`, id,
	)
	return err
}

// ─── Reconciliation ───────────────────────────────────────────────────────────

// GetReconciliationPrefill returns form pre-fill data for an open shift.
func (r *Repository) GetReconciliationPrefill(ctx context.Context, tenant, shiftID string) (*ReconciliationPrefill, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var p ReconciliationPrefill
	var stationID string
	err = conn.QueryRow(ctx,
		`SELECT station_id, opening_cash FROM shifts WHERE id = $1`, shiftID,
	).Scan(&stationID, &p.OpeningCash)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("shift info: %w", err)
	}

	// Fuel sales breakdown
	err = conn.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN payment_method='cash'   THEN total_amount END), 0),
			COALESCE(SUM(CASE WHEN payment_method='mpesa'  THEN total_amount END), 0),
			COALESCE(SUM(CASE WHEN payment_method='card'   THEN total_amount END), 0),
			COALESCE(SUM(CASE WHEN payment_method='credit' THEN total_amount END), 0),
			COALESCE(SUM(total_amount), 0),
			COALESCE(SUM(quantity_litres), 0)
		FROM sales WHERE shift_id = $1 AND status = 'completed'`, shiftID,
	).Scan(&p.CashSales, &p.MpesaSales, &p.CardSales, &p.CreditSales, &p.TotalFuelRevenue, &p.POSVolumeSold)
	if err != nil {
		return nil, fmt.Errorf("sales breakdown: %w", err)
	}

	// Shop sales breakdown
	err = conn.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN payment_method='cash' THEN total_amount END), 0),
			COALESCE(SUM(total_amount), 0)
		FROM shop_sales WHERE shift_id = $1 AND status = 'completed'`, shiftID,
	).Scan(&p.ShopCashSales, &p.ShopTotalRevenue)
	if err != nil {
		return nil, fmt.Errorf("shop sales: %w", err)
	}

	// Nozzles with opening meter and POS volume
	nozzleRows, err := conn.Query(ctx, `
		SELECT n.id, n.label, n.fuel_product,
			COALESCE(pr.meter_value, 0),
			COALESCE((
				SELECT SUM(s.quantity_litres) FROM sales s
				WHERE s.nozzle_id = n.id AND s.shift_id = $1 AND s.status = 'completed'
			), 0)
		FROM nozzles n
		JOIN pumps p ON p.id = n.pump_id AND p.station_id = $2
		LEFT JOIN pump_readings pr ON pr.nozzle_id = n.id
			AND pr.shift_id = $1 AND pr.reading_type = 'opening'
		WHERE n.is_active = true
		ORDER BY n.label`, shiftID, stationID,
	)
	if err != nil {
		return nil, fmt.Errorf("nozzles: %w", err)
	}
	defer nozzleRows.Close()
	p.Nozzles = make([]NozzlePrefill, 0)
	for nozzleRows.Next() {
		var n NozzlePrefill
		if err := nozzleRows.Scan(&n.NozzleID, &n.NozzleLabel, &n.FuelProduct, &n.OpeningMeter, &n.POSVolume); err != nil {
			return nil, err
		}
		p.Nozzles = append(p.Nozzles, n)
	}
	nozzleRows.Close()

	// Tanks with opening dip and deliveries during shift
	tankRows, err := conn.Query(ctx, `
		SELECT t.id, t.name, t.fuel_product, t.capacity_litres,
			COALESCE((
				SELECT td.volume_litres FROM tank_dips td
				WHERE td.tank_id = t.id
					AND td.recorded_at <= (SELECT opened_at FROM shifts WHERE id = $1)
				ORDER BY td.recorded_at DESC LIMIT 1
			), 0),
			COALESCE((
				SELECT SUM(d.quantity_litres) FROM deliveries d
				WHERE d.tank_id = t.id
					AND d.delivered_at >= (SELECT opened_at FROM shifts WHERE id = $1)
			), 0)
		FROM tanks t
		WHERE t.station_id = $2 AND t.is_active = true
		ORDER BY t.name`, shiftID, stationID,
	)
	if err != nil {
		return nil, fmt.Errorf("tanks: %w", err)
	}
	p.Tanks = make([]TankPrefill, 0)
	for tankRows.Next() {
		var t TankPrefill
		if err := tankRows.Scan(&t.TankID, &t.TankName, &t.FuelProduct, &t.CapacityLitres, &t.OpeningDipLitres, &t.DeliveriesLitres); err != nil {
			tankRows.Close()
			return nil, err
		}
		p.Tanks = append(p.Tanks, t)
	}
	tankRows.Close()
	if err := tankRows.Err(); err != nil {
		return nil, err
	}

	// Sales volume per fuel_product so the prefill shows expected = opening + deliveries - sales
	salesRows, err := conn.Query(ctx, `
		SELECT fuel_product, COALESCE(SUM(quantity_litres), 0)
		FROM sales WHERE shift_id = $1 AND status = 'completed'
		GROUP BY fuel_product`, shiftID)
	if err != nil {
		return nil, fmt.Errorf("sales per product: %w", err)
	}
	salesMap := make(map[string]float64)
	for salesRows.Next() {
		var product string
		var litres float64
		if err := salesRows.Scan(&product, &litres); err != nil {
			salesRows.Close()
			return nil, err
		}
		salesMap[product] = litres
	}
	salesRows.Close()
	if err := salesRows.Err(); err != nil {
		return nil, err
	}
	for i := range p.Tanks {
		p.Tanks[i].SalesLitres = salesMap[p.Tanks[i].FuelProduct]
	}
	return &p, nil
}

// ReconcileShift records closing readings, computes variances, stores the reconciliation, and closes the shift — all in one transaction.
func (r *Repository) ReconcileShift(ctx context.Context, tenant, shiftID, userID string, req ReconcileReq) (*ShiftReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Verify shift is open
	var stationID string
	var openingCash float64
	err = tx.QueryRow(ctx,
		`SELECT station_id, opening_cash FROM shifts WHERE id = $1 AND status = 'open'`, shiftID,
	).Scan(&stationID, &openingCash)
	if err == pgx.ErrNoRows {
		return nil, ErrShiftNotOpen
	}
	if err != nil {
		return nil, fmt.Errorf("verify shift: %w", err)
	}

	// Insert closing meter readings (upsert — allow re-submission)
	for _, m := range req.MeterReadings {
		if _, err = tx.Exec(ctx, `
			INSERT INTO pump_readings (nozzle_id, shift_id, reading_type, meter_value, recorded_by)
			VALUES ($1, $2, 'closing', $3, $4)
			ON CONFLICT (nozzle_id, shift_id, reading_type)
				DO UPDATE SET meter_value = EXCLUDED.meter_value`,
			m.NozzleID, shiftID, m.MeterValue, userID,
		); err != nil {
			return nil, fmt.Errorf("meter reading for %s: %w", m.NozzleID, err)
		}
	}

	// Insert closing tank dip readings
	for _, d := range req.DipReadings {
		if _, err = tx.Exec(ctx, `
			INSERT INTO tank_dips (tank_id, shift_id, dip_cm, volume_litres, recorded_by)
			VALUES ($1, $2, $3, $4, $5)`,
			d.TankID, shiftID, d.DipCM, d.VolumeLitres, userID,
		); err != nil {
			return nil, fmt.Errorf("dip reading for %s: %w", d.TankID, err)
		}
	}

	// Fuel sales breakdown
	var cashSales, mpesaSales, cardSales, creditSales, totalFuelRevenue, posVolumeSold float64
	if err = tx.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN payment_method='cash'   THEN total_amount END), 0),
			COALESCE(SUM(CASE WHEN payment_method='mpesa'  THEN total_amount END), 0),
			COALESCE(SUM(CASE WHEN payment_method='card'   THEN total_amount END), 0),
			COALESCE(SUM(CASE WHEN payment_method='credit' THEN total_amount END), 0),
			COALESCE(SUM(total_amount), 0),
			COALESCE(SUM(quantity_litres), 0)
		FROM sales WHERE shift_id = $1 AND status = 'completed'`, shiftID,
	).Scan(&cashSales, &mpesaSales, &cardSales, &creditSales, &totalFuelRevenue, &posVolumeSold); err != nil {
		return nil, fmt.Errorf("sales breakdown: %w", err)
	}

	// Shop sales breakdown
	var shopCashSales, shopTotalRevenue float64
	if err = tx.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN payment_method='cash' THEN total_amount END), 0),
			COALESCE(SUM(total_amount), 0)
		FROM shop_sales WHERE shift_id = $1 AND status = 'completed'`, shiftID,
	).Scan(&shopCashSales, &shopTotalRevenue); err != nil {
		return nil, fmt.Errorf("shop sales: %w", err)
	}

	// Meter volume = sum(closing) - sum(opening) for this shift
	var meterVolumeSold float64
	if err = tx.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN reading_type='closing' THEN meter_value END), 0) -
			COALESCE(SUM(CASE WHEN reading_type='opening' THEN meter_value END), 0)
		FROM pump_readings WHERE shift_id = $1`, shiftID,
	).Scan(&meterVolumeSold); err != nil {
		return nil, fmt.Errorf("meter volume: %w", err)
	}

	// Sales per fuel_product — needed to compute correct expected closing dip
	salesPerProduct := make(map[string]float64)
	salesProdRows, err := tx.Query(ctx, `
		SELECT fuel_product, COALESCE(SUM(quantity_litres), 0)
		FROM sales WHERE shift_id = $1 AND status = 'completed'
		GROUP BY fuel_product`, shiftID)
	if err != nil {
		return nil, fmt.Errorf("sales per product: %w", err)
	}
	for salesProdRows.Next() {
		var prod string
		var litres float64
		if err = salesProdRows.Scan(&prod, &litres); err != nil {
			salesProdRows.Close()
			return nil, err
		}
		salesPerProduct[prod] = litres
	}
	salesProdRows.Close()
	if err = salesProdRows.Err(); err != nil {
		return nil, err
	}

	// Build tank summary
	tankItems := make([]TankSummaryItem, 0, len(req.DipReadings))
	for _, dip := range req.DipReadings {
		var tankName, fuelProduct string
		var openingDip, deliveries float64
		if err = tx.QueryRow(ctx, `
			SELECT t.name, t.fuel_product,
				COALESCE((
					SELECT td.volume_litres FROM tank_dips td
					WHERE td.tank_id = t.id
						AND td.recorded_at < (SELECT opened_at FROM shifts WHERE id = $2)
					ORDER BY td.recorded_at DESC LIMIT 1
				), 0),
				COALESCE((
					SELECT SUM(d.quantity_litres) FROM deliveries d
					WHERE d.tank_id = t.id
						AND d.delivered_at >= (SELECT opened_at FROM shifts WHERE id = $2)
				), 0)
			FROM tanks t WHERE t.id = $1`, dip.TankID, shiftID,
		).Scan(&tankName, &fuelProduct, &openingDip, &deliveries); err != nil {
			return nil, fmt.Errorf("tank info %s: %w", dip.TankID, err)
		}
		salesLitres := salesPerProduct[fuelProduct]
		expected := openingDip + deliveries - salesLitres
		tankItems = append(tankItems, TankSummaryItem{
			TankID:                dip.TankID,
			TankName:              tankName,
			FuelProduct:           fuelProduct,
			OpeningDipLitres:      openingDip,
			DeliveriesLitres:      deliveries,
			SalesLitres:           salesLitres,
			ClosingDipLitres:      dip.VolumeLitres,
			ExpectedClosingLitres: expected,
			VarianceLitres:        expected - dip.VolumeLitres,
		})
	}
	tankJSON, err := json.Marshal(tankItems)
	if err != nil {
		return nil, fmt.Errorf("marshal tank summary: %w", err)
	}

	// Variances
	expectedCash := openingCash + cashSales + shopCashSales
	cashVariance := req.ClosingCash - expectedCash
	meterVariance := meterVolumeSold - posVolumeSold

	// Insert reconciliation record
	var rec ShiftReconciliation
	if err = tx.QueryRow(ctx, `
		INSERT INTO shift_reconciliations (
			shift_id,
			cash_sales, mpesa_sales, card_sales, credit_sales, total_fuel_revenue,
			shop_cash_sales, shop_total_revenue,
			opening_cash, cash_counted, expected_cash, cash_variance,
			meter_volume_sold, pos_volume_sold, meter_variance_litres,
			tank_summary, notes, submitted_by
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,NULLIF($17,''),$18)
		RETURNING
			id, shift_id,
			cash_sales, mpesa_sales, card_sales, credit_sales, total_fuel_revenue,
			shop_cash_sales, shop_total_revenue,
			opening_cash, cash_counted, expected_cash, cash_variance,
			meter_volume_sold, pos_volume_sold, meter_variance_litres,
			tank_summary, COALESCE(notes,''), submitted_by, submitted_at, created_at`,
		shiftID,
		cashSales, mpesaSales, cardSales, creditSales, totalFuelRevenue,
		shopCashSales, shopTotalRevenue,
		openingCash, req.ClosingCash, expectedCash, cashVariance,
		meterVolumeSold, posVolumeSold, meterVariance,
		tankJSON, req.Notes, userID,
	).Scan(
		&rec.ID, &rec.ShiftID,
		&rec.CashSales, &rec.MpesaSales, &rec.CardSales, &rec.CreditSales, &rec.TotalFuelRevenue,
		&rec.ShopCashSales, &rec.ShopTotalRevenue,
		&rec.OpeningCash, &rec.CashCounted, &rec.ExpectedCash, &rec.CashVariance,
		&rec.MeterVolumeSold, &rec.POSVolumeSold, &rec.MeterVarianceLitres,
		&rec.TankSummary, &rec.Notes, &rec.SubmittedBy, &rec.SubmittedAt, &rec.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("insert reconciliation: %w", err)
	}

	// Close the shift
	if _, err = tx.Exec(ctx, `
		UPDATE shifts SET
			status       = 'closed',
			closed_at    = NOW(),
			closing_cash = $1,
			notes        = CASE WHEN $2 = '' THEN notes ELSE $2 END,
			updated_at   = NOW()
		WHERE id = $3`, req.ClosingCash, req.Notes, shiftID,
	); err != nil {
		return nil, fmt.Errorf("close shift: %w", err)
	}

	return &rec, tx.Commit(ctx)
}

// GetReconciliation returns the stored reconciliation for a shift.
func (r *Repository) GetReconciliation(ctx context.Context, tenant, shiftID string) (*ShiftReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var rec ShiftReconciliation
	err = conn.QueryRow(ctx, `
		SELECT id, shift_id,
			cash_sales, mpesa_sales, card_sales, credit_sales, total_fuel_revenue,
			shop_cash_sales, shop_total_revenue,
			opening_cash, cash_counted, expected_cash, cash_variance,
			meter_volume_sold, pos_volume_sold, meter_variance_litres,
			tank_summary, COALESCE(notes,''), submitted_by, submitted_at, created_at
		FROM shift_reconciliations WHERE shift_id = $1`, shiftID,
	).Scan(
		&rec.ID, &rec.ShiftID,
		&rec.CashSales, &rec.MpesaSales, &rec.CardSales, &rec.CreditSales, &rec.TotalFuelRevenue,
		&rec.ShopCashSales, &rec.ShopTotalRevenue,
		&rec.OpeningCash, &rec.CashCounted, &rec.ExpectedCash, &rec.CashVariance,
		&rec.MeterVolumeSold, &rec.POSVolumeSold, &rec.MeterVarianceLitres,
		&rec.TankSummary, &rec.Notes, &rec.SubmittedBy, &rec.SubmittedAt, &rec.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get reconciliation: %w", err)
	}
	return &rec, nil
}

// ─── Staff Assignments ────────────────────────────────────────────────────────

func scanStaffAssignment(row scannable) (*StaffAssignment, error) {
	var a StaffAssignment
	err := row.Scan(
		&a.ID, &a.ShiftID, &a.UserID, &a.UserName,
		&a.RoleType, &a.PumpID, &a.Label, &a.Notes, &a.AssignedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) ListStaffAssignments(ctx context.Context, tenant, shiftID string) ([]StaffAssignment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT spa.id, spa.shift_id, spa.cashier_id,
		       COALESCE(u.name, u.employee_id, ''),
		       spa.role_type, spa.pump_id, spa.label,
		       COALESCE(spa.notes, ''), spa.assigned_at
		FROM shift_pump_assignments spa
		JOIN users u ON u.id = spa.cashier_id
		WHERE spa.shift_id = $1
		ORDER BY spa.role_type, spa.assigned_at`, shiftID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]StaffAssignment, 0)
	for rows.Next() {
		a, err := scanStaffAssignment(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

func (r *Repository) AddStaffAssignment(ctx context.Context, tenant, shiftID string, req AddStaffAssignmentReq) (*StaffAssignment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	a, err := scanStaffAssignment(conn.QueryRow(ctx, `
		WITH ins AS (
			INSERT INTO shift_pump_assignments (shift_id, cashier_id, role_type, pump_id, label, notes)
			VALUES ($1, $2, $3, $4, $5, NULLIF($6,''))
			ON CONFLICT (shift_id, pump_id) WHERE pump_id IS NOT NULL
				DO UPDATE SET cashier_id = EXCLUDED.cashier_id, label = EXCLUDED.label,
				              notes = EXCLUDED.notes, assigned_at = NOW()
			RETURNING *
		)
		SELECT ins.id, ins.shift_id, ins.cashier_id,
		       COALESCE(u.name, u.employee_id, ''),
		       ins.role_type, ins.pump_id, ins.label,
		       COALESCE(ins.notes, ''), ins.assigned_at
		FROM ins
		JOIN users u ON u.id = ins.cashier_id`,
		shiftID, req.UserID, req.RoleType, req.PumpID, req.Label, req.Notes,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("shop cashier already assigned for this shift")
		}
		return nil, fmt.Errorf("add staff assignment: %w", err)
	}
	return a, nil
}

func (r *Repository) RemoveStaffAssignment(ctx context.Context, tenant, id string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `DELETE FROM shift_pump_assignments WHERE id = $1`, id)
	return err
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
