package customers

import (
	"errors"
	"time"
)

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var (
	ErrCustomerNotFound    = errors.New("customer not found")
	ErrCustomerSuspended   = errors.New("customer account is suspended")
	ErrCreditLimitExceeded = errors.New("credit limit exceeded")
	ErrVehicleFuelMismatch = errors.New("vehicle not authorised for this fuel product")
	ErrVehicleTxLimit      = errors.New("transaction exceeds vehicle per-transaction litre limit")
	ErrVehicleDailyLimit   = errors.New("daily litre limit reached for this vehicle")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrAlreadyVoided       = errors.New("transaction is already void")
)

// ─── Domain models ────────────────────────────────────────────────────────────

type CustomerCategory struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Customer struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	CategoryID           string    `json:"category_id"`
	CategoryName         *string   `json:"category_name,omitempty"`
	StationID            string    `json:"station_id"`
	ContactPerson        *string   `json:"contact_person,omitempty"`
	ContactPhone         *string   `json:"contact_phone,omitempty"`
	ContactEmail         *string   `json:"contact_email,omitempty"`
	CreditLimit          float64   `json:"credit_limit"`
	BillingCycle         string    `json:"billing_cycle"`
	CurrentBalance       float64   `json:"current_balance"`        // from last customer_transactions row
	AvailableLimit       float64   `json:"available_limit"`        // credit_limit - current_balance
	CreditUtilisationPct float64   `json:"credit_utilisation_pct"` // balance/limit*100
	IsSuspended          bool      `json:"is_suspended"`
	Status               string    `json:"status"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type CustomerVehicle struct {
	ID               string    `json:"id"`
	CustomerID       string    `json:"customer_id"`
	Registration     string    `json:"registration"`
	Make             *string   `json:"make,omitempty"`
	Model            *string   `json:"model,omitempty"`
	FuelType         string    `json:"fuel_type"`
	DriverName       *string   `json:"driver_name,omitempty"`
	AuthCode         *string   `json:"auth_code,omitempty"`
	TxLimitLitres    *float64  `json:"tx_limit_litres,omitempty"`
	DailyLimitLitres *float64  `json:"daily_limit_litres,omitempty"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CustomerTransaction is one row in the unified sales & credit ledger.
// Line-item detail (product, qty, unit price) lives in sale_items; only
// transaction-level totals are stored here for balance/statement purposes.
type CustomerTransaction struct {
	ID                string    `json:"id"`
	CustomerID        *string   `json:"customer_id,omitempty"` // nil for cash/walk-in
	VehicleID         *string   `json:"vehicle_id,omitempty"`
	ShiftID           *string   `json:"shift_id,omitempty"`
	CashierID         *string   `json:"cashier_id,omitempty"`
	EntryType         string    `json:"entry_type"`
	TransactionType   string    `json:"transaction_type"`
	PaymentMethod     string    `json:"payment_method"`
	TotalSellingPrice *float64  `json:"total_selling_price,omitempty"`
	TotalCostPrice    *float64  `json:"total_cost_price,omitempty"`
	DiscountAmount    float64   `json:"discount_amount"`
	RunningBalance    float64   `json:"running_balance"`
	AvailableLimit    float64   `json:"available_limit"`
	Status            string    `json:"status"`
	VoidReason        *string   `json:"void_reason,omitempty"`
	ReceiptNumber     *string   `json:"receipt_number,omitempty"`
	LPONumber         *string   `json:"lpo_number,omitempty"`
	PumpID            *string   `json:"pump_id,omitempty"`
	CentreID          *string   `json:"centre_id,omitempty"`
	ReferenceID       *string   `json:"reference_id,omitempty"`
	ReferenceType     *string   `json:"reference_type,omitempty"`
	Notes             *string   `json:"notes,omitempty"`
	RecordedBy        string    `json:"recorded_by"`
	CreatedAt         time.Time `json:"created_at"`
}

type CustomerPayment struct {
	ID            string    `json:"id"`
	CustomerID    string    `json:"customer_id"`
	Amount        float64   `json:"amount"`
	PaymentMethod string    `json:"payment_method"`
	Reference     *string   `json:"reference,omitempty"`
	Notes         *string   `json:"notes,omitempty"`
	RecordedBy    string    `json:"recorded_by"`
	PaidAt        time.Time `json:"paid_at"`
	CreatedAt     time.Time `json:"created_at"`
	TransactionID string    `json:"transaction_id"` // ledger row created alongside
}

