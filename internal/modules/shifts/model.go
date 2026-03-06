package shifts

import "time"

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
