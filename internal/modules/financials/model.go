package financials

import "time"

// ─── P&L models ───────────────────────────────────────────────────────────────

// ProductPL holds revenue, COGS, and margin for one fuel product in a period.
type ProductPL struct {
	FuelProduct     string   `json:"fuel_product"`
	LitresSold      float64  `json:"litres_sold"`
	Revenue         float64  `json:"revenue"`          // SUM(total_amount) for completed sales
	NetRevenue      float64  `json:"net_revenue"`      // revenue / (1 + vat_rate/100)
	OutputVAT       float64  `json:"output_vat"`       // revenue - net_revenue
	AvgCostPerLitre *float64 `json:"avg_cost_per_litre,omitempty"`
	COGS            *float64 `json:"cogs,omitempty"`            // litres_sold × avg_cost
	InputVAT        *float64 `json:"input_vat,omitempty"`       // cogs × vat/(100+vat)
	GrossProfit     *float64 `json:"gross_profit,omitempty"`    // revenue - cogs
	GrossMarginPct  *float64 `json:"gross_margin_pct,omitempty"` // gross_profit / revenue × 100
}

// StationPL is the full P&L statement for one station for a given date range.
type StationPL struct {
	StationID          string      `json:"station_id"`
	PeriodStart        time.Time   `json:"period_start"`
	PeriodEnd          time.Time   `json:"period_end"`
	PeriodStatus       string      `json:"period_status"` // open | locked
	VATRate            float64     `json:"vat_rate"`
	Products           []ProductPL `json:"products"`
	TotalRevenue       float64     `json:"total_revenue"`       // fuel + shop
	TotalNetRevenue    float64     `json:"total_net_revenue"`   // fuel + shop
	TotalOutputVAT     float64     `json:"total_output_vat"`    // fuel + shop
	TotalCOGS          *float64    `json:"total_cogs,omitempty"`
	TotalInputVAT      *float64    `json:"total_input_vat,omitempty"`
	GrossProfit        *float64    `json:"gross_profit,omitempty"`
	GrossMarginPct     *float64    `json:"gross_margin_pct,omitempty"`
	OperatingExpenses  float64     `json:"operating_expenses"`
	NetOperatingProfit *float64    `json:"net_operating_profit,omitempty"`
	NetMarginPct       *float64    `json:"net_margin_pct,omitempty"`
	VATPayable         *float64    `json:"vat_payable,omitempty"` // output_vat - input_vat
	// ─── Shop (non-fuel) sub-totals ────────────────────────────────────────────
	ShopRevenue     float64        `json:"shop_revenue"`      // grand total across all centers
	ShopNetRevenue  float64        `json:"shop_net_revenue"`
	ShopOutputVAT   float64        `json:"shop_output_vat"`
	ShopCOGS        float64        `json:"shop_cogs"`
	ShopGrossProfit float64        `json:"shop_gross_profit"`
	ShopBreakdown   []ShopCenterPL `json:"shop_breakdown"` // per collection-center subtotals
}

// ShopCenterPL is the P&L for one collection center (lubricant / lpg / shop / pump).
type ShopCenterPL struct {
	CollectionCenter string  `json:"collection_center"`
	Revenue          float64 `json:"revenue"`
	NetRevenue       float64 `json:"net_revenue"`
	OutputVAT        float64 `json:"output_vat"`
	COGS             float64 `json:"cogs"`
	GrossProfit      float64 `json:"gross_profit"`
}

// ─── Debtors models ───────────────────────────────────────────────────────────

// InvoiceAgeing is a single unpaid/partial invoice with ageing info.
type InvoiceAgeing struct {
	InvoiceID     string    `json:"invoice_id"`
	InvoiceNumber string    `json:"invoice_number"`
	BalanceDue    float64   `json:"balance_due"`
	DueDate       time.Time `json:"due_date"`
	DaysOverdue   int       `json:"days_overdue"` // 0 if not yet due
}

// DebtorBalance is the outstanding position for one fleet account.
type DebtorBalance struct {
	AccountID      string          `json:"account_id"`
	AccountName    string          `json:"account_name"`
	CreditLimit    float64         `json:"credit_limit"`
	CurrentBalance float64         `json:"current_balance"`
	UnpaidInvoices []InvoiceAgeing `json:"unpaid_invoices"`
	TotalOverdue   float64         `json:"total_overdue"`
}

// ─── Cash vs Billed model ─────────────────────────────────────────────────────

// CashVsBilled compares revenue billed to cash actually collected.
type CashVsBilled struct {
	StationID       string    `json:"station_id"`
	PeriodStart     time.Time `json:"period_start"`
	PeriodEnd       time.Time `json:"period_end"`
	TotalBilled     float64   `json:"total_billed"`      // all completed sales
	CashCollected   float64   `json:"cash_collected"`    // cash + mpesa + card
	CreditBilled    float64   `json:"credit_billed"`     // credit-payment sales
	CreditCollected float64   `json:"credit_collected"`  // fleet payments received in period
	BankDeposited   float64   `json:"bank_deposited"`    // bank_deposits in period
	NetCashPosition float64   `json:"net_cash_position"` // cash_collected + credit_collected
}

// ─── Financial period model ───────────────────────────────────────────────────

// FinancialPeriod is a lock record for one station/month.
type FinancialPeriod struct {
	ID          string     `json:"id"`
	StationID   string     `json:"station_id"`
	PeriodMonth time.Time  `json:"period_month"`
	Status      string     `json:"status"` // open | locked
	LockedBy    *string    `json:"locked_by,omitempty"`
	LockedAt    *time.Time `json:"locked_at,omitempty"`
	Notes       string     `json:"notes,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

// LockPeriodReq is the body for POST /financials/periods/lock.
type LockPeriodReq struct {
	StationID   string `json:"station_id"`   // optional for cashiers (auto-scoped via JWT)
	PeriodMonth string `json:"period_month"` // "2026-02"
	Notes       string `json:"notes"`
}
