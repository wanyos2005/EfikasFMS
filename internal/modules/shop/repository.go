package shop

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Product Categories ───────────────────────────────────────────────────────

func (r *Repository) ListCategories(ctx context.Context, tenant string) ([]ProductCategory, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx,
		`SELECT id, name, COALESCE(description,''), is_active, created_at, updated_at
		 FROM product_categories WHERE is_active ORDER BY name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ProductCategory
	for rows.Next() {
		var c ProductCategory
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// ─── Products ─────────────────────────────────────────────────────────────────

const productCols = `
	p.id, p.station_id, p.category_id, COALESCE(pc.name,''),
	p.name, COALESCE(p.sku,''), p.unit,
	p.cost_price, p.selling_price, p.tax_rate, p.collection_center,
	p.revenue_account_id, COALESCE(ra.name,''),
	p.cogs_account_id,    COALESCE(ca.name,''),
	p.stock_qty, p.reorder_level,
	p.is_active, p.created_by, p.created_at, p.updated_at
`

const productJoins = `
	LEFT JOIN product_categories pc ON pc.id = p.category_id
	LEFT JOIN chart_of_accounts ra ON ra.id = p.revenue_account_id
	LEFT JOIN chart_of_accounts ca ON ca.id = p.cogs_account_id
`

func scanProduct(row interface{ Scan(...any) error }) (*Product, error) {
	var p Product
	err := row.Scan(
		&p.ID, &p.StationID, &p.CategoryID, &p.CategoryName,
		&p.Name, &p.SKU, &p.Unit,
		&p.CostPrice, &p.SellingPrice, &p.TaxRate, &p.CollectionCenter,
		&p.RevenueAccountID, &p.RevenueAccount,
		&p.COGSAccountID, &p.COGSAccount,
		&p.StockQty, &p.ReorderLevel,
		&p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) ListProducts(ctx context.Context, tenant, stationID, categoryID string, activeOnly bool) ([]Product, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	where := []string{"1=1"}
	args := []any{}
	n := 1

	if stationID != "" {
		where = append(where, fmt.Sprintf("p.station_id = $%d", n))
		args = append(args, stationID)
		n++
	}
	if categoryID != "" {
		where = append(where, fmt.Sprintf("p.category_id = $%d", n))
		args = append(args, categoryID)
		n++
	}
	if activeOnly {
		where = append(where, "p.is_active")
	}

	q := `SELECT ` + productCols + `
		FROM products p` + productJoins + `
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY pc.name, p.name`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *p)
	}
	return list, rows.Err()
}

func (r *Repository) GetProduct(ctx context.Context, tenant, id string) (*Product, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	p, err := scanProduct(conn.QueryRow(ctx,
		`SELECT `+productCols+` FROM products p`+productJoins+`WHERE p.id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (r *Repository) CreateProduct(ctx context.Context, tenant, createdBy string, req CreateProductReq) (*Product, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	unit := req.Unit
	if unit == "" {
		unit = "piece"
	}

	center := req.CollectionCenter
	if center == "" {
		center = "shop"
	}

	p, err := scanProduct(conn.QueryRow(ctx, `
		WITH ins AS (
			INSERT INTO products
				(station_id, category_id, name, sku, unit,
				 cost_price, selling_price, tax_rate, collection_center,
				 revenue_account_id, cogs_account_id,
				 stock_qty, reorder_level, created_by)
			VALUES ($1,$2,$3,NULLIF($4,''),$5,$6,$7,$8,$9,NULLIF($10::text,'')::uuid,NULLIF($11::text,'')::uuid,$12,$13,$14)
			RETURNING *
		)
		SELECT `+productCols+` FROM ins p`+productJoins,
		req.StationID, req.CategoryID, req.Name, req.SKU, unit,
		req.CostPrice, req.SellingPrice, req.TaxRate, center,
		req.RevenueAccountID, req.COGSAccountID,
		req.StockQty, req.ReorderLevel, createdBy,
	))
	if err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}
	return p, nil
}

