package reports

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Shift report ─────────────────────────────────────────────────────────────

func (r *Repository) ShiftReport(ctx context.Context, tenant, shiftID string) (*ShiftReport, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Fetch shift header
	var rep ShiftReport
	err = conn.QueryRow(ctx, `
		SELECT id, station_id, cashier_id, status,
		       opened_at, closed_at,
		       COALESCE(opening_cash, 0), COALESCE(closing_cash, 0)
		FROM shifts WHERE id = $1`, shiftID,
	).Scan(
		&rep.ShiftID, &rep.StationID, &rep.CashierID, &rep.Status,
		&rep.OpenedAt, &rep.ClosedAt,
		&rep.OpeningCash, &rep.ClosingCash,
	)
	if err != nil {
		return nil, fmt.Errorf("shift report header: %w", err)
	}

	// Sales breakdown by product + payment method
	rows, err := conn.Query(ctx, `
		SELECT fuel_product, payment_method,
		       COALESCE(SUM(quantity_litres), 0),
		       COALESCE(SUM(total_amount), 0),
		       COUNT(*)
		FROM sales
		WHERE shift_id = $1 AND status = 'completed'
		GROUP BY fuel_product, payment_method
		ORDER BY fuel_product, payment_method`, shiftID,
	)
	if err != nil {
		return nil, fmt.Errorf("shift report sales: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var s ShiftSalesSummary
		if err := rows.Scan(&s.FuelProduct, &s.PaymentMethod, &s.TotalLitres, &s.TotalAmount, &s.TransactionCnt); err != nil {
			return nil, err
		}
		rep.Sales = append(rep.Sales, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if rep.Sales == nil {
		rep.Sales = []ShiftSalesSummary{}
	}

	// Drive-off totals for the shift
	err = conn.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(quantity_litres), 0)
		FROM drive_offs WHERE shift_id = $1`, shiftID,
	).Scan(&rep.DriveOffCnt, &rep.DriveOffLtrs)
	if err != nil {
		return nil, fmt.Errorf("shift report drive-offs: %w", err)
	}

	return &rep, nil
}

// ─── Daily sales ──────────────────────────────────────────────────────────────

func (r *Repository) DailySales(ctx context.Context, tenant, stationID, date string) ([]DailySalesRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// date expected as YYYY-MM-DD; cast to date for range comparison
	rows, err := conn.Query(ctx, `
		SELECT s.fuel_product, s.payment_method,
		       COALESCE(SUM(s.quantity_litres), 0),
		       COALESCE(SUM(s.total_amount), 0),
		       COUNT(*)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE sh.station_id = $1
		  AND s.status = 'completed'
		  AND s.created_at::date = $2::date
		GROUP BY s.fuel_product, s.payment_method
		ORDER BY s.fuel_product, s.payment_method`,
		stationID, date,
	)
	if err != nil {
		return nil, fmt.Errorf("daily sales: %w", err)
	}
	defer rows.Close()

	var result []DailySalesRow
	for rows.Next() {
		var row DailySalesRow
		if err := rows.Scan(&row.FuelProduct, &row.PaymentMethod, &row.TotalLitres, &row.TotalAmount, &row.TxCount); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// ─── Pump performance ─────────────────────────────────────────────────────────

func (r *Repository) PumpPerformance(ctx context.Context, tenant, stationID, from, to string) ([]PumpPerformanceRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT s.nozzle_id, s.fuel_product,
		       COALESCE(SUM(s.quantity_litres), 0),
		       COALESCE(SUM(s.total_amount), 0),
		       COUNT(*)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE sh.station_id = $1
		  AND s.status = 'completed'
		  AND s.created_at >= $2::timestamptz
		  AND s.created_at <  $3::timestamptz
		GROUP BY s.nozzle_id, s.fuel_product
		ORDER BY s.nozzle_id, s.fuel_product`,
		stationID, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("pump performance: %w", err)
	}
	defer rows.Close()

	var result []PumpPerformanceRow
	for rows.Next() {
		var row PumpPerformanceRow
		if err := rows.Scan(&row.NozzleID, &row.FuelProduct, &row.TotalLitres, &row.TotalAmount, &row.TxCount); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// ─── Wet stock summary ────────────────────────────────────────────────────────

func (r *Repository) WetStockSummary(ctx context.Context, tenant, stationID string) ([]WetStockRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Latest dip per tank via DISTINCT ON
	rows, err := conn.Query(ctx, `
		SELECT t.id, t.name, t.fuel_product, t.capacity_litres,
		       d.volume_litres, d.recorded_at
		FROM tanks t
		LEFT JOIN LATERAL (
			SELECT volume_litres, recorded_at
			FROM tank_dips
			WHERE tank_id = t.id
			ORDER BY recorded_at DESC
			LIMIT 1
		) d ON TRUE
		WHERE t.station_id = $1 AND t.is_active
		ORDER BY t.fuel_product, t.name`,
		stationID,
	)
	if err != nil {
		return nil, fmt.Errorf("wet stock summary: %w", err)
	}
	defer rows.Close()

	var result []WetStockRow
	for rows.Next() {
		var row WetStockRow
		if err := rows.Scan(&row.TankID, &row.TankName, &row.FuelProduct, &row.CapacityLitres,
			&row.LastDipLitres, &row.LastDipAt); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// ─── Drive-offs ───────────────────────────────────────────────────────────────

func (r *Repository) DriveOffs(ctx context.Context, tenant, stationID, from, to string) ([]DriveOffRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT d.id, d.shift_id, d.nozzle_id, d.fuel_product,
		       d.quantity_litres, d.estimated_amount,
		       COALESCE(d.vehicle_reg, ''), COALESCE(d.description, ''),
		       d.created_at
		FROM drive_offs d
		JOIN shifts sh ON sh.id = d.shift_id
		WHERE sh.station_id = $1
		  AND d.created_at >= $2::timestamptz
		  AND d.created_at <  $3::timestamptz
		ORDER BY d.created_at DESC`,
		stationID, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("drive-offs report: %w", err)
	}
	defer rows.Close()

	var result []DriveOffRow
	for rows.Next() {
		var row DriveOffRow
		if err := rows.Scan(
			&row.ID, &row.ShiftID, &row.NozzleID, &row.FuelProduct,
			&row.QuantityLitres, &row.EstimatedAmt,
			&row.VehicleReg, &row.Description, &row.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// ─── Module 2.5 — Management & Cross-Station Reporting ────────────────────────

// GetStationComparison returns sales per station (optionally filtered by branch) side by side.
func (r *Repository) GetStationComparison(ctx context.Context, tenant, branchID string, from, to time.Time) ([]StationComparisonRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	var branchArg interface{}
	if branchID != "" {
		branchArg = branchID
	}

	rows, err := conn.Query(ctx, `
		SELECT sh.station_id, st.name, st.branch_id,
		       s.fuel_product,
		       SUM(s.quantity_litres), SUM(s.total_amount), COUNT(*)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		JOIN stations st ON st.id = sh.station_id
		WHERE s.status = 'completed'
		  AND sh.opened_at >= $1 AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
		GROUP BY sh.station_id, st.name, st.branch_id, s.fuel_product
		ORDER BY st.name, s.fuel_product
	`, from, toNext, branchArg)
	if err != nil {
		return nil, fmt.Errorf("station comparison: %w", err)
	}
	defer rows.Close()

	stationMap := make(map[string]*StationComparisonRow)
	var order []string

	for rows.Next() {
		var stationID, stationName, bID, fuelProduct string
		var litres, revenue float64
		var txCount int
		if err := rows.Scan(&stationID, &stationName, &bID, &fuelProduct, &litres, &revenue, &txCount); err != nil {
			return nil, err
		}
		if _, ok := stationMap[stationID]; !ok {
			stationMap[stationID] = &StationComparisonRow{
				StationID:   stationID,
				StationName: stationName,
				BranchID:    bID,
				Products:    []CompProductRow{},
			}
			order = append(order, stationID)
		}
		s := stationMap[stationID]
		s.Products = append(s.Products, CompProductRow{FuelProduct: fuelProduct, Litres: litres, Revenue: revenue, TxCount: txCount})
		s.TotalLitres += litres
		s.TotalRevenue += revenue
		s.TxCount += txCount
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]StationComparisonRow, 0, len(order))
	for _, id := range order {
		result = append(result, *stationMap[id])
	}
	return result, nil
}

// GetStationRanking returns stations ranked by revenue, volume, or gross margin.
func (r *Repository) GetStationRanking(ctx context.Context, tenant, branchID string, from, to time.Time, sortBy string) ([]StationRankRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	var branchArg interface{}
	if branchID != "" {
		branchArg = branchID
	}

	revRows, err := conn.Query(ctx, `
		SELECT sh.station_id, st.name, st.branch_id,
		       SUM(s.quantity_litres), SUM(s.total_amount), COUNT(*)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		JOIN stations st ON st.id = sh.station_id
		WHERE s.status = 'completed'
		  AND sh.opened_at >= $1 AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
		GROUP BY sh.station_id, st.name, st.branch_id
	`, from, toNext, branchArg)
	if err != nil {
		return nil, fmt.Errorf("ranking revenue: %w", err)
	}

	rankMap := make(map[string]*StationRankRow)
	var rankOrder []string
	for revRows.Next() {
		var rr StationRankRow
		if err := revRows.Scan(&rr.StationID, &rr.StationName, &rr.BranchID, &rr.TotalLitres, &rr.TotalRevenue, &rr.TxCount); err != nil {
			revRows.Close()
			return nil, err
		}
		rankMap[rr.StationID] = &rr
		rankOrder = append(rankOrder, rr.StationID)
	}
	revRows.Close()
	if err := revRows.Err(); err != nil {
		return nil, err
	}

	// Return weighted avg cost per litre; COGS = litres_sold × avg_cost (consistent with P&L)
	cogsRows, err := conn.Query(ctx, `
		SELECT st.id,
		       SUM(d.quantity_litres * d.cost_price_per_litre) / NULLIF(SUM(d.quantity_litres), 0)
		FROM deliveries d
		JOIN stations st ON st.id = d.station_id
		WHERE d.cost_price_per_litre IS NOT NULL
		  AND d.delivered_at >= $1 AND d.delivered_at < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
		GROUP BY st.id
	`, from, toNext, branchArg)
	if err != nil {
		return nil, fmt.Errorf("ranking cogs: %w", err)
	}
	for cogsRows.Next() {
		var stationID string
		var avgCostPerLitre float64
		if err := cogsRows.Scan(&stationID, &avgCostPerLitre); err != nil {
			cogsRows.Close()
			return nil, err
		}
		if rr, ok := rankMap[stationID]; ok {
			cogs := rr.TotalLitres * avgCostPerLitre
			gp := rr.TotalRevenue - cogs
			var margin float64
			if rr.TotalRevenue > 0 {
				margin = gp / rr.TotalRevenue * 100
			}
			rr.TotalCOGS = &cogs
			rr.GrossProfit = &gp
			rr.GrossMarginPct = &margin
		}
	}
	cogsRows.Close()
	if err := cogsRows.Err(); err != nil {
		return nil, err
	}

	result := make([]StationRankRow, 0, len(rankOrder))
	for _, id := range rankOrder {
		result = append(result, *rankMap[id])
	}

	switch sortBy {
	case "volume":
		sort.Slice(result, func(i, j int) bool { return result[i].TotalLitres > result[j].TotalLitres })
	case "margin":
		sort.Slice(result, func(i, j int) bool {
			mi, mj := 0.0, 0.0
			if result[i].GrossMarginPct != nil {
				mi = *result[i].GrossMarginPct
			}
			if result[j].GrossMarginPct != nil {
				mj = *result[j].GrossMarginPct
			}
			return mi > mj
		})
	default: // "revenue"
		sort.Slice(result, func(i, j int) bool { return result[i].TotalRevenue > result[j].TotalRevenue })
	}
	for i := range result {
		result[i].Rank = i + 1
	}
	return result, nil
}

// computeBranchPL is the shared logic for both GetBranchPL and GetOrgPL.
func (r *Repository) computeBranchPL(ctx context.Context, tenant, branchID string, from, to time.Time) (*BranchPL, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	var branchArg interface{}
	if branchID != "" {
		branchArg = branchID
	}

	var vatRate float64
	var stationCount int
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(AVG(vat_rate), 16), COUNT(*)
		FROM stations
		WHERE is_active = true
		  AND ($1::uuid IS NULL OR branch_id = $1::uuid)
	`, branchArg).Scan(&vatRate, &stationCount)
	if err != nil {
		return nil, fmt.Errorf("vat/station count: %w", err)
	}

	branchName := ""
	if branchID != "" {
		_ = conn.QueryRow(ctx, `SELECT name FROM branches WHERE id = $1`, branchID).Scan(&branchName)
	}

	revRows, err := conn.Query(ctx, `
		SELECT s.fuel_product,
		       COALESCE(SUM(s.quantity_litres), 0),
		       COALESCE(SUM(s.total_amount), 0)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		JOIN stations st ON st.id = sh.station_id
		WHERE s.status = 'completed'
		  AND sh.opened_at >= $1 AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
		GROUP BY s.fuel_product
		ORDER BY s.fuel_product
	`, from, toNext, branchArg)
	if err != nil {
		return nil, fmt.Errorf("branch revenue: %w", err)
	}

	type productRev struct {
		product string
		litres  float64
		revenue float64
	}
	var revData []productRev
	for revRows.Next() {
		var pr productRev
		if err := revRows.Scan(&pr.product, &pr.litres, &pr.revenue); err != nil {
			revRows.Close()
			return nil, err
		}
		revData = append(revData, pr)
	}
	revRows.Close()
	if err := revRows.Err(); err != nil {
		return nil, err
	}

	costRows, err := conn.Query(ctx, `
		SELECT d.fuel_product,
		       SUM(d.quantity_litres * d.cost_price_per_litre) / NULLIF(SUM(d.quantity_litres), 0)
		FROM deliveries d
		JOIN stations st ON st.id = d.station_id
		WHERE d.cost_price_per_litre IS NOT NULL
		  AND d.delivered_at >= $1 AND d.delivered_at < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
		GROUP BY d.fuel_product
	`, from, toNext, branchArg)
	if err != nil {
		return nil, fmt.Errorf("branch cost: %w", err)
	}
	costMap := make(map[string]float64)
	for costRows.Next() {
		var product string
		var avgCost float64
		if err := costRows.Scan(&product, &avgCost); err != nil {
			costRows.Close()
			return nil, err
		}
		costMap[product] = avgCost
	}
	costRows.Close()
	if err := costRows.Err(); err != nil {
		return nil, err
	}

	var opex float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(e.amount), 0)
		FROM expenses e
		JOIN stations st ON st.id = e.station_id
		WHERE e.created_at >= $1 AND e.created_at < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
	`, from, toNext, branchArg).Scan(&opex)
	if err != nil {
		return nil, fmt.Errorf("branch expenses: %w", err)
	}

	vatFactor := vatRate / (100 + vatRate)
	products := make([]BranchProductPL, 0, len(revData))

	var totalRevenue, totalNetRevenue, totalOutputVAT float64
	var totalCOGS, totalInputVAT *float64

	for _, pr := range revData {
		rev := pr.revenue
		netRev := rev / (1 + vatRate/100)
		outputVAT := rev - netRev

		ppl := BranchProductPL{
			FuelProduct: pr.product,
			LitresSold:  pr.litres,
			Revenue:     rev,
			NetRevenue:  netRev,
			OutputVAT:   outputVAT,
		}

		if avgCost, ok := costMap[pr.product]; ok {
			cogs := pr.litres * avgCost
			inputVAT := cogs * vatFactor
			grossProfit := rev - cogs
			var marginPct float64
			if rev > 0 {
				marginPct = grossProfit / rev * 100
			}
			ppl.AvgCostPerLitre = &avgCost
			ppl.COGS = &cogs
			ppl.InputVAT = &inputVAT
			ppl.GrossProfit = &grossProfit
			ppl.GrossMarginPct = &marginPct

			if totalCOGS == nil {
				zeroCOGS := 0.0
				zeroVAT := 0.0
				totalCOGS = &zeroCOGS
				totalInputVAT = &zeroVAT
			}
			*totalCOGS += cogs
			*totalInputVAT += inputVAT
		}

		totalRevenue += rev
		totalNetRevenue += netRev
		totalOutputVAT += outputVAT
		products = append(products, ppl)
	}

	// Shop sales: group by collection_center for breakdown — scoped to branch/org
	shopCenterRows, err := conn.Query(ctx, `
		SELECT p.collection_center,
		       COALESCE(SUM(si.total_amount), 0),
		       COALESCE(SUM(si.total_amount / (1 + COALESCE(p.tax_rate, 0)/100)), 0),
		       COALESCE(SUM(si.quantity * p.cost_price), 0)
		FROM shop_sale_items si
		JOIN shop_sales ss ON ss.id = si.sale_id
		JOIN products  p  ON p.id  = si.product_id
		JOIN shifts    sh ON sh.id = ss.shift_id
		JOIN stations  st ON st.id = sh.station_id
		WHERE ss.status = 'completed'
		  AND sh.opened_at >= $1
		  AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
		GROUP BY p.collection_center
		ORDER BY p.collection_center
	`, from, toNext, branchArg)
	if err != nil {
		return nil, fmt.Errorf("branch shop revenue query: %w", err)
	}

	var shopBreakdown []ShopCenterPL
	var shopRevenue, shopNetRevenue, shopCOGS float64
	for shopCenterRows.Next() {
		var c ShopCenterPL
		if err := shopCenterRows.Scan(&c.CollectionCenter, &c.Revenue, &c.NetRevenue, &c.COGS); err != nil {
			shopCenterRows.Close()
			return nil, err
		}
		c.OutputVAT = c.Revenue - c.NetRevenue
		c.GrossProfit = c.Revenue - c.COGS
		shopRevenue += c.Revenue
		shopNetRevenue += c.NetRevenue
		shopCOGS += c.COGS
		shopBreakdown = append(shopBreakdown, c)
	}
	shopCenterRows.Close()
	if err := shopCenterRows.Err(); err != nil {
		return nil, err
	}

	shopOutputVAT := shopRevenue - shopNetRevenue
	shopGrossProfit := shopRevenue - shopCOGS

	// Roll shop into grand totals
	totalRevenue += shopRevenue
	totalNetRevenue += shopNetRevenue
	totalOutputVAT += shopOutputVAT
	if shopCOGS > 0 {
		if totalCOGS == nil {
			zero := 0.0
			totalCOGS = &zero
		}
		*totalCOGS += shopCOGS
	}
	if shopBreakdown == nil {
		shopBreakdown = []ShopCenterPL{}
	}

	pl := &BranchPL{
		BranchID:          branchID,
		BranchName:        branchName,
		PeriodStart:       from,
		PeriodEnd:         to,
		VATRate:           vatRate,
		StationCount:      stationCount,
		Products:          products,
		TotalRevenue:      totalRevenue,
		TotalNetRevenue:   totalNetRevenue,
		TotalOutputVAT:    totalOutputVAT,
		TotalCOGS:         totalCOGS,
		TotalInputVAT:     totalInputVAT,
		OperatingExpenses: opex,
		ShopRevenue:       shopRevenue,
		ShopNetRevenue:    shopNetRevenue,
		ShopOutputVAT:     shopOutputVAT,
		ShopCOGS:          shopCOGS,
		ShopGrossProfit:   shopGrossProfit,
		ShopBreakdown:     shopBreakdown,
	}

	if totalCOGS != nil {
		grossProfit := totalRevenue - *totalCOGS
		pl.GrossProfit = &grossProfit
		if totalRevenue > 0 {
			gm := grossProfit / totalRevenue * 100
			pl.GrossMarginPct = &gm
		}
		nop := grossProfit - opex
		pl.NetOperatingProfit = &nop
		if totalRevenue > 0 {
			nm := nop / totalRevenue * 100
			pl.NetMarginPct = &nm
		}
		if totalInputVAT != nil {
			vatPayable := totalOutputVAT - *totalInputVAT
			pl.VATPayable = &vatPayable
		}
	}

	return pl, nil
}

// GetBranchPL returns the aggregated P&L for one branch.
func (r *Repository) GetBranchPL(ctx context.Context, tenant, branchID string, from, to time.Time) (*BranchPL, error) {
	return r.computeBranchPL(ctx, tenant, branchID, from, to)
}

// GetOrgPL returns the tenant-wide aggregated P&L across all stations.
func (r *Repository) GetOrgPL(ctx context.Context, tenant string, from, to time.Time) (*BranchPL, error) {
	return r.computeBranchPL(ctx, tenant, "", from, to)
}

// GetProductMix returns each fuel product's share of total sales.
func (r *Repository) GetProductMix(ctx context.Context, tenant, stationID, branchID string, from, to time.Time) ([]ProductMixRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	var stationArg, branchArg interface{}
	if stationID != "" {
		stationArg = stationID
	}
	if branchID != "" {
		branchArg = branchID
	}

	rows, err := conn.Query(ctx, `
		SELECT s.fuel_product,
		       SUM(s.quantity_litres), SUM(s.total_amount), COUNT(*)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		JOIN stations st ON st.id = sh.station_id
		WHERE s.status = 'completed'
		  AND sh.opened_at >= $1 AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR sh.station_id = $3::uuid)
		  AND ($4::uuid IS NULL OR st.branch_id  = $4::uuid)
		GROUP BY s.fuel_product
		ORDER BY SUM(s.quantity_litres) DESC
	`, from, toNext, stationArg, branchArg)
	if err != nil {
		return nil, fmt.Errorf("product mix: %w", err)
	}
	defer rows.Close()

	var result []ProductMixRow
	var totalLitres, totalRevenue float64
	for rows.Next() {
		var row ProductMixRow
		if err := rows.Scan(&row.FuelProduct, &row.Litres, &row.Revenue, &row.TxCount); err != nil {
			return nil, err
		}
		totalLitres += row.Litres
		totalRevenue += row.Revenue
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range result {
		if totalLitres > 0 {
			result[i].LitresPct = result[i].Litres / totalLitres * 100
		}
		if totalRevenue > 0 {
			result[i].RevenuePct = result[i].Revenue / totalRevenue * 100
		}
	}
	return result, nil
}

// GetTopFleetCustomers returns fleet accounts ranked by fuel volume consumed.
func (r *Repository) GetTopFleetCustomers(ctx context.Context, tenant string, from, to time.Time, limit int) ([]TopCustomerRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	if limit <= 0 || limit > 50 {
		limit = 10
	}
	toNext := to.AddDate(0, 0, 1)

	rows, err := conn.Query(ctx, `
		SELECT fa.id, fa.name,
		       SUM(s.quantity_litres), SUM(s.total_amount), COUNT(*)
		FROM sales s
		JOIN fleet_accounts fa ON fa.id = s.fleet_account_id
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE s.status = 'completed'
		  AND s.fleet_account_id IS NOT NULL
		  AND sh.opened_at >= $1 AND sh.opened_at < $2
		GROUP BY fa.id, fa.name
		ORDER BY SUM(s.quantity_litres) DESC
		LIMIT $3
	`, from, toNext, limit)
	if err != nil {
		return nil, fmt.Errorf("top fleet customers: %w", err)
	}
	defer rows.Close()

	var result []TopCustomerRow
	for rows.Next() {
		var row TopCustomerRow
		if err := rows.Scan(&row.AccountID, &row.AccountName, &row.TotalLitres, &row.TotalAmount, &row.TxCount); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// GetAttendantPerformance returns per-cashier sales and drive-off summary.
func (r *Repository) GetAttendantPerformance(ctx context.Context, tenant, stationID, branchID string, from, to time.Time) ([]AttendantRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	var stationArg, branchArg interface{}
	if stationID != "" {
		stationArg = stationID
	}
	if branchID != "" {
		branchArg = branchID
	}

	salesRows, err := conn.Query(ctx, `
		SELECT s.cashier_id, u.name,
		       COUNT(DISTINCT s.shift_id),
		       COALESCE(SUM(s.quantity_litres), 0),
		       COALESCE(SUM(s.total_amount), 0),
		       COUNT(*)
		FROM sales s
		JOIN users u ON u.id = s.cashier_id
		JOIN shifts sh ON sh.id = s.shift_id
		JOIN stations st ON st.id = sh.station_id
		WHERE s.status = 'completed'
		  AND sh.opened_at >= $1 AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR sh.station_id = $3::uuid)
		  AND ($4::uuid IS NULL OR st.branch_id  = $4::uuid)
		GROUP BY s.cashier_id, u.name
		ORDER BY SUM(s.total_amount) DESC
	`, from, toNext, stationArg, branchArg)
	if err != nil {
		return nil, fmt.Errorf("attendant sales: %w", err)
	}

	attendMap := make(map[string]*AttendantRow)
	var attendOrder []string
	for salesRows.Next() {
		var row AttendantRow
		if err := salesRows.Scan(&row.CashierID, &row.CashierName, &row.ShiftsWorked, &row.TotalLitres, &row.TotalRevenue, &row.TxCount); err != nil {
			salesRows.Close()
			return nil, err
		}
		attendMap[row.CashierID] = &row
		attendOrder = append(attendOrder, row.CashierID)
	}
	salesRows.Close()
	if err := salesRows.Err(); err != nil {
		return nil, err
	}

	doRows, err := conn.Query(ctx, `
		SELECT sh.cashier_id, COUNT(*), COALESCE(SUM(doff.quantity_litres), 0)
		FROM drive_offs doff
		JOIN shifts sh ON sh.id = doff.shift_id
		JOIN stations st ON st.id = sh.station_id
		WHERE sh.opened_at >= $1 AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR sh.station_id = $3::uuid)
		  AND ($4::uuid IS NULL OR st.branch_id  = $4::uuid)
		GROUP BY sh.cashier_id
	`, from, toNext, stationArg, branchArg)
	if err != nil {
		return nil, fmt.Errorf("attendant drive-offs: %w", err)
	}
	for doRows.Next() {
		var cashierID string
		var cnt int
		var ltrs float64
		if err := doRows.Scan(&cashierID, &cnt, &ltrs); err != nil {
			doRows.Close()
			return nil, err
		}
		if ar, ok := attendMap[cashierID]; ok {
			ar.DriveOffCount = cnt
			ar.DriveOffLtrs = ltrs
		}
	}
	doRows.Close()
	if err := doRows.Err(); err != nil {
		return nil, err
	}

	result := make([]AttendantRow, 0, len(attendOrder))
	for _, id := range attendOrder {
		result = append(result, *attendMap[id])
	}
	return result, nil
}

// GetThroughputTrend returns monthly sales totals for up to `months` calendar months.
// stationID is optional — if empty, aggregates across all stations (for admin dashboards).
func (r *Repository) GetThroughputTrend(ctx context.Context, tenant, stationID string, months int) ([]ThroughputMonth, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	if months <= 0 || months > 60 {
		months = 12
	}
	interval := strconv.Itoa(months)

	var stationArg interface{}
	if stationID != "" {
		stationArg = stationID
	}

	rows, err := conn.Query(ctx, `
		SELECT TO_CHAR(date_trunc('month', sh.opened_at), 'YYYY-MM'),
		       COALESCE(SUM(s.quantity_litres), 0),
		       COALESCE(SUM(s.total_amount), 0),
		       COUNT(*)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE s.status = 'completed'
		  AND ($1::uuid IS NULL OR sh.station_id = $1::uuid)
		  AND sh.opened_at >= NOW() - ($2 || ' months')::INTERVAL
		GROUP BY date_trunc('month', sh.opened_at)
		ORDER BY date_trunc('month', sh.opened_at)
	`, stationArg, interval)
	if err != nil {
		return nil, fmt.Errorf("throughput trend: %w", err)
	}
	defer rows.Close()

	var result []ThroughputMonth
	for rows.Next() {
		var row ThroughputMonth
		if err := rows.Scan(&row.Month, &row.TotalLitres, &row.TotalRevenue, &row.TxCount); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// GetShopSalesReport returns shop sales grouped by category + payment method for a station/period.
func (r *Repository) GetShopSalesReport(ctx context.Context, tenant, stationID string, from, to time.Time) ([]ShopSalesRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	var stationArg interface{}
	if stationID != "" {
		stationArg = stationID
	}

	rows, err := conn.Query(ctx, `
		SELECT p.collection_center,
		       pc.name,
		       ss.payment_method,
		       COUNT(DISTINCT ss.id),
		       COALESCE(SUM(si.total_amount), 0),
		       COALESCE(SUM(si.quantity * p.cost_price), 0)
		FROM shop_sale_items si
		JOIN shop_sales        ss ON ss.id  = si.sale_id
		JOIN products          p  ON p.id   = si.product_id
		JOIN product_categories pc ON pc.id = p.category_id
		JOIN shifts            sh ON sh.id  = ss.shift_id
		WHERE ss.status = 'completed'
		  AND sh.opened_at >= $1
		  AND sh.opened_at < $2
		  AND ($3::uuid IS NULL OR sh.station_id = $3::uuid)
		GROUP BY p.collection_center, pc.name, ss.payment_method
		ORDER BY p.collection_center, pc.name, ss.payment_method
	`, from, toNext, stationArg)
	if err != nil {
		return nil, fmt.Errorf("shop sales report: %w", err)
	}
	defer rows.Close()

	var result []ShopSalesRow
	for rows.Next() {
		var row ShopSalesRow
		if err := rows.Scan(&row.CollectionCenter, &row.CategoryName, &row.PaymentMethod, &row.TxCount, &row.TotalAmount, &row.TotalCOGS); err != nil {
			return nil, err
		}
		row.GrossProfit = row.TotalAmount - row.TotalCOGS
		result = append(result, row)
	}
	return result, rows.Err()
}

// GetStockVarianceComparison returns approved reconciliation variance totals per station.
func (r *Repository) GetStockVarianceComparison(ctx context.Context, tenant, branchID string, from, to time.Time) ([]StockVarianceRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	var branchArg interface{}
	if branchID != "" {
		branchArg = branchID
	}

	rows, err := conn.Query(ctx, `
		SELECT sr.station_id, st.name,
		       COUNT(*),
		       COALESCE(SUM(sr.variance_litres), 0),
		       COALESCE(AVG(sr.variance_pct), 0),
		       SUM(sr.shrinkage_cost)
		FROM stock_reconciliations sr
		JOIN stations st ON st.id = sr.station_id
		WHERE sr.status = 'approved'
		  AND sr.period_start >= $1 AND sr.period_start < $2
		  AND ($3::uuid IS NULL OR st.branch_id = $3::uuid)
		GROUP BY sr.station_id, st.name
		ORDER BY ABS(SUM(sr.variance_litres)) DESC
	`, from, toNext, branchArg)
	if err != nil {
		return nil, fmt.Errorf("stock variance comparison: %w", err)
	}
	defer rows.Close()

	var result []StockVarianceRow
	for rows.Next() {
		var row StockVarianceRow
		if err := rows.Scan(&row.StationID, &row.StationName, &row.ReconCount, &row.TotalVarianceLitres, &row.AvgVariancePct, &row.TotalShrinkageCost); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}
