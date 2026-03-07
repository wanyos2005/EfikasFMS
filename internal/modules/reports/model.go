package reports

import "time"

// ─── Shift report ─────────────────────────────────────────────────────────────

type ShiftSalesSummary struct {
	FuelProduct    string  `json:"fuel_product"`
	PaymentMethod  string  `json:"payment_method"`
	TotalLitres    float64 `json:"total_litres"`
	TotalAmount    float64 `json:"total_amount"`
	TransactionCnt int     `json:"transaction_count"`
}

type ShiftReport struct {
	ShiftID      string              `json:"shift_id"`
	StationID    string              `json:"station_id"`
	CashierID    string              `json:"cashier_id"`
	OpenedAt     time.Time           `json:"opened_at"`
	ClosedAt     *time.Time          `json:"closed_at,omitempty"`
	Status       string              `json:"status"`
	OpeningCash  float64             `json:"opening_cash"`
	ClosingCash  float64             `json:"closing_cash"`
	Sales        []ShiftSalesSummary `json:"sales"`
	DriveOffCnt  int                 `json:"drive_off_count"`
	DriveOffLtrs float64             `json:"drive_off_litres"`
}

// ─── Daily summary ────────────────────────────────────────────────────────────

type DailySalesRow struct {
	FuelProduct   string  `json:"fuel_product"`
	PaymentMethod string  `json:"payment_method"`
	TotalLitres   float64 `json:"total_litres"`
	TotalAmount   float64 `json:"total_amount"`
	TxCount       int     `json:"transaction_count"`
}

// ─── Pump performance ─────────────────────────────────────────────────────────

type PumpPerformanceRow struct {
	NozzleID    string  `json:"nozzle_id"`
	FuelProduct string  `json:"fuel_product"`
	TotalLitres float64 `json:"total_litres"`
	TotalAmount float64 `json:"total_amount"`
	TxCount     int     `json:"transaction_count"`
}

// ─── Wet stock summary ────────────────────────────────────────────────────────

type WetStockRow struct {
	TankID         string   `json:"tank_id"`
	TankName       string   `json:"tank_name"`
	FuelProduct    string   `json:"fuel_product"`
	CapacityLitres float64  `json:"capacity_litres"`
	LastDipLitres  *float64 `json:"last_dip_litres"`
	LastDipAt      *time.Time `json:"last_dip_at,omitempty"`
}

// ─── Drive-off list ───────────────────────────────────────────────────────────

