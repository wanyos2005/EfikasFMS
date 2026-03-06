package fleet

import (
	"errors"
	"time"
)

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var (
	ErrAccountSuspended    = errors.New("fleet account is suspended or inactive")
	ErrCreditLimitExceeded = errors.New("credit limit exceeded")
	ErrVehicleFuelMismatch = errors.New("vehicle not authorised for this fuel product")
	ErrVehicleTxLimit      = errors.New("transaction exceeds vehicle per-transaction litre limit")
)

// ─── Domain models ────────────────────────────────────────────────────────────

type FleetAccount struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	ContactPerson        *string   `json:"contact_person,omitempty"`
	ContactPhone         *string   `json:"contact_phone,omitempty"`
	ContactEmail         *string   `json:"contact_email,omitempty"`
	CreditLimit          float64   `json:"credit_limit"`           // 0 = unlimited
	BillingCycle         string    `json:"billing_cycle"`
	CurrentBalance       float64   `json:"current_balance"`        // running debt
	CreditUtilisationPct float64   `json:"credit_utilisation_pct"` // computed: balance/limit*100
	IsSuspended          bool      `json:"is_suspended"`
	IsActive             bool      `json:"is_active"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type FleetVehicle struct {
	ID               string    `json:"id"`
	AccountID        string    `json:"account_id"`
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

type FleetInvoice struct {
	ID            string    `json:"id"`
	AccountID     string    `json:"account_id"`
	InvoiceNumber string    `json:"invoice_number"`
	PeriodFrom    time.Time `json:"period_from"`
	PeriodTo      time.Time `json:"period_to"`
	TotalAmount   float64   `json:"total_amount"`
	PaidAmount    float64   `json:"paid_amount"`
	BalanceDue    float64   `json:"balance_due"`
	Status        string    `json:"status"`
	DueDate       time.Time `json:"due_date"`
	Notes         string    `json:"notes,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type FleetPayment struct {
	ID            string    `json:"id"`
	InvoiceID     string    `json:"invoice_id"`
	AccountID     string    `json:"account_id"`
	Amount        float64   `json:"amount"`
	PaymentMethod string    `json:"payment_method"`
	Reference     string    `json:"reference,omitempty"`
	RecordedBy    string    `json:"recorded_by"`
	PaidAt        time.Time `json:"paid_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// StatementEntry is one credit sale line on an account statement.
type StatementEntry struct {
	SaleID       string    `json:"sale_id"`
	SaleDate     time.Time `json:"sale_date"`
	FuelProduct  string    `json:"fuel_product"`
	Litres       float64   `json:"litres"`
	UnitPrice    float64   `json:"unit_price"`
	Amount       float64   `json:"amount"`
	VehicleID    *string   `json:"vehicle_id,omitempty"`
	Registration *string   `json:"registration,omitempty"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateAccountReq struct {
	Name          string  `json:"name"`
	ContactPerson string  `json:"contact_person"`
	ContactPhone  string  `json:"contact_phone"`
	ContactEmail  string  `json:"contact_email"`
	CreditLimit   float64 `json:"credit_limit"`
	BillingCycle  string  `json:"billing_cycle"`
}

type UpdateAccountReq struct {
	Name          *string  `json:"name"`
	ContactPerson *string  `json:"contact_person"`
	ContactPhone  *string  `json:"contact_phone"`
	ContactEmail  *string  `json:"contact_email"`
	CreditLimit   *float64 `json:"credit_limit"`
	BillingCycle  *string  `json:"billing_cycle"`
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

type CreateInvoiceReq struct {
	PeriodFrom  string  `json:"period_from"`  // RFC3339
	PeriodTo    string  `json:"period_to"`    // RFC3339
	DueDate     string  `json:"due_date"`     // RFC3339
	TotalAmount float64 `json:"total_amount"` // manager sets this; future: auto-compute from sales
	Notes       string  `json:"notes"`
}

type RecordPaymentReq struct {
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
	Reference     string  `json:"reference"`
	PaidAt        string  `json:"paid_at"` // RFC3339; defaults to NOW() if blank
}

type VerifyVehicleReq struct {
	AuthCode string `json:"auth_code"`
}
