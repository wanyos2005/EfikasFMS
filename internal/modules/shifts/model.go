package shifts

import (
	"encoding/json"
	"errors"
	"time"
)

// ─── Status constants ─────────────────────────────────────────────────────────

type ShiftStatus string

const (
	ShiftStatusOpen   ShiftStatus = "open"
	ShiftStatusClosed ShiftStatus = "closed"
)

// ─── Domain models ────────────────────────────────────────────────────────────

type Shift struct {
	ID           string      `json:"id"`
	StationID    string      `json:"station_id"`
	CashierID    string      `json:"cashier_id"`
	TemplateID   *string     `json:"template_id,omitempty"`
	TemplateName string      `json:"template_name,omitempty"`
	Status       ShiftStatus `json:"status"`
	OpenedAt     time.Time   `json:"opened_at"`
	ClosedAt     *time.Time  `json:"closed_at,omitempty"`
	OpeningCash  float64     `json:"opening_cash"`
	ClosingCash  *float64    `json:"closing_cash,omitempty"`
	Notes        string      `json:"notes,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// ShiftTemplate is a named shift schedule for a station (e.g. "Day", "Night").
type ShiftTemplate struct {
	ID         string    `json:"id"`
	StationID  string    `json:"station_id"`
	Name       string    `json:"name"`
	StartTime  string    `json:"start_time"` // "HH:MM"
	EndTime    string    `json:"end_time"`   // "HH:MM"
	OrderIndex int       `json:"order_index"`
	IsActive   bool      `json:"is_active"`
	CreatedBy  string    `json:"created_by,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// PumpAssignment links a cashier to a pump (and all its nozzles) within a shift.
type PumpAssignment struct {
	ID          string    `json:"id"`
	ShiftID     string    `json:"shift_id"`
	PumpID      string    `json:"pump_id"`
	CashierID   string    `json:"cashier_id"`
	AssignedAt  time.Time `json:"assigned_at"`
	PumpName    string    `json:"pump_name,omitempty"`
	CashierName string    `json:"cashier_name,omitempty"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type OpenShiftReq struct {
	StationID   string  `json:"station_id"`   // optional: admins supply this; station_manager uses JWT station
	TemplateID  *string `json:"template_id"`
	OpeningCash float64 `json:"opening_cash"`
	Notes       string  `json:"notes"`
}

type CloseShiftReq struct {
	ClosingCash float64 `json:"closing_cash"`
	Notes       string  `json:"notes"`
}

type CreateTemplateReq struct {
	StationID  string `json:"station_id"`
	Name       string `json:"name"`
	StartTime  string `json:"start_time"` // "06:00"
	EndTime    string `json:"end_time"`   // "18:00"
	OrderIndex int    `json:"order_index"`
}

type UpdateTemplateReq struct {
	Name       *string `json:"name"`
	StartTime  *string `json:"start_time"`
	EndTime    *string `json:"end_time"`
	OrderIndex *int    `json:"order_index"`
	IsActive   *bool   `json:"is_active"`
}

type AssignPumpReq struct {
	PumpID    string `json:"pump_id"`
	CashierID string `json:"cashier_id"`
}

// ─── List filter ──────────────────────────────────────────────────────────────

type ListFilter struct {
	StationID string
	Status    ShiftStatus
}

// ─── Reconciliation ───────────────────────────────────────────────────────────

// NozzlePrefill is one nozzle row in the reconciliation pre-fill response.
type NozzlePrefill struct {
	NozzleID     string  `json:"nozzle_id"`
	NozzleLabel  string  `json:"nozzle_label"`
	FuelProduct  string  `json:"fuel_product"`
	OpeningMeter float64 `json:"opening_meter"`
	POSVolume    float64 `json:"pos_volume"`
}

// TankPrefill is one tank row in the reconciliation pre-fill response.
type TankPrefill struct {
	TankID           string  `json:"tank_id"`
	TankName         string  `json:"tank_name"`
	FuelProduct      string  `json:"fuel_product"`
	CapacityLitres   float64 `json:"capacity_litres"`
	OpeningDipLitres float64 `json:"opening_dip_litres"`
	DeliveriesLitres float64 `json:"deliveries_litres"`
	SalesLitres      float64 `json:"sales_litres"`
}

// CenterPrefill is one cash-collection centre in the reconciliation pre-fill.
// center_type: 'pump' | 'lubricant' | 'lpg' | 'shop'
type CenterPrefill struct {
	CenterType       string  `json:"center_type"`
	CenterLabel      string  `json:"center_label"`
	PumpID           *string `json:"pump_id,omitempty"`
	AssignedUserID   *string `json:"assigned_user_id,omitempty"`
	AssignedUserName string  `json:"assigned_user_name"`
	ExpectedCash     float64 `json:"expected_cash"`
}

// ShopCategoryPrefill is one product-category row for the shop breakdown step.
type ShopCategoryPrefill struct {
	CategoryID   string  `json:"category_id"`
	CategoryName string  `json:"category_name"`
	CashSales    float64 `json:"cash_sales"`
	TotalSales   float64 `json:"total_sales"`
}

// ReconciliationPrefill is returned by GET /shifts/{id}/reconciliation/prefill.
type ReconciliationPrefill struct {
	OpeningCash      float64               `json:"opening_cash"`
	CashSales        float64               `json:"cash_sales"`
	MpesaSales       float64               `json:"mpesa_sales"`
	CardSales        float64               `json:"card_sales"`
	CreditSales      float64               `json:"credit_sales"`
	TotalFuelRevenue float64               `json:"total_fuel_revenue"`
	ShopCashSales    float64               `json:"shop_cash_sales"`
	ShopTotalRevenue float64               `json:"shop_total_revenue"`
	POSVolumeSold    float64               `json:"pos_volume_sold"`
	Nozzles          []NozzlePrefill       `json:"nozzles"`
	Tanks            []TankPrefill         `json:"tanks"`
	Centers          []CenterPrefill       `json:"centers"`
	ShopCategories   []ShopCategoryPrefill `json:"shop_categories"`
}

// TankSummaryItem is one row inside shift_reconciliations.tank_summary JSONB.
type TankSummaryItem struct {
	TankID                string  `json:"tank_id"`
	TankName              string  `json:"tank_name"`
	FuelProduct           string  `json:"fuel_product"`
	OpeningDipLitres      float64 `json:"opening_dip_litres"`
	DeliveriesLitres      float64 `json:"deliveries_litres"`
	SalesLitres           float64 `json:"sales_litres"`
	ClosingDipLitres      float64 `json:"closing_dip_litres"`
	ExpectedClosingLitres float64 `json:"expected_closing_litres"`
	VarianceLitres        float64 `json:"variance_litres"`
}

// CenterReconciliation is a stored per-centre cash reconciliation record.
type CenterReconciliation struct {
	ID               string  `json:"id"`
	CenterType       string  `json:"center_type"`
	CenterLabel      string  `json:"center_label"`
	PumpID           *string `json:"pump_id,omitempty"`
	AssignedUserID   *string `json:"assigned_user_id,omitempty"`
	AssignedUserName string  `json:"assigned_user_name"`
	ExpectedCash     float64 `json:"expected_cash"`
	ActualCash       float64 `json:"actual_cash"`
	Variance         float64 `json:"variance"` // actual - expected (negative = short)
}

// VarianceResolution is a stored variance resolution record.
type VarianceResolution struct {
	ID             string    `json:"id"`
	CenterLabel    string    `json:"center_label"`
	ResolutionType string    `json:"resolution_type"`
	Amount         float64   `json:"amount"`
	Notes          string    `json:"notes,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// ShiftReconciliation is the stored record returned by GET /shifts/{id}/reconciliation.
type ShiftReconciliation struct {
	ID                  string                 `json:"id"`
	ShiftID             string                 `json:"shift_id"`
	CashSales           float64                `json:"cash_sales"`
	MpesaSales          float64                `json:"mpesa_sales"`
	CardSales           float64                `json:"card_sales"`
	CreditSales         float64                `json:"credit_sales"`
	TotalFuelRevenue    float64                `json:"total_fuel_revenue"`
	ShopCashSales       float64                `json:"shop_cash_sales"`
	ShopTotalRevenue    float64                `json:"shop_total_revenue"`
	OpeningCash         float64                `json:"opening_cash"`
	CashCounted         float64                `json:"cash_counted"`
	ExpectedCash        float64                `json:"expected_cash"`
	CashVariance        float64                `json:"cash_variance"`
	MeterVolumeSold     float64                `json:"meter_volume_sold"`
	POSVolumeSold       float64                `json:"pos_volume_sold"`
	MeterVarianceLitres float64                `json:"meter_variance_litres"`
	MpesaVerified       bool                   `json:"mpesa_verified"`
	CardVerified        bool                   `json:"card_verified"`
	TankSummary         json.RawMessage        `json:"tank_summary"`
	Centers             []CenterReconciliation `json:"centers"`
	Resolutions         []VarianceResolution   `json:"resolutions"`
	Notes               string                 `json:"notes,omitempty"`
	SubmittedBy         string                 `json:"submitted_by"`
	SubmittedAt         time.Time              `json:"submitted_at"`
	CreatedAt           time.Time              `json:"created_at"`
}

// MeterReadingItem is one nozzle closing meter entry in ReconcileReq.
type MeterReadingItem struct {
	NozzleID   string  `json:"nozzle_id"`
	MeterValue float64 `json:"meter_value"`
}

// DipReadingItem is one tank closing dip entry in ReconcileReq.
type DipReadingItem struct {
	TankID       string  `json:"tank_id"`
	DipCM        float64 `json:"dip_cm"`
	VolumeLitres float64 `json:"volume_litres"`
}

// CenterActualItem is one centre's actual cash, supplied in ReconcileReq.
type CenterActualItem struct {
	CenterType string  `json:"center_type"`
	PumpID     *string `json:"pump_id,omitempty"`
	ActualCash float64 `json:"actual_cash"`
}

// VarianceResolutionReq is a resolution for one variance, supplied in ReconcileReq.
type VarianceResolutionReq struct {
	CenterType     string  `json:"center_type"`
	PumpID         *string `json:"pump_id,omitempty"`
	TankID         *string `json:"tank_id,omitempty"`     // set for tank-source resolutions
	CenterLabel    string  `json:"center_label"`
	ResolutionType string  `json:"resolution_type"` // employee_debit|company_writeoff|adjusted|iou|fuel_shrinkage|calibration_error
	VarianceSource string  `json:"variance_source"` // "cash"|"meter"|"tank"
	Amount         float64 `json:"amount"`
	Notes          string  `json:"notes"`
	AssignedUserID string  `json:"assigned_user_id,omitempty"` // for employee_debit — who owes
}

// ReconcileReq is the body for POST /shifts/{id}/reconcile.
type ReconcileReq struct {
	ClosingCash         float64                 `json:"closing_cash"`
	Notes               string                  `json:"notes"`
	MeterReadings       []MeterReadingItem      `json:"meter_readings"`
	DipReadings         []DipReadingItem        `json:"dip_readings"`
	CenterActuals       []CenterActualItem      `json:"center_actuals"`
	VarianceResolutions []VarianceResolutionReq `json:"variance_resolutions"`
	MpesaVerified       bool                    `json:"mpesa_verified"`
	CardVerified        bool                    `json:"card_verified"`
}

var ErrShiftNotOpen = errors.New("shift is not open or does not exist")

// ─── Center Detail ────────────────────────────────────────────────────────────

// CenterDetailItem is one transaction line for the per-center detail report.
type CenterDetailItem struct {
	Time          string  `json:"time"`           // RFC3339 timestamp
	Description   string  `json:"description"`    // nozzle label or product name
	SubLabel      string  `json:"sub_label"`      // fuel product or category name
	Quantity      float64 `json:"quantity"`       // litres or unit count
	UnitPrice     float64 `json:"unit_price"`
	Total         float64 `json:"total"`
	PaymentMethod string  `json:"payment_method"`
	CashierName   string  `json:"cashier_name"`
}

// CenterDetailResponse is returned by GET /shifts/{id}/center-detail.
type CenterDetailResponse struct {
	CenterLabel  string             `json:"center_label"`
	CenterType   string             `json:"center_type"`
	PumpID       *string            `json:"pump_id,omitempty"`
	CashTotal    float64            `json:"cash_total"`
	TotalRevenue float64            `json:"total_revenue"`
	Items        []CenterDetailItem `json:"items"`
}

// ─── Staff Debits ─────────────────────────────────────────────────────────────

// StaffDebitItem is one employee_debit variance resolution, used for the staff balances report.
type StaffDebitItem struct {
	ResolutionID  string    `json:"resolution_id"`
	ShiftID       string    `json:"shift_id"`
	ShiftOpenedAt time.Time `json:"shift_opened_at"`
	EmployeeID    string    `json:"employee_id"`
	EmployeeName  string    `json:"employee_name"`
	CenterLabel   string    `json:"center_label"`
	VarianceSource string   `json:"variance_source"`
	Amount        float64   `json:"amount"`
	Notes         string    `json:"notes,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// ─── Staff Assignments ────────────────────────────────────────────────────────

// StaffAssignment is one row in shift_assignments.
type StaffAssignment struct {
	ID         string    `json:"id"`
	ShiftID    string    `json:"shift_id"`
	UserID     string    `json:"user_id"`
	UserName   string    `json:"user_name"`
	RoleType   string    `json:"role_type"` // pump | shop | other
	PumpID     *string   `json:"pump_id,omitempty"`
	Label      string    `json:"label"`
	Notes      string    `json:"notes,omitempty"`
	AssignedAt time.Time `json:"assigned_at"`
}

// AddStaffAssignmentReq is the body for POST /shifts/{id}/staff.
type AddStaffAssignmentReq struct {
	UserID   string  `json:"user_id"`
	RoleType string  `json:"role_type"`
	PumpID   *string `json:"pump_id,omitempty"`
	Label    string  `json:"label"`
	Notes    string  `json:"notes,omitempty"`
}
