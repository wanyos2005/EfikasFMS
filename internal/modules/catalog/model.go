package catalog

import "time"

// ProductCategory groups products for catalog and reporting purposes.
type ProductCategory struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Product is the unified catalog entry for both fuel and non-fuel products.
// cost_price is intentionally absent — it is tracked per delivery batch in
// inventory_ledger.unit_cost (FIFO). Current stock is derived from
// inventory_ledger.running_qty, not stored here.
type Product struct {
	ID                string    `json:"id"`
	StationID         string    `json:"station_id"`
	CategoryID        string    `json:"category_id"`
	CategoryName      string    `json:"category_name,omitempty"`
	Name              string    `json:"name"`
	SKU               string    `json:"sku,omitempty"`
	Unit              string    `json:"unit"`
	SellingPrice      float64   `json:"selling_price"`
	TaxRate           float64   `json:"tax_rate"`          // VAT %: 0, 8, 16
	CollectionCenter  string    `json:"collection_center"` // pump|shop|lubricant|lpg
	RevenueAccountID  *string   `json:"revenue_account_id,omitempty"`
	RevenueAccount    string    `json:"revenue_account,omitempty"`
	COGSAccountID     *string   `json:"cogs_account_id,omitempty"`
	COGSAccount       string    `json:"cogs_account,omitempty"`
	ReorderLevel      float64   `json:"reorder_level"`
	IsActive          bool      `json:"is_active"`
	CreatedBy         *string   `json:"created_by,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateCategoryReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateProductReq struct {
	StationID        string  `json:"station_id"`
	CategoryID       string  `json:"category_id"`
	Name             string  `json:"name"`
	SKU              string  `json:"sku"`
	Unit             string  `json:"unit"`
	SellingPrice     float64 `json:"selling_price"`
	TaxRate          float64 `json:"tax_rate"`
	CollectionCenter string  `json:"collection_center"` // defaults to 'shop'
	RevenueAccountID *string `json:"revenue_account_id"`
	COGSAccountID    *string `json:"cogs_account_id"`
	ReorderLevel     float64 `json:"reorder_level"`
}

type UpdateProductReq struct {
	CategoryID       *string  `json:"category_id"`
	Name             *string  `json:"name"`
	SKU              *string  `json:"sku"`
	Unit             *string  `json:"unit"`
	SellingPrice     *float64 `json:"selling_price"`
	TaxRate          *float64 `json:"tax_rate"`
	CollectionCenter *string  `json:"collection_center"`
	RevenueAccountID *string  `json:"revenue_account_id"`
	COGSAccountID    *string  `json:"cogs_account_id"`
	ReorderLevel     *float64 `json:"reorder_level"`
	IsActive         *bool    `json:"is_active"`
}
