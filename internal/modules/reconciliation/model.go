package reconciliation

import (
	"errors"
	"time"
)

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var (
	ErrReconciliationNotDraft     = errors.New("reconciliation is not in draft status")
	ErrReconciliationNotSubmitted = errors.New("reconciliation is not in submitted status")
	ErrNoOpeningDip               = errors.New("no dip reading found at or before period start")
)

// ─── Domain models ────────────────────────────────────────────────────────────

type StockReconciliation struct {
	ID               string                `json:"id"`
	StationID        string                `json:"station_id"`
	TankID           string                `json:"tank_id"`
	PeriodStart      time.Time             `json:"period_start"`
	PeriodEnd        time.Time             `json:"period_end"`
	Status           string                `json:"status"`
	OpeningVolume    float64               `json:"opening_volume"`
	DeliveriesIn     float64               `json:"deliveries_in"`
	SalesOut         float64               `json:"sales_out"`
	TheoreticalStock float64               `json:"theoretical_stock"`
	ActualStock      float64               `json:"actual_stock"`
	VarianceLitres   float64               `json:"variance_litres"`
	VariancePct      float64               `json:"variance_pct"`
	AvgCostPrice     *float64              `json:"avg_cost_price,omitempty"`
	ShrinkageCost    *float64              `json:"shrinkage_cost,omitempty"`
	SubmittedBy      *string               `json:"submitted_by,omitempty"`
	SubmittedAt      *time.Time            `json:"submitted_at,omitempty"`
	ReviewedBy       *string               `json:"reviewed_by,omitempty"`
	ReviewedAt       *time.Time            `json:"reviewed_at,omitempty"`
	ReviewNotes      string                `json:"review_notes,omitempty"`
	Shrinkage        []ShrinkageAllocation `json:"shrinkage,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`
}

type ShrinkageAllocation struct {
	ID               string    `json:"id"`
	ReconciliationID string    `json:"reconciliation_id"`
	Category         string    `json:"category"`
	Litres           float64   `json:"litres"`
	Notes            string    `json:"notes,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// TheoreticalStockResult is computed on-demand and never persisted.
type TheoreticalStockResult struct {
	TankID           string    `json:"tank_id"`
	TankName         string    `json:"tank_name"`
	FuelProduct      string    `json:"fuel_product"`
	StationID        string    `json:"station_id"`
	PeriodStart      time.Time `json:"period_start"`
	PeriodEnd        time.Time `json:"period_end"`
	OpeningVolume    float64   `json:"opening_volume"`
	DeliveriesIn     float64   `json:"deliveries_in"`
	SalesOut         float64   `json:"sales_out"`
	TheoreticalStock float64   `json:"theoretical_stock"`
	ActualStock      float64   `json:"actual_stock"`
	VarianceLitres   float64   `json:"variance_litres"`
	VariancePct      float64   `json:"variance_pct"`
	AvgCostPrice     *float64  `json:"avg_cost_price,omitempty"`
	ShrinkageCost    *float64  `json:"shrinkage_cost,omitempty"`
}

type VarianceTrendEntry struct {
	Month          string  `json:"month"`
	TheoreticalVol float64 `json:"theoretical_vol"`
	ActualVol      float64 `json:"actual_vol"`
	VarianceLitres float64 `json:"variance_litres"`
	VariancePct    float64 `json:"variance_pct"`
}

type SupplierDelivery struct {
	DeliveryID      string    `json:"delivery_id"`
	TankID          string    `json:"tank_id"`
	Supplier        string    `json:"supplier"`
	DeliveryNote    string    `json:"delivery_note,omitempty"`
	FuelProduct     string    `json:"fuel_product"`
	DeliveredLitres float64   `json:"delivered_litres"`
	CostPerLitre    *float64  `json:"cost_per_litre,omitempty"`
	TotalCost       *float64  `json:"total_cost,omitempty"`
	DeliveredAt     time.Time `json:"delivered_at"`
}

type YTDShrinkageCost struct {
	Year                 int     `json:"year"`
	TotalShrinkageLitres float64 `json:"total_shrinkage_litres"`
	TotalShrinkageCost   float64 `json:"total_shrinkage_cost"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateReconReq struct {
	TankID      string `json:"tank_id"`
	PeriodStart string `json:"period_start"` // "2026-02-01"
	PeriodEnd   string `json:"period_end"`   // "2026-02-28"
}

type ReviewReconReq struct {
	Notes string `json:"notes"`
}

type AddShrinkageReq struct {
	Category string  `json:"category"` // evaporation|measurement_error|theft|other
	Litres   float64 `json:"litres"`
	Notes    string  `json:"notes"`
}
