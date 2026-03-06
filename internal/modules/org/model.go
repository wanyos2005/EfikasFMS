package org

import "time"

// ─── Domain constants ─────────────────────────────────────────────────────────

type FuelProduct string

const (
	FuelPMS FuelProduct = "PMS" // Petrol (Premium Motor Spirit)
	FuelAGO FuelProduct = "AGO" // Diesel (Automotive Gas Oil)
	FuelDPK FuelProduct = "DPK" // Kerosene (Dual Purpose Kerosene)
)

type ReadingSource string

const (
	SourceManual     ReadingSource = "manual"
	SourceController ReadingSource = "controller"
)

// ─── Domain models (returned in API responses) ────────────────────────────────

type Tenant struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Plan      string    `json:"plan"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Branch struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Station struct {
	ID                  string    `json:"id"`
	BranchID            string    `json:"branch_id"`
	Name                string    `json:"name"`
	Address             *string   `json:"address,omitempty"`
	GPSLat              *float64  `json:"gps_lat,omitempty"`
	GPSLng              *float64  `json:"gps_lng,omitempty"`
	LicenceNumber       *string   `json:"licence_number,omitempty"`
	Phone               *string   `json:"phone,omitempty"`
	Email               *string   `json:"email,omitempty"`
	OperatingHours      *string   `json:"operating_hours,omitempty"`
	Currency            string    `json:"currency"`
	VATRate             float64   `json:"vat_rate"`
	ReceiptHeader       *string   `json:"receipt_header,omitempty"`
	ReceiptFooter       *string   `json:"receipt_footer,omitempty"`
	ReceiptNumberFormat string    `json:"receipt_number_format"`
	IsActive            bool      `json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type Pump struct {
	ID           string    `json:"id"`
	StationID    string    `json:"station_id"`
	Name         string    `json:"name"`
	SerialNumber *string   `json:"serial_number,omitempty"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Nozzle struct {
	ID          string        `json:"id"`
	PumpID      string        `json:"pump_id"`
	Label       string        `json:"label"`
	FuelProduct FuelProduct   `json:"fuel_product"`
	Source      ReadingSource `json:"source"`
	IsActive    bool          `json:"is_active"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateTenantReq struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	Plan string `json:"plan"`
}

// OnboardReq creates a new tenant + its first org_admin in one atomic request.
type OnboardReq struct {
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Plan          string `json:"plan"`
	AdminName     string `json:"admin_name"`
	AdminEmail    string `json:"admin_email"`
	AdminPassword string `json:"admin_password"`
}

type OnboardResp struct {
	Tenant     *Tenant `json:"tenant"`
	AdminID    string  `json:"admin_id"`
	AdminName  string  `json:"admin_name"`
	AdminEmail string  `json:"admin_email"`
}

type CreateBranchReq struct {
	Name string `json:"name"`
}

// Pointer fields: nil means "not provided — leave unchanged" (PATCH semantics).
type UpdateBranchReq struct {
	Name     *string `json:"name"`
	IsActive *bool   `json:"is_active"`
}

type CreateStationReq struct {
	BranchID            string   `json:"branch_id"`
	Name                string   `json:"name"`
	Address             *string  `json:"address"`
	GPSLat              *float64 `json:"gps_lat"`
	GPSLng              *float64 `json:"gps_lng"`
	LicenceNumber       *string  `json:"licence_number"`
	Phone               *string  `json:"phone"`
	Email               *string  `json:"email"`
	OperatingHours      *string  `json:"operating_hours"`
	Currency            string   `json:"currency"`
	VATRate             float64  `json:"vat_rate"`
	ReceiptHeader       *string  `json:"receipt_header"`
	ReceiptFooter       *string  `json:"receipt_footer"`
	ReceiptNumberFormat string   `json:"receipt_number_format"`
}

type UpdateStationReq struct {
	Name                *string  `json:"name"`
	Address             *string  `json:"address"`
	GPSLat              *float64 `json:"gps_lat"`
	GPSLng              *float64 `json:"gps_lng"`
	LicenceNumber       *string  `json:"licence_number"`
	Phone               *string  `json:"phone"`
	Email               *string  `json:"email"`
	OperatingHours      *string  `json:"operating_hours"`
	Currency            *string  `json:"currency"`
	VATRate             *float64 `json:"vat_rate"`
	ReceiptHeader       *string  `json:"receipt_header"`
	ReceiptFooter       *string  `json:"receipt_footer"`
	ReceiptNumberFormat *string  `json:"receipt_number_format"`
	IsActive            *bool    `json:"is_active"`
}

type CreatePumpReq struct {
	StationID    string  `json:"station_id"`
	Name         string  `json:"name"`
	SerialNumber *string `json:"serial_number"`
}

type UpdatePumpReq struct {
	Name         *string `json:"name"`
	SerialNumber *string `json:"serial_number"`
	IsActive     *bool   `json:"is_active"`
}

type CreateNozzleReq struct {
	PumpID      string      `json:"pump_id"`
	Label       string      `json:"label"`
	FuelProduct FuelProduct `json:"fuel_product"`
}

type UpdateNozzleReq struct {
	Label       *string      `json:"label"`
	FuelProduct *FuelProduct `json:"fuel_product"`
	IsActive    *bool        `json:"is_active"`
}