// StatementEntry is one line on a customer account statement.
// Line-item detail is available via sale_items for sale entries.
type StatementEntry struct {
	ID                string    `json:"id"`
	Date              time.Time `json:"date"`
	EntryType         string    `json:"entry_type"`
	TransactionType   string    `json:"transaction_type"`
	PaymentMethod     string    `json:"payment_method"`
	TotalSellingPrice *float64  `json:"total_selling_price,omitempty"`
	DiscountAmount    float64   `json:"discount_amount"`
	RunningBalance    float64   `json:"running_balance"`
	ReceiptNumber     *string   `json:"receipt_number,omitempty"`
	LPONumber         *string   `json:"lpo_number,omitempty"`
	VehicleReg        *string   `json:"vehicle_reg,omitempty"`
	Notes             *string   `json:"notes,omitempty"`
}

type StatementResponse struct {
	CustomerID     string           `json:"customer_id"`
	CustomerName   string           `json:"customer_name"`
	OpeningBalance float64          `json:"opening_balance"`
	ClosingBalance float64          `json:"closing_balance"`
	TotalDebits    float64          `json:"total_debits"`
	TotalCredits   float64          `json:"total_credits"`
	Entries        []StatementEntry `json:"entries"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateCategoryReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateCustomerReq struct {
	Name          string  `json:"name"`
	CategoryID    string  `json:"category_id"`
	StationID     string  `json:"station_id"`
	ContactPerson string  `json:"contact_person"`
	ContactPhone  string  `json:"contact_phone"`
	ContactEmail  string  `json:"contact_email"`
	CreditLimit   float64 `json:"credit_limit"`
	BillingCycle  string  `json:"billing_cycle"`
}

type UpdateCustomerReq struct {
	Name          *string  `json:"name"`
	CategoryID    *string  `json:"category_id"`
	ContactPerson *string  `json:"contact_person"`
	ContactPhone  *string  `json:"contact_phone"`
	ContactEmail  *string  `json:"contact_email"`
	CreditLimit   *float64 `json:"credit_limit"`
	BillingCycle  *string  `json:"billing_cycle"`
	Status        *string  `json:"status"`
}

type CreateVehicleReq struct {
	Registration     string   `json:"registration"`
	Make             string   `json:"make"`
	Model            string   `json:"model"`
	FuelType         string   `json:"fuel_type"`
	DriverName       string   `json:"driver_name"`
	AuthCode         string   `json:"auth_code"`          // optional; auto-generated if blank
	TxLimitLitres    *float64 `json:"tx_limit_litres"`    // nil = no limit
	DailyLimitLitres *float64 `json:"daily_limit_litres"` // nil = no limit
}

type UpdateVehicleReq struct {
	Registration     *string  `json:"registration"`
	Make             *string  `json:"make"`
	Model            *string  `json:"model"`
	FuelType         *string  `json:"fuel_type"`
	DriverName       *string  `json:"driver_name"`
	TxLimitLitres    *float64 `json:"tx_limit_litres"`
	DailyLimitLitres *float64 `json:"daily_limit_litres"`
	IsActive         *bool    `json:"is_active"`
}

// RecordTransactionReq is used by the POS/shop modules when creating a sale.
// customer_id is nil for cash/walk-in sales.
// Line-item detail (product, qty, unit price) is written to sale_items separately.
type RecordTransactionReq struct {
	CustomerID        *string  `json:"customer_id"`
	VehicleID         *string  `json:"vehicle_id"`
	ShiftID           *string  `json:"shift_id"`
	CashierID         string   `json:"cashier_id"`
	EntryType         string   `json:"entry_type"`
	TransactionType   string   `json:"transaction_type"`
	PaymentMethod     string   `json:"payment_method"`
	TotalSellingPrice *float64 `json:"total_selling_price"`
	TotalCostPrice    *float64 `json:"total_cost_price"`
	DiscountAmount    float64  `json:"discount_amount"`
	ReceiptNumber     *string  `json:"receipt_number"`
	LPONumber         *string  `json:"lpo_number"`
	PumpID            *string  `json:"pump_id"`
	CentreID          *string  `json:"centre_id"`
	ReferenceID       *string  `json:"reference_id"`
	ReferenceType     *string  `json:"reference_type"`
	Notes             *string  `json:"notes"`
}

type RecordPaymentReq struct {
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
	Reference     string  `json:"reference"`
	Notes         string  `json:"notes"`
	PaidAt        string  `json:"paid_at"` // RFC3339; defaults to NOW() if blank
}

type RecordAdjustmentReq struct {
	Amount    float64 `json:"amount"`
	Direction string  `json:"direction"` // "debit" | "credit"
	Reason    string  `json:"reason"`
}

type VoidTransactionReq struct {
	Reason string `json:"reason"`
}

type VerifyVehicleReq struct {
	AuthCode string `json:"auth_code"`
}
