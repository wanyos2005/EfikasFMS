package stock

import "time"

// ─── Domain models ────────────────────────────────────────────────────────────

type Tank struct {
	ID             string    `json:"id"`
	StationID      string    `json:"station_id"`
	Name           string    `json:"name"`
	FuelProduct    string    `json:"fuel_product"`
	CapacityLitres float64   `json:"capacity_litres"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type TankDip struct {
	ID           string     `json:"id"`
	TankID       string     `json:"tank_id"`
	ShiftID      *string    `json:"shift_id,omitempty"`
	DipCm        float64    `json:"dip_cm"`
	VolumeLitres float64    `json:"volume_litres"`
	RecordedBy   string     `json:"recorded_by"`
	RecordedAt   time.Time  `json:"recorded_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

type Delivery struct {
	ID                 string    `json:"id"`
	StationID          string    `json:"station_id"`
	TankID             string    `json:"tank_id"`
	FuelProduct        string    `json:"fuel_product"`
	QuantityLitres     float64   `json:"quantity_litres"`
	Supplier           string    `json:"supplier"`
	DeliveryNote       string    `json:"delivery_note,omitempty"`
	DeliveredAt        time.Time `json:"delivered_at"`
	ReceivedBy         string    `json:"received_by"`
	CostPricePerLitre  *float64  `json:"cost_price_per_litre,omitempty"`
	PurchaseOrderID    *string   `json:"purchase_order_id,omitempty"`
	POMatchingStatus   string    `json:"po_matching_status,omitempty"` // matched|unmatched|variance
	POVarianceLitres   *float64  `json:"po_variance_litres,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateTankReq struct {
	StationID      string  `json:"station_id"`      // optional: managers supply this; cashiers are auto-scoped via JWT
	Name           string  `json:"name"`
	FuelProduct    string  `json:"fuel_product"`
	CapacityLitres float64 `json:"capacity_litres"`
}

type CreateDipReq struct {
	TankID       string   `json:"tank_id"`
	ShiftID      string   `json:"shift_id"`       // optional
	DipCm        float64  `json:"dip_cm"`
	VolumeLitres float64  `json:"volume_litres"`
}

type CreateDeliveryReq struct {
	StationID         string  `json:"station_id"`          // optional: managers supply this; cashiers are auto-scoped via JWT
	TankID            string  `json:"tank_id"`
	FuelProduct       string  `json:"fuel_product"`
	QuantityLitres    float64 `json:"quantity_litres"`
	Supplier          string  `json:"supplier"`
	DeliveryNote      string  `json:"delivery_note"`
	CostPricePerLitre float64 `json:"cost_price_per_litre"`  // optional; 0 = not recorded
	DeliveredAt       string  `json:"delivered_at"`          // RFC3339; defaults to NOW() if blank
	PurchaseOrderID   string  `json:"purchase_order_id"`     // optional; links delivery to approved PO
}

type UpdateDeliveryCostReq struct {
	CostPricePerLitre float64 `json:"cost_price_per_litre"`
}
