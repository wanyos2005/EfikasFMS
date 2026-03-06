package pos

import "time"

// ─── Payment method constants ─────────────────────────────────────────────────

type PaymentMethod string

const (
	PaymentCash   PaymentMethod = "cash"
	PaymentMpesa  PaymentMethod = "mpesa"
	PaymentCard   PaymentMethod = "card"
	PaymentCredit PaymentMethod = "credit"
)

// ─── Domain models ────────────────────────────────────────────────────────────

type Sale struct {
	ID             string        `json:"id"`
	ReceiptNumber  string        `json:"receipt_number"`
	ShiftID        string        `json:"shift_id"`
	NozzleID       string        `json:"nozzle_id"`
	CashierID      string        `json:"cashier_id"`
	FuelProduct    string        `json:"fuel_product"`
	QuantityLitres float64       `json:"quantity_litres"`
	UnitPrice      float64       `json:"unit_price"`
	TotalAmount    float64       `json:"total_amount"`
	PaymentMethod  PaymentMethod `json:"payment_method"`
	Status         string        `json:"status"`
	FleetAccountID *string       `json:"fleet_account_id,omitempty"`
	FleetVehicleID *string       `json:"fleet_vehicle_id,omitempty"`
	VoidedBy       *string       `json:"voided_by,omitempty"`
	VoidedAt       *time.Time    `json:"voided_at,omitempty"`
	VoidReason     string        `json:"void_reason,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type DriveOff struct {
	ID              string    `json:"id"`
	ShiftID         string    `json:"shift_id"`
	NozzleID        string    `json:"nozzle_id"`
	CashierID       string    `json:"cashier_id"`
	FuelProduct     string    `json:"fuel_product"`
	QuantityLitres  float64   `json:"quantity_litres"`
	UnitPrice       float64   `json:"unit_price"`
	EstimatedAmount float64   `json:"estimated_amount"`
	VehicleReg      string    `json:"vehicle_reg,omitempty"`
	Description     string    `json:"description,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateSaleReq struct {
	ShiftID        string        `json:"shift_id"`
	NozzleID       string        `json:"nozzle_id"`
	FuelProduct    string        `json:"fuel_product"`
	QuantityLitres float64       `json:"quantity_litres"`
	UnitPrice      float64       `json:"unit_price"`
	PaymentMethod  PaymentMethod `json:"payment_method"`
	FleetAccountID *string       `json:"fleet_account_id"` // required when payment_method=credit
	FleetVehicleID *string       `json:"fleet_vehicle_id"` // optional for credit sales
}

type VoidSaleReq struct {
	Reason string `json:"reason"`
}

type CreateDriveOffReq struct {
	ShiftID        string  `json:"shift_id"`
	NozzleID       string  `json:"nozzle_id"`
	FuelProduct    string  `json:"fuel_product"`
	QuantityLitres float64 `json:"quantity_litres"`
	UnitPrice      float64 `json:"unit_price"`
	VehicleReg     string  `json:"vehicle_reg"`
	Description    string  `json:"description"`
}
