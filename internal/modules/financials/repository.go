package financials

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"math"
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

// ─── Station P&L ──────────────────────────────────────────────────────────────

// GetStationPL computes the full P&L for a station between from..to (inclusive).
func (r *Repository) GetStationPL(ctx context.Context, tenant, stationID string, from, to time.Time) (*StationPL, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1) // exclusive upper bound

	// Step 1 — VAT rate for station
	var vatRate float64
	err = conn.QueryRow(ctx,
		`SELECT vat_rate FROM stations WHERE id = $1`,
		stationID,
	).Scan(&vatRate)
	if err != nil {
		return nil, fmt.Errorf("station not found: %w", err)
	}

	// Step 2 — Revenue per product (via shifts for station scoping)
	rows, err := conn.Query(ctx, `
		SELECT s.fuel_product,
		       COALESCE(SUM(s.quantity_litres), 0),
		       COALESCE(SUM(s.total_amount), 0)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE sh.station_id = $1
		  AND s.status = 'completed'
		  AND sh.opened_at >= $2
		  AND sh.opened_at < $3
		GROUP BY s.fuel_product
		ORDER BY s.fuel_product
	`, stationID, from, toNext)
	if err != nil {
		return nil, fmt.Errorf("revenue query: %w", err)
	}

	type productRev struct {
		product string
		litres  float64
		revenue float64
	}
	var revRows []productRev
	for rows.Next() {
		var pr productRev
		if err := rows.Scan(&pr.product, &pr.litres, &pr.revenue); err != nil {
			rows.Close()
			return nil, err
		}
		revRows = append(revRows, pr)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Step 3 — Weighted average cost per product (delivery-based)
	costRows, err := conn.Query(ctx, `
		SELECT fuel_product,
		       SUM(quantity_litres * cost_price_per_litre) / NULLIF(SUM(quantity_litres), 0)
		FROM deliveries
		WHERE station_id = $1
		  AND delivered_at >= $2
		  AND delivered_at < $3
		  AND cost_price_per_litre IS NOT NULL
		GROUP BY fuel_product
	`, stationID, from, toNext)
	if err != nil {
		return nil, fmt.Errorf("cost query: %w", err)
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

	// Step 4 — Operating expenses
	var opex float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM expenses
		WHERE station_id = $1
		  AND created_at >= $2
		  AND created_at < $3
	`, stationID, from, toNext).Scan(&opex)
	if err != nil {
		return nil, fmt.Errorf("expenses query: %w", err)
	}

	// Step 5 — Period status (default 'open' if no record)
	periodStatus := "open"
	var ps string
	err = conn.QueryRow(ctx, `
		SELECT status FROM financial_periods
		WHERE station_id = $1
		  AND period_month = date_trunc('month', $2::date)
	`, stationID, from).Scan(&ps)
	if err == nil {
		periodStatus = ps
	}

	// Step 6 — Build per-product P&L
	vatFactor := vatRate / (100 + vatRate) // fraction of inclusive price that is VAT
	products := make([]ProductPL, 0, len(revRows))

	var totalRevenue, totalNetRevenue, totalOutputVAT float64
	var totalCOGS, totalInputVAT *float64

	for _, pr := range revRows {
		rev := pr.revenue
		netRev := rev / (1 + vatRate/100)
		outputVAT := rev - netRev

		ppl := ProductPL{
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

	// Step 7 — Shop sales: group by collection_center for breakdown
	shopRows, err := conn.Query(ctx, `
		SELECT p.collection_center,
		       COALESCE(SUM(si.total_amount), 0),
		       COALESCE(SUM(si.total_amount / (1 + COALESCE(p.tax_rate, 0)/100)), 0),
		       COALESCE(SUM(si.quantity * p.cost_price), 0)
		FROM shop_sale_items si
		JOIN shop_sales ss ON ss.id = si.sale_id
		JOIN products  p  ON p.id  = si.product_id
		JOIN shifts    sh ON sh.id = ss.shift_id
		WHERE sh.station_id = $1
		  AND ss.status = 'completed'
		  AND sh.opened_at >= $2
		  AND sh.opened_at < $3
		GROUP BY p.collection_center
		ORDER BY p.collection_center
	`, stationID, from, toNext)
	if err != nil {
		return nil, fmt.Errorf("shop revenue query: %w", err)
	}

	var shopBreakdown []ShopCenterPL
	var shopRevenue, shopNetRevenue, shopCOGS float64
	for shopRows.Next() {
		var c ShopCenterPL
		if err := shopRows.Scan(&c.CollectionCenter, &c.Revenue, &c.NetRevenue, &c.COGS); err != nil {
			shopRows.Close()
			return nil, err
		}
		c.OutputVAT = c.Revenue - c.NetRevenue
		c.GrossProfit = c.Revenue - c.COGS
		shopRevenue += c.Revenue
		shopNetRevenue += c.NetRevenue
		shopCOGS += c.COGS
		shopBreakdown = append(shopBreakdown, c)
	}
	shopRows.Close()
	if err := shopRows.Err(); err != nil {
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
	pl := &StationPL{
		StationID:         stationID,
		PeriodStart:       from,
		PeriodEnd:         to,
		PeriodStatus:      periodStatus,
		VATRate:           vatRate,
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
		// Input VAT only from fuel deliveries; shop COGS already net of VAT (cost_price is ex-VAT)
		if totalInputVAT != nil {
			vatPayable := totalOutputVAT - *totalInputVAT
			pl.VATPayable = &vatPayable
		}
	}

	return pl, nil
}

// ─── Debtors ──────────────────────────────────────────────────────────────────

// GetDebtors returns all fleet accounts with outstanding invoices.
func (r *Repository) GetDebtors(ctx context.Context, tenant string) ([]DebtorBalance, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT fa.id, fa.name, fa.credit_limit, fa.current_balance,
		       fi.id, fi.invoice_number, fi.balance_due, fi.due_date
		FROM fleet_accounts fa
		JOIN fleet_invoices fi ON fi.account_id = fa.id
		WHERE fi.status IN ('unpaid','partial','overdue')
		ORDER BY fa.name, fi.due_date
	`)
	if err != nil {
		return nil, fmt.Errorf("debtors query: %w", err)
	}
	defer rows.Close()

	now := time.Now().UTC()
	accountMap := make(map[string]*DebtorBalance)
	var accountOrder []string

	for rows.Next() {
		var (
			accountID, accountName, invoiceID, invoiceNumber string
			creditLimit, currentBalance, balanceDue          float64
			dueDate                                          time.Time
		)
		if err := rows.Scan(
			&accountID, &accountName, &creditLimit, &currentBalance,
			&invoiceID, &invoiceNumber, &balanceDue, &dueDate,
		); err != nil {
			return nil, err
		}

		daysOverdue := 0
		if now.After(dueDate) {
			diff := now.Sub(dueDate)
			daysOverdue = int(math.Floor(diff.Hours() / 24))
		}

		inv := InvoiceAgeing{
			InvoiceID:     invoiceID,
			InvoiceNumber: invoiceNumber,
			BalanceDue:    balanceDue,
			DueDate:       dueDate,
			DaysOverdue:   daysOverdue,
		}

		if _, exists := accountMap[accountID]; !exists {
			accountMap[accountID] = &DebtorBalance{
				AccountID:      accountID,
				AccountName:    accountName,
				CreditLimit:    creditLimit,
				CurrentBalance: currentBalance,
				UnpaidInvoices: []InvoiceAgeing{},
			}
			accountOrder = append(accountOrder, accountID)
		}
		db_ := accountMap[accountID]
		db_.UnpaidInvoices = append(db_.UnpaidInvoices, inv)
		if daysOverdue > 0 {
			db_.TotalOverdue += balanceDue
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]DebtorBalance, 0, len(accountOrder))
	for _, id := range accountOrder {
		result = append(result, *accountMap[id])
	}
	return result, nil
}