type DriveOffRow struct {
	ID             string    `json:"id"`
	ShiftID        string    `json:"shift_id"`
	NozzleID       string    `json:"nozzle_id"`
	FuelProduct    string    `json:"fuel_product"`
	QuantityLitres float64   `json:"quantity_litres"`
	EstimatedAmt   float64   `json:"estimated_amount"`
	VehicleReg     string    `json:"vehicle_reg,omitempty"`
	Description    string    `json:"description,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// ─── Module 2.5 — Management & Cross-Station Reporting ────────────────────────

// CompProductRow is one fuel product row within a StationComparisonRow.
type CompProductRow struct {
	FuelProduct string  `json:"fuel_product"`
	Litres      float64 `json:"litres"`
	Revenue     float64 `json:"revenue"`
	TxCount     int     `json:"transaction_count"`
}

// StationComparisonRow is one station in the cross-station side-by-side table.
type StationComparisonRow struct {
	StationID    string           `json:"station_id"`
	StationName  string           `json:"station_name"`
	BranchID     string           `json:"branch_id"`
	Products     []CompProductRow `json:"products"`
	TotalLitres  float64          `json:"total_litres"`
	TotalRevenue float64          `json:"total_revenue"`
	TxCount      int              `json:"transaction_count"`
}

// StationRankRow is one station in the ranking table.
type StationRankRow struct {
	Rank           int      `json:"rank"`
	StationID      string   `json:"station_id"`
	StationName    string   `json:"station_name"`
	BranchID       string   `json:"branch_id"`
	TotalLitres    float64  `json:"total_litres"`
	TotalRevenue   float64  `json:"total_revenue"`
	TotalCOGS      *float64 `json:"total_cogs,omitempty"`
	GrossProfit    *float64 `json:"gross_profit,omitempty"`
	GrossMarginPct *float64 `json:"gross_margin_pct,omitempty"`
	TxCount        int      `json:"transaction_count"`
}

// BranchProductPL is one fuel product's P&L within a BranchPL.
type BranchProductPL struct {
	FuelProduct     string   `json:"fuel_product"`
	LitresSold      float64  `json:"litres_sold"`
	Revenue         float64  `json:"revenue"`
	NetRevenue      float64  `json:"net_revenue"`
	OutputVAT       float64  `json:"output_vat"`
	AvgCostPerLitre *float64 `json:"avg_cost_per_litre,omitempty"`
	COGS            *float64 `json:"cogs,omitempty"`
	InputVAT        *float64 `json:"input_vat,omitempty"`
	GrossProfit     *float64 `json:"gross_profit,omitempty"`
	GrossMarginPct  *float64 `json:"gross_margin_pct,omitempty"`
}

// BranchPL is the aggregated P&L for a branch or the whole org (tenant).
type BranchPL struct {
	BranchID           string            `json:"branch_id,omitempty"`
	BranchName         string            `json:"branch_name,omitempty"`
	PeriodStart        time.Time         `json:"period_start"`
	PeriodEnd          time.Time         `json:"period_end"`
	VATRate            float64           `json:"vat_rate"`
	StationCount       int               `json:"station_count"`
	Products           []BranchProductPL `json:"products"`
	TotalRevenue       float64           `json:"total_revenue"`     // fuel + shop
	TotalNetRevenue    float64           `json:"total_net_revenue"` // fuel + shop
	TotalOutputVAT     float64           `json:"total_output_vat"`  // fuel + shop
	TotalCOGS          *float64          `json:"total_cogs,omitempty"`
	TotalInputVAT      *float64          `json:"total_input_vat,omitempty"`
	GrossProfit        *float64          `json:"gross_profit,omitempty"`
	GrossMarginPct     *float64          `json:"gross_margin_pct,omitempty"`
	OperatingExpenses  float64           `json:"operating_expenses"`
	NetOperatingProfit *float64          `json:"net_operating_profit,omitempty"`
	NetMarginPct       *float64          `json:"net_margin_pct,omitempty"`
	VATPayable         *float64          `json:"vat_payable,omitempty"`
	// ─── Shop (non-fuel) sub-totals ────────────────────────────────────────────
	ShopRevenue     float64        `json:"shop_revenue"`
	ShopNetRevenue  float64        `json:"shop_net_revenue"`
	ShopOutputVAT   float64        `json:"shop_output_vat"`
	ShopCOGS        float64        `json:"shop_cogs"`
	ShopGrossProfit float64        `json:"shop_gross_profit"`
	ShopBreakdown   []ShopCenterPL `json:"shop_breakdown"`
}

// ─── Shop Sales Report ────────────────────────────────────────────────────────

// ShopSalesRow is one collection-center + category + payment-method row in the shop sales report.
type ShopSalesRow struct {
	CollectionCenter string  `json:"collection_center"` // shop | lubricant | lpg | <pump name>
	CategoryName     string  `json:"category_name"`
	PaymentMethod    string  `json:"payment_method"`
	TxCount          int     `json:"transaction_count"`
	TotalAmount      float64 `json:"total_amount"`
	TotalCOGS        float64 `json:"total_cogs"`
	GrossProfit      float64 `json:"gross_profit"`
}

// ShopCenterPL is the P&L subtotal for one collection center (used in StationPL + BranchPL).
type ShopCenterPL struct {
	CollectionCenter string  `json:"collection_center"`
	Revenue          float64 `json:"revenue"`
	NetRevenue       float64 `json:"net_revenue"`
	OutputVAT        float64 `json:"output_vat"`
	COGS             float64 `json:"cogs"`
	GrossProfit      float64 `json:"gross_profit"`
}

// ProductMixRow is one fuel product's share of total sales.
type ProductMixRow struct {
	FuelProduct string  `json:"fuel_product"`
	Litres      float64 `json:"litres"`
	Revenue     float64 `json:"revenue"`
	LitresPct   float64 `json:"litres_pct"`
	RevenuePct  float64 `json:"revenue_pct"`
	TxCount     int     `json:"transaction_count"`
}

// TopCustomerRow is one fleet account ranked by fuel volume.
type TopCustomerRow struct {
	AccountID   string  `json:"account_id"`
	AccountName string  `json:"account_name"`
	TotalLitres float64 `json:"total_litres"`
	TotalAmount float64 `json:"total_amount"`
	TxCount     int     `json:"transaction_count"`
}

// AttendantRow is one cashier's performance summary.
type AttendantRow struct {
	CashierID     string  `json:"cashier_id"`
	CashierName   string  `json:"cashier_name"`
	ShiftsWorked  int     `json:"shifts_worked"`
	TotalLitres   float64 `json:"total_litres"`
	TotalRevenue  float64 `json:"total_revenue"`
	TxCount       int     `json:"transaction_count"`
	DriveOffCount int     `json:"drive_off_count"`
	DriveOffLtrs  float64 `json:"drive_off_litres"`
}

// ThroughputMonth is one calendar month in the 12-month rolling trend.
type ThroughputMonth struct {
	Month        string  `json:"month"` // "YYYY-MM"
	TotalLitres  float64 `json:"total_litres"`
	TotalRevenue float64 `json:"total_revenue"`
	TxCount      int     `json:"transaction_count"`
}

// StockVarianceRow is one station's approved-reconciliation variance summary.
type StockVarianceRow struct {
	StationID           string   `json:"station_id"`
	StationName         string   `json:"station_name"`
	ReconCount          int      `json:"reconciliation_count"`
	TotalVarianceLitres float64  `json:"total_variance_litres"`
	AvgVariancePct      float64  `json:"avg_variance_pct"`
	TotalShrinkageCost  *float64 `json:"total_shrinkage_cost,omitempty"`
}
