package suppliers

import (
	"errors"
	"time"
)

// ─── Sentinel errors ───────────────────────────────────────────────────────────

var (
	ErrPONotDraft     = errors.New("purchase order is not in draft status")
	ErrPONotSubmitted = errors.New("purchase order is not in submitted status")
	ErrPONotApproved  = errors.New("purchase order is not in approved/partially_delivered status")
	ErrPOCancelled    = errors.New("purchase order is already cancelled")
	ErrInvAlreadyPaid = errors.New("invoice is already fully paid")
)

// ─── Supplier ─────────────────────────────────────────────────────────────────

type Supplier struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email,omitempty"`
	Phone     string    `json:"phone,omitempty"`
	Address   string    `json:"address,omitempty"`
	TaxID     string    `json:"tax_id,omitempty"`
	IsActive  bool      `json:"is_active"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ─── Purchase Order ───────────────────────────────────────────────────────────

type POLineItem struct {
	ID              string  `json:"id"`
	POID            string  `json:"po_id"`
	TankID          string  `json:"tank_id"`
	FuelProduct     string  `json:"fuel_product"`
	QuantityLitres  float64 `json:"quantity_litres"`
	UnitPrice       float64 `json:"unit_price"`
	TotalPrice      float64 `json:"total_price"`
	ReceivedLitres  float64 `json:"received_litres"`
	RemainingLitres float64 `json:"remaining_litres"` // computed: quantity - received
}

type PurchaseOrder struct {
	ID                   string       `json:"id"`
	StationID            string       `json:"station_id"`
	SupplierID           string       `json:"supplier_id"`
	SupplierName         string       `json:"supplier_name"`
	PONumber             string       `json:"po_number"`
	PODate               time.Time    `json:"po_date"`
	ExpectedDeliveryDate *time.Time   `json:"expected_delivery_date,omitempty"`
	TotalAmount          float64      `json:"total_amount"`
	Status               string       `json:"status"`
	LineItems            []POLineItem `json:"line_items"`
	SubmittedBy          *string      `json:"submitted_by,omitempty"`
	SubmittedAt          *time.Time   `json:"submitted_at,omitempty"`
	ApprovedBy           *string      `json:"approved_by,omitempty"`
	ApprovedAt           *time.Time   `json:"approved_at,omitempty"`
	ReviewNotes          string       `json:"review_notes,omitempty"`
	CreatedBy            string       `json:"created_by"`
	CreatedAt            time.Time    `json:"created_at"`
	UpdatedAt            time.Time    `json:"updated_at"`
}

// ─── Supplier Invoice ─────────────────────────────────────────────────────────

type SupplierInvoice struct {
	ID              string    `json:"id"`
	SupplierID      string    `json:"supplier_id"`
	SupplierName    string    `json:"supplier_name"`
	PurchaseOrderID *string   `json:"purchase_order_id,omitempty"`
	InvoiceNumber   string    `json:"invoice_number"`
	InvoiceDate     time.Time `json:"invoice_date"`
	DueDate         time.Time `json:"due_date"`
	TotalAmount     float64   `json:"total_amount"`
	PaidAmount      float64   `json:"paid_amount"`
	BalanceDue      float64   `json:"balance_due"`
	Status          string    `json:"status"`
	Notes           string    `json:"notes,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ─── Supplier Payment ─────────────────────────────────────────────────────────

type SupplierPayment struct {
	ID            string    `json:"id"`
	InvoiceID     string    `json:"invoice_id"`
	Amount        float64   `json:"amount"`
	PaymentMethod string    `json:"payment_method"`
	Reference     string    `json:"reference,omitempty"`
	RecordedBy    string    `json:"recorded_by"`
	PaidAt        time.Time `json:"paid_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateSupplierReq struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	TaxID   string `json:"tax_id"`
}

type UpdateSupplierReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
	TaxID    string `json:"tax_id"`
	IsActive *bool  `json:"is_active"`
}

type CreatePOLineItemReq struct {
	TankID         string  `json:"tank_id"`
	FuelProduct    string  `json:"fuel_product"`
	QuantityLitres float64 `json:"quantity_litres"`
	UnitPrice      float64 `json:"unit_price"`
}

type CreatePOReq struct {
	StationID            string                `json:"station_id"`
	SupplierID           string                `json:"supplier_id"`
	ExpectedDeliveryDate string                `json:"expected_delivery_date"` // RFC3339
	LineItems            []CreatePOLineItemReq `json:"line_items"`
}

type ReviewPOReq struct {
	Notes string `json:"notes"`
}

type CreateInvoiceReq struct {
	SupplierID      string  `json:"supplier_id"`
	PurchaseOrderID string  `json:"purchase_order_id"` // optional
	InvoiceNumber   string  `json:"invoice_number"`
	InvoiceDate     string  `json:"invoice_date"` // RFC3339
	DueDate         string  `json:"due_date"`     // RFC3339
	TotalAmount     float64 `json:"total_amount"`
	Notes           string  `json:"notes"`
}

type RecordPaymentReq struct {
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
	Reference     string  `json:"reference"`
	PaidAt        string  `json:"paid_at"` // RFC3339; defaults to NOW()
}