// ─── Cash vs Billed ───────────────────────────────────────────────────────────

// GetCashVsBilled compares billed revenue to cash collected for a station/period.
func (r *Repository) GetCashVsBilled(ctx context.Context, tenant, stationID string, from, to time.Time) (*CashVsBilled, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	toNext := to.AddDate(0, 0, 1)

	// Total billed (all completed sales)
	var totalBilled float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(s.total_amount), 0)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE sh.station_id = $1
		  AND s.status = 'completed'
		  AND sh.opened_at >= $2
		  AND sh.opened_at < $3
	`, stationID, from, toNext).Scan(&totalBilled)
	if err != nil {
		return nil, fmt.Errorf("total billed query: %w", err)
	}

	// Cash collected (non-credit)
	var cashCollected float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(s.total_amount), 0)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE sh.station_id = $1
		  AND s.status = 'completed'
		  AND s.payment_method IN ('cash','mpesa','card')
		  AND sh.opened_at >= $2
		  AND sh.opened_at < $3
	`, stationID, from, toNext).Scan(&cashCollected)
	if err != nil {
		return nil, fmt.Errorf("cash collected query: %w", err)
	}

	// Credit billed
	var creditBilled float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(s.total_amount), 0)
		FROM sales s
		JOIN shifts sh ON sh.id = s.shift_id
		WHERE sh.station_id = $1
		  AND s.status = 'completed'
		  AND s.payment_method = 'credit'
		  AND sh.opened_at >= $2
		  AND sh.opened_at < $3
	`, stationID, from, toNext).Scan(&creditBilled)
	if err != nil {
		return nil, fmt.Errorf("credit billed query: %w", err)
	}

	// Credit collected (fleet payments received in period, scoped to accounts that sold at this station)
	var creditCollected float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(fp.amount), 0)
		FROM fleet_payments fp
		WHERE fp.paid_at >= $2
		  AND fp.paid_at < $3
		  AND fp.account_id IN (
		      SELECT DISTINCT s.fleet_account_id
		      FROM sales s
		      JOIN shifts sh ON sh.id = s.shift_id
		      WHERE sh.station_id = $1
		        AND s.fleet_account_id IS NOT NULL
		  )
	`, stationID, from, toNext).Scan(&creditCollected)
	if err != nil {
		return nil, fmt.Errorf("credit collected query: %w", err)
	}

	// Bank deposited in period
	var bankDeposited float64
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM bank_deposits
		WHERE station_id = $1
		  AND deposited_at >= $2
		  AND deposited_at < $3
	`, stationID, from, toNext).Scan(&bankDeposited)
	if err != nil {
		return nil, fmt.Errorf("bank deposits query: %w", err)
	}

	return &CashVsBilled{
		StationID:       stationID,
		PeriodStart:     from,
		PeriodEnd:       to,
		TotalBilled:     totalBilled,
		CashCollected:   cashCollected,
		CreditBilled:    creditBilled,
		CreditCollected: creditCollected,
		BankDeposited:   bankDeposited,
		NetCashPosition: cashCollected + creditCollected,
	}, nil
}

// ─── Financial periods ────────────────────────────────────────────────────────

// LockPeriod upserts a lock record for a station/month.
func (r *Repository) LockPeriod(ctx context.Context, tenant string, req LockPeriodReq, stationID, userID string) (*FinancialPeriod, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var fp FinancialPeriod
	err = conn.QueryRow(ctx, `
		INSERT INTO financial_periods (station_id, period_month, status, locked_by, locked_at, notes)
		VALUES ($1, date_trunc('month', ($2 || '-01')::date), 'locked', $3, NOW(), NULLIF($4, ''))
		ON CONFLICT (station_id, period_month)
		DO UPDATE SET status     = 'locked',
		              locked_by  = $3,
		              locked_at  = NOW(),
		              notes      = NULLIF($4, ''),
		              updated_at = NOW()
		RETURNING id, station_id, period_month, status, locked_by, locked_at,
		          COALESCE(notes, ''), created_at, updated_at
	`, stationID, req.PeriodMonth, userID, req.Notes).Scan(
		&fp.ID, &fp.StationID, &fp.PeriodMonth, &fp.Status,
		&fp.LockedBy, &fp.LockedAt, &fp.Notes, &fp.CreatedAt, &fp.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("lock period: %w", err)
	}
	return &fp, nil
}

// ListPeriods returns all financial period records, optionally filtered by station.
func (r *Repository) ListPeriods(ctx context.Context, tenant, stationID string) ([]FinancialPeriod, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `
		SELECT id, station_id, period_month, status, locked_by, locked_at,
		       COALESCE(notes, ''), created_at, updated_at
		FROM financial_periods
	`
	args := []interface{}{}
	if stationID != "" {
		q += ` WHERE station_id = $1`
		args = append(args, stationID)
	}
	q += ` ORDER BY period_month DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list periods: %w", err)
	}
	defer rows.Close()

	var result []FinancialPeriod
	for rows.Next() {
		var fp FinancialPeriod
		if err := rows.Scan(
			&fp.ID, &fp.StationID, &fp.PeriodMonth, &fp.Status,
			&fp.LockedBy, &fp.LockedAt, &fp.Notes, &fp.CreatedAt, &fp.UpdatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, fp)
	}
	return result, rows.Err()
}

