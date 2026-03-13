package pos

import (
	"errors"
	"time"
)

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var (
	ErrInsufficientStock = errors.New("insufficient stock for one or more items")
	ErrEmptyCart         = errors.New("at least one item is required")
	ErrReceiptNotFound   = errors.New("receipt not found")
	ErrAlreadyVoided     = errors.New("receipt is already void")
)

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
	CustomerID     *string       `json:"customer_id,omitempty"`
	CustomerVehicleID *string    `json:"customer_vehicle_id,omitempty"`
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
	CustomerID        *string       `json:"customer_id"`        // required when payment_method=credit
	CustomerVehicleID *string       `json:"customer_vehicle_id"` // optional for credit sales
}

type VoidSaleReq struct {
	Reason string `json:"reason"`
}

// ─── Checkout / Receipt models ────────────────────────────────────────────────

// ReceiptItem is one product line on a multi-product receipt.
// cashier_id and collection_centre_id are per-item for mixed-centre receipts.
type ReceiptItem struct {
	ID                 string    `json:"id"`
	TransactionID      string    `json:"transaction_id"`
	ProductID          string    `json:"product_id"`
	ProductName        string    `json:"product_name,omitempty"`
	CollectionCentreID *string   `json:"collection_centre_id,omitempty"`
	CashierID          *string   `json:"cashier_id,omitempty"`
	Quantity           float64   `json:"quantity"`
	UnitPrice          float64   `json:"unit_price"`
	DiscountAmount     float64   `json:"discount_amount"`
	COGSAmount         float64   `json:"cogs_amount"`         // exact FIFO total cost: SUM(batch_qty × batch.unit_cost)
	TotalSellingPrice  float64   `json:"total_selling_price"` // (unit_price × quantity) - discount_amount
	CreatedAt          time.Time `json:"created_at"`
}

// Receipt is a customer_transactions row with its sale_items.
type Receipt struct {
	ID                string        `json:"id"`
	ReceiptNumber     *string       `json:"receipt_number,omitempty"`
	ShiftID           *string       `json:"shift_id,omitempty"`
	CashierID         *string       `json:"cashier_id,omitempty"`
	CustomerID        *string       `json:"customer_id,omitempty"`
	VehicleID         *string       `json:"vehicle_id,omitempty"`
	PaymentMethod     string        `json:"payment_method"`
	TotalSellingPrice float64       `json:"total_selling_price"`
	TotalCostPrice    float64       `json:"total_cost_price"`
	DiscountAmount    float64       `json:"discount_amount"`
	Status            string        `json:"status"`
	VoidReason        *string       `json:"void_reason,omitempty"`
	Notes             *string       `json:"notes,omitempty"`
	Items             []ReceiptItem `json:"items,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
}

// CheckoutItemReq is one product line submitted at checkout.
type CheckoutItemReq struct {
	ProductID          string  `json:"product_id"`
	Quantity           float64 `json:"quantity"`
	UnitPrice          float64 `json:"unit_price"`
	DiscountAmount     float64 `json:"discount_amount"`
	CashierID          string  `json:"cashier_id"`           // who sold this item
	CollectionCentreID string  `json:"collection_centre_id"` // where it was sold from
}

// CheckoutReq is the full cart submitted by the POS at checkout.
type CheckoutReq struct {
	CustomerID     *string           `json:"customer_id"`     // nil = walk-in / cash sale
	VehicleID      *string           `json:"vehicle_id"`
	ShiftID        string            `json:"shift_id"`
	CashierID      string            `json:"cashier_id"`      // receipt-level owner
	PaymentMethod  string            `json:"payment_method"`  // cash|mpesa|card|credit|invoice
	DiscountAmount float64           `json:"discount_amount"` // overall transaction discount
	LPONumber      *string           `json:"lpo_number"`
	Notes          *string           `json:"notes"`
	Items          []CheckoutItemReq `json:"items"`
}

type VoidReceiptReq struct {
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
