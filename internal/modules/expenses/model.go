package expenses

import (
	"errors"
	"time"
)

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var ErrReplenishmentNotPending = errors.New("replenishment is not in pending status")

// ─── Domain models ────────────────────────────────────────────────────────────

type ExpenseCategory struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PettyCashFund struct {
	ID             string    `json:"id"`
	StationID      string    `json:"station_id"`
	CurrentBalance float64   `json:"current_balance"`
	AuthLimit      float64   `json:"auth_limit"` // 0 = no per-transaction limit
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Expense struct {
	ID           string    `json:"id"`
	StationID    string    `json:"station_id"`
	ShiftID      *string   `json:"shift_id,omitempty"`
	CategoryID   string    `json:"category_id"`
	CategoryName string    `json:"category_name"`
	Amount       float64   `json:"amount"`
	Description  string    `json:"description"`
	ReceiptRef   string    `json:"receipt_ref,omitempty"`
	PaidFrom     string    `json:"paid_from"` // petty_cash | bank
	RecordedBy   string    `json:"recorded_by"`
	AuthorisedBy *string   `json:"authorised_by,omitempty"`
	EmployeeID   *string   `json:"employee_id,omitempty"`
	COAAccountID *string   `json:"coa_account_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CashReplenishment struct {
	ID          string     `json:"id"`
	StationID   string     `json:"station_id"`
	Amount      float64    `json:"amount"`
	Reason      string     `json:"reason,omitempty"`
	Status      string     `json:"status"` // pending | approved | rejected
	RequestedBy string     `json:"requested_by"`
	ReviewedBy  *string    `json:"reviewed_by,omitempty"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type BankDeposit struct {
	ID          string    `json:"id"`
	StationID   string    `json:"station_id"`
	ShiftID     *string   `json:"shift_id,omitempty"`
	Amount      float64   `json:"amount"`
	BankName    string    `json:"bank_name,omitempty"`
	SlipRef     string    `json:"slip_ref,omitempty"`
	DepositedAt time.Time `json:"deposited_at"`
	RecordedBy  string    `json:"recorded_by"`
	Notes       string    `json:"notes,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CashReconciliation is computed on-the-fly for a given shift.
type CashReconciliation struct {
	StationID    string   `json:"station_id"`
	ShiftID      string   `json:"shift_id"`
	OpeningCash  float64  `json:"opening_cash"`
	CashSales    float64  `json:"cash_sales"`    // sum of completed cash sales
	Expenses     float64  `json:"expenses"`      // sum of expenses for the shift
	BankDeposits float64  `json:"bank_deposits"` // sum of bank deposits for the shift
	ExpectedCash float64  `json:"expected_cash"` // opening + cash_sales - expenses - bank_deposits
	ActualCash   *float64 `json:"actual_cash"`   // closing_cash; nil if shift still open
	Variance     *float64 `json:"variance"`      // actual - expected; nil if shift still open
}

// CashMovement is one entry in the chronological cash movement log.
type CashMovement struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`   // shift_open|cash_sale|expense|deposit|replenishment|shift_close
	Amount      float64   `json:"amount"` // positive = cash in, negative = cash out
	Description string    `json:"description"`
	Reference   string    `json:"reference,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
	RecordedBy  string    `json:"recorded_by"`
}

// MonthlyCategoryTotal is one row in the monthly expense summary.
type MonthlyCategoryTotal struct {
	CategoryID   string  `json:"category_id"`
	CategoryName string  `json:"category_name"`
	TotalAmount  float64 `json:"total_amount"`
	Count        int     `json:"count"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateCategoryReq struct {
	Name string `json:"name"`
}

type UpdateCategoryReq struct {
	Name     *string `json:"name"`
	IsActive *bool   `json:"is_active"`
}

type InitFundReq struct {
	StationID string  `json:"station_id"`
	AuthLimit float64 `json:"auth_limit"`
}

type UpdateFundLimitReq struct {
	AuthLimit float64 `json:"auth_limit"`
}

type CreateExpenseReq struct {
	StationID    string  `json:"station_id"`  // optional for cashiers (auto from JWT)
	ShiftID      string  `json:"shift_id"`    // optional
	CategoryID   string  `json:"category_id"`
	Amount       float64 `json:"amount"`
	Description  string  `json:"description"`
	ReceiptRef   string  `json:"receipt_ref"`
	PaidFrom     string  `json:"paid_from"` // defaults to "petty_cash"
	AuthorisedBy string  `json:"authorised_by"`
	EmployeeID   string  `json:"employee_id"`    // optional — links salary/advance/deduction to a staff member
	COAAccountID string  `json:"coa_account_id"` // optional — chart of accounts tag
}

type RequestReplenishmentReq struct {
	StationID string  `json:"station_id"` // optional for cashiers
	Amount    float64 `json:"amount"`
	Reason    string  `json:"reason"`
}

type RecordDepositReq struct {
	StationID   string  `json:"station_id"` // optional for cashiers
	ShiftID     string  `json:"shift_id"`   // optional
	Amount      float64 `json:"amount"`
	BankName    string  `json:"bank_name"`
	SlipRef     string  `json:"slip_ref"`
	DepositedAt string  `json:"deposited_at"` // RFC3339; defaults to NOW() if blank
	Notes       string  `json:"notes"`
}