// ─── CSV export ───────────────────────────────────────────────────────────────

// ExportPLCSV returns a CSV of double-entry journal lines for the P&L period.
func (r *Repository) ExportPLCSV(ctx context.Context, tenant, stationID string, from, to time.Time) ([]byte, error) {
	pl, err := r.GetStationPL(ctx, tenant, stationID, from, to)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Header
	_ = w.Write([]string{"Date", "Reference", "Account", "Debit", "Credit"})

	date := from.Format("2006-01-02")
	ref := fmt.Sprintf("PL-%s-%s", stationID[:8], from.Format("200601"))

	formatF := func(f float64) string {
		return fmt.Sprintf("%.2f", f)
	}

	for _, p := range pl.Products {
		// Revenue line — credit
		_ = w.Write([]string{date, ref, "Revenue_" + p.FuelProduct, "", formatF(p.Revenue)})
		// Output VAT — credit
		_ = w.Write([]string{date, ref, "VAT_Output_" + p.FuelProduct, "", formatF(p.OutputVAT)})

		if p.COGS != nil {
			// COGS — debit
			_ = w.Write([]string{date, ref, "COGS_" + p.FuelProduct, formatF(*p.COGS), ""})
		}
		if p.InputVAT != nil {
			// Input VAT recoverable — credit
			_ = w.Write([]string{date, ref, "VAT_Input_" + p.FuelProduct, "", formatF(*p.InputVAT)})
		}
	}

	// Operating expenses — debit
	_ = w.Write([]string{date, ref, "Operating_Expenses", formatF(pl.OperatingExpenses), ""})

	// Net operating profit — debit (balancing entry)
	if pl.NetOperatingProfit != nil {
		nop := *pl.NetOperatingProfit
		if nop >= 0 {
			_ = w.Write([]string{date, ref, "Net_Profit", formatF(nop), ""})
		} else {
			_ = w.Write([]string{date, ref, "Net_Loss", "", formatF(-nop)})
		}
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}
