package shop

import "time"

// ─── Domain models ────────────────────────────────────────────────────────────

type ProductCategory struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Product struct {
	ID               string    `json:"id"`
	StationID        string    `json:"station_id"`
	CategoryID       string    `json:"category_id"`
	CategoryName     string    `json:"category_name,omitempty"`
	Name             string    `json:"name"`
	SKU              string    `json:"sku,omitempty"`
	Unit             string    `json:"unit"`
	CostPrice        float64   `json:"cost_price"`
	SellingPrice     float64   `json:"selling_price"`
	TaxRate          float64   `json:"tax_rate"`          // VAT %: 0, 8, 16
	CollectionCenter string    `json:"collection_center"` // pump|lubricant|lpg|shop
	RevenueAccountID *string   `json:"revenue_account_id,omitempty"`
	RevenueAccount   string    `json:"revenue_account,omitempty"`
	COGSAccountID    *string   `json:"cogs_account_id,omitempty"`
	COGSAccount      string    `json:"cogs_account,omitempty"`
	StockQty         float64   `json:"stock_qty"`
	ReorderLevel     float64   `json:"reorder_level"`
	IsActive         bool      `json:"is_active"`
	CreatedBy        *string   `json:"created_by,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ShopSaleItem struct {
	ID          string    `json:"id"`
	SaleID      string    `json:"sale_id"`
	ProductID   string    `json:"product_id"`
	ProductName string    `json:"product_name,omitempty"`
	Quantity    float64   `json:"quantity"`
	UnitPrice   float64   `json:"unit_price"`
	TotalAmount float64   `json:"total_amount"`
	CreatedAt   time.Time `json:"created_at"`
}

type ShopSale struct {
	ID            string         `json:"id"`
	ReceiptNumber string         `json:"receipt_number"`
	ShiftID       string         `json:"shift_id"`
	CashierID     string         `json:"cashier_id"`
	PaymentMethod string         `json:"payment_method"`
	TotalAmount   float64        `json:"total_amount"`
	Status        string         `json:"status"`
	Notes         string         `json:"notes,omitempty"`
	VoidedBy      *string        `json:"voided_by,omitempty"`
	VoidedAt      *time.Time     `json:"voided_at,omitempty"`
	VoidReason    string         `json:"void_reason,omitempty"`
	Items         []ShopSaleItem `json:"items,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateCategoryReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateProductReq struct {
	StationID        string   `json:"station_id"`
	CategoryID       string   `json:"category_id"`
	Name             string   `json:"name"`
	SKU              string   `json:"sku"`
	Unit             string   `json:"unit"`
	CostPrice        float64  `json:"cost_price"`
	SellingPrice     float64  `json:"selling_price"`
	TaxRate          float64  `json:"tax_rate"`
	CollectionCenter string   `json:"collection_center"` // pump|lubricant|lpg|shop; defaults to shop
	RevenueAccountID *string  `json:"revenue_account_id"`
	COGSAccountID    *string  `json:"cogs_account_id"`
	StockQty         float64  `json:"stock_qty"`
	ReorderLevel     float64  `json:"reorder_level"`
}

type UpdateProductReq struct {
	CategoryID       *string  `json:"category_id"`
	Name             *string  `json:"name"`
	SKU              *string  `json:"sku"`
	Unit             *string  `json:"unit"`
	CostPrice        *float64 `json:"cost_price"`
	SellingPrice     *float64 `json:"selling_price"`
	TaxRate          *float64 `json:"tax_rate"`
	CollectionCenter *string  `json:"collection_center"`
	RevenueAccountID *string  `json:"revenue_account_id"`
	COGSAccountID    *string  `json:"cogs_account_id"`
	StockQty         *float64 `json:"stock_qty"`
	ReorderLevel     *float64 `json:"reorder_level"`
	IsActive         *bool    `json:"is_active"`
}

type SaleItemReq struct {
	ProductID string  `json:"product_id"`
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

type CreateShopSaleReq struct {
	ShiftID       string        `json:"shift_id"`
	PaymentMethod string        `json:"payment_method"`
	Notes         string        `json:"notes"`
	Items         []SaleItemReq `json:"items"`
}

type VoidShopSaleReq struct {
	Reason string `json:"reason"`
}
