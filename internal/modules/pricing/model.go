package pricing

import "time"

// ─── Status constants ─────────────────────────────────────────────────────────

type PriceStatus string

const (
	PriceStatusPending    PriceStatus = "pending"
	PriceStatusActive     PriceStatus = "active"
	PriceStatusSuperseded PriceStatus = "superseded"
)

// ─── Domain model ─────────────────────────────────────────────────────────────

type FuelPrice struct {
	ID          string      `json:"id"`
	StationID   string      `json:"station_id"`
	FuelProduct string      `json:"fuel_product"`
	Price       float64     `json:"price"`
	EffectiveAt time.Time   `json:"effective_at"`
	SetBy       string      `json:"set_by"`
	ApprovedBy  *string     `json:"approved_by,omitempty"`
	Status      PriceStatus `json:"status"`
	Notes       string      `json:"notes,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

// SetPriceReq sets an immediately active price for a station+product.
type SetPriceReq struct {
	StationID   string  `json:"station_id"`
	FuelProduct string  `json:"fuel_product"`
	Price       float64 `json:"price"`
	Notes       string  `json:"notes"`
}

// SchedulePriceReq creates a pending price change that requires approval.
type SchedulePriceReq struct {
	StationID   string    `json:"station_id"`
	FuelProduct string    `json:"fuel_product"`
	Price       float64   `json:"price"`
	EffectiveAt time.Time `json:"effective_at"`
	Notes       string    `json:"notes"`
}