func (r *Repository) UpdateProduct(ctx context.Context, tenant, id string, req UpdateProductReq) (*Product, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	sets := []string{"updated_at = NOW()"}
	args := []any{}
	n := 1

	if req.CategoryID != nil {
		sets = append(sets, fmt.Sprintf("category_id = $%d", n)); args = append(args, *req.CategoryID); n++
	}
	if req.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", n)); args = append(args, *req.Name); n++
	}
	if req.SKU != nil {
		sets = append(sets, fmt.Sprintf("sku = NULLIF($%d,'')", n)); args = append(args, *req.SKU); n++
	}
	if req.Unit != nil {
		sets = append(sets, fmt.Sprintf("unit = $%d", n)); args = append(args, *req.Unit); n++
	}
	if req.CostPrice != nil {
		sets = append(sets, fmt.Sprintf("cost_price = $%d", n)); args = append(args, *req.CostPrice); n++
	}
	if req.SellingPrice != nil {
		sets = append(sets, fmt.Sprintf("selling_price = $%d", n)); args = append(args, *req.SellingPrice); n++
	}
	if req.TaxRate != nil {
		sets = append(sets, fmt.Sprintf("tax_rate = $%d", n)); args = append(args, *req.TaxRate); n++
	}
	if req.CollectionCenter != nil {
		sets = append(sets, fmt.Sprintf("collection_center = $%d", n)); args = append(args, *req.CollectionCenter); n++
	}
	if req.RevenueAccountID != nil {
		sets = append(sets, fmt.Sprintf("revenue_account_id = NULLIF($%d,'')::uuid", n)); args = append(args, *req.RevenueAccountID); n++
	}
	if req.COGSAccountID != nil {
		sets = append(sets, fmt.Sprintf("cogs_account_id = NULLIF($%d,'')::uuid", n)); args = append(args, *req.COGSAccountID); n++
	}
	if req.StockQty != nil {
		sets = append(sets, fmt.Sprintf("stock_qty = $%d", n)); args = append(args, *req.StockQty); n++
	}
	if req.ReorderLevel != nil {
		sets = append(sets, fmt.Sprintf("reorder_level = $%d", n)); args = append(args, *req.ReorderLevel); n++
	}
	if req.IsActive != nil {
		sets = append(sets, fmt.Sprintf("is_active = $%d", n)); args = append(args, *req.IsActive); n++
	}

	args = append(args, id)

	p, err := scanProduct(conn.QueryRow(ctx,
		`WITH upd AS (
			UPDATE products SET `+strings.Join(sets, ", ")+`
			WHERE id = $`+fmt.Sprintf("%d", n)+`
			RETURNING *
		)
		SELECT `+productCols+` FROM upd p`+productJoins,
		args...,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	return p, nil
}

// ─── Shop Sales ───────────────────────────────────────────────────────────────

func (r *Repository) CreateShopSale(ctx context.Context, tenant, cashierID string, req CreateShopSaleReq) (*ShopSale, error) {
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("at least one item is required")
	}

	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Start transaction
	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Generate shop receipt number
	var receiptNum string
	if err := tx.QueryRow(ctx, `SELECT 'SHP-' || LPAD(nextval('shop_receipt_seq')::TEXT, 6, '0')`).Scan(&receiptNum); err != nil {
		return nil, fmt.Errorf("generate receipt: %w", err)
	}

	// Calculate total and validate stock
	var total float64
	for _, item := range req.Items {
		total += item.Quantity * item.UnitPrice

		// Decrement stock atomically
		tag, err := tx.Exec(ctx,
			`UPDATE products SET stock_qty = stock_qty - $1, updated_at = NOW()
			 WHERE id = $2 AND stock_qty >= $1`,
			item.Quantity, item.ProductID,
		)
		if err != nil {
			return nil, fmt.Errorf("update stock for product %s: %w", item.ProductID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient stock for product %s", item.ProductID)
		}
	}

	pm := req.PaymentMethod
	if pm == "" {
		pm = "cash"
	}

	// Insert sale header
	var sale ShopSale
	if err := tx.QueryRow(ctx, `
		INSERT INTO shop_sales
			(receipt_number, shift_id, cashier_id, payment_method, total_amount, notes)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,''))
		RETURNING id, receipt_number, shift_id, cashier_id, payment_method,
		          total_amount, status, COALESCE(notes,''),
		          voided_by, voided_at, COALESCE(void_reason,''),
		          created_at, updated_at`,
		receiptNum, req.ShiftID, cashierID, pm, total, req.Notes,
	).Scan(
		&sale.ID, &sale.ReceiptNumber, &sale.ShiftID, &sale.CashierID, &sale.PaymentMethod,
		&sale.TotalAmount, &sale.Status, &sale.Notes,
		&sale.VoidedBy, &sale.VoidedAt, &sale.VoidReason,
		&sale.CreatedAt, &sale.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("insert shop sale: %w", err)
	}

	// Insert line items
	for _, item := range req.Items {
		lineTotal := item.Quantity * item.UnitPrice
		var si ShopSaleItem
		if err := tx.QueryRow(ctx, `
			WITH ins AS (
				INSERT INTO shop_sale_items (sale_id, product_id, quantity, unit_price, total_amount)
				VALUES ($1,$2,$3,$4,$5)
				RETURNING *
			)
			SELECT ins.id, ins.sale_id, ins.product_id, COALESCE(p.name,''),
			       ins.quantity, ins.unit_price, ins.total_amount, ins.created_at
			FROM ins
			LEFT JOIN products p ON p.id = ins.product_id`,
			sale.ID, item.ProductID, item.Quantity, item.UnitPrice, lineTotal,
		).Scan(
			&si.ID, &si.SaleID, &si.ProductID, &si.ProductName,
			&si.Quantity, &si.UnitPrice, &si.TotalAmount, &si.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("insert sale item: %w", err)
		}
		sale.Items = append(sale.Items, si)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit shop sale: %w", err)
	}
	return &sale, nil
}

func (r *Repository) ListShopSales(ctx context.Context, tenant, shiftID string) ([]ShopSale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, receipt_number, shift_id, cashier_id, payment_method,
		       total_amount, status, COALESCE(notes,''),
		       voided_by, voided_at, COALESCE(void_reason,''),
		       created_at, updated_at
		FROM shop_sales
		WHERE shift_id = $1
		ORDER BY created_at`, shiftID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ShopSale
	for rows.Next() {
		var s ShopSale
		if err := rows.Scan(
			&s.ID, &s.ReceiptNumber, &s.ShiftID, &s.CashierID, &s.PaymentMethod,
			&s.TotalAmount, &s.Status, &s.Notes,
			&s.VoidedBy, &s.VoidedAt, &s.VoidReason,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Load items for each sale
	for i := range list {
		items, err := r.listSaleItems(ctx, conn, list[i].ID)
		if err != nil {
			return nil, err
		}
		list[i].Items = items
	}
	return list, nil
}

func (r *Repository) GetShopSale(ctx context.Context, tenant, id string) (*ShopSale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var s ShopSale
	err = conn.QueryRow(ctx, `
		SELECT id, receipt_number, shift_id, cashier_id, payment_method,
		       total_amount, status, COALESCE(notes,''),
		       voided_by, voided_at, COALESCE(void_reason,''),
		       created_at, updated_at
		FROM shop_sales WHERE id = $1`, id,
	).Scan(
		&s.ID, &s.ReceiptNumber, &s.ShiftID, &s.CashierID, &s.PaymentMethod,
		&s.TotalAmount, &s.Status, &s.Notes,
		&s.VoidedBy, &s.VoidedAt, &s.VoidReason,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	items, err := r.listSaleItems(ctx, conn, s.ID)
	if err != nil {
		return nil, err
	}
	s.Items = items
	return &s, nil
}

func (r *Repository) VoidShopSale(ctx context.Context, tenant, id, voidedByID string, req VoidShopSaleReq) (*ShopSale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var s ShopSale
	err = tx.QueryRow(ctx, `
		UPDATE shop_sales SET
			status      = 'void',
			voided_by   = $2,
			voided_at   = NOW(),
			void_reason = NULLIF($3,''),
			updated_at  = NOW()
		WHERE id = $1 AND status = 'completed'
		RETURNING id, receipt_number, shift_id, cashier_id, payment_method,
		          total_amount, status, COALESCE(notes,''),
		          voided_by, voided_at, COALESCE(void_reason,''),
		          created_at, updated_at`,
		id, voidedByID, req.Reason,
	).Scan(
		&s.ID, &s.ReceiptNumber, &s.ShiftID, &s.CashierID, &s.PaymentMethod,
		&s.TotalAmount, &s.Status, &s.Notes,
		&s.VoidedBy, &s.VoidedAt, &s.VoidReason,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("void shop sale: %w", err)
	}

	// Restore stock for each item
	items, err := r.listSaleItems(ctx, tx, s.ID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if _, err := tx.Exec(ctx,
			`UPDATE products SET stock_qty = stock_qty + $1, updated_at = NOW() WHERE id = $2`,
			item.Quantity, item.ProductID,
		); err != nil {
			return nil, fmt.Errorf("restore stock: %w", err)
		}
	}
	s.Items = items

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit void: %w", err)
	}
	return &s, nil
}

// listSaleItems works with both *pgxpool.Conn and pgx.Tx via the common interface
func (r *Repository) listSaleItems(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, saleID string) ([]ShopSaleItem, error) {
	rows, err := q.Query(ctx, `
		SELECT si.id, si.sale_id, si.product_id, COALESCE(p.name,''),
		       si.quantity, si.unit_price, si.total_amount, si.created_at
		FROM shop_sale_items si
		LEFT JOIN products p ON p.id = si.product_id
		WHERE si.sale_id = $1
		ORDER BY si.created_at`, saleID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ShopSaleItem
	for rows.Next() {
		var si ShopSaleItem
		if err := rows.Scan(
			&si.ID, &si.SaleID, &si.ProductID, &si.ProductName,
			&si.Quantity, &si.UnitPrice, &si.TotalAmount, &si.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, si)
	}
	return items, rows.Err()
}
