package catalog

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

// ─── Product categories ───────────────────────────────────────────────────────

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

func (r *Repository) CreateCategory(ctx context.Context, tenant string, req CreateCategoryReq) (*ProductCategory, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var c ProductCategory
	err = conn.QueryRow(ctx,
		`INSERT INTO product_categories (name, description)
		 VALUES ($1, NULLIF($2,''))
		 RETURNING id, name, COALESCE(description,''), is_active, created_at, updated_at`,
		req.Name, req.Description,
	).Scan(&c.ID, &c.Name, &c.Description, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}
	return &c, nil
}

// ─── Products ─────────────────────────────────────────────────────────────────

const productCols = `
	p.id, p.station_id, p.category_id, COALESCE(pc.name,''),
	p.name, COALESCE(p.sku,''), p.unit,
	p.selling_price, p.tax_rate, p.collection_center,
	p.revenue_account_id, COALESCE(ra.name,''),
	p.cogs_account_id,    COALESCE(ca.name,''),
	p.reorder_level,
	p.is_active, p.created_by, p.created_at, p.updated_at
`

const productJoins = `
	LEFT JOIN product_categories pc ON pc.id = p.category_id
	LEFT JOIN chart_of_accounts ra  ON ra.id = p.revenue_account_id
	LEFT JOIN chart_of_accounts ca  ON ca.id = p.cogs_account_id
`

func scanProduct(row interface{ Scan(...any) error }) (*Product, error) {
	var p Product
	err := row.Scan(
		&p.ID, &p.StationID, &p.CategoryID, &p.CategoryName,
		&p.Name, &p.SKU, &p.Unit,
		&p.SellingPrice, &p.TaxRate, &p.CollectionCenter,
		&p.RevenueAccountID, &p.RevenueAccount,
		&p.COGSAccountID, &p.COGSAccount,
		&p.ReorderLevel,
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

	q := `SELECT ` + productCols + ` FROM products p` + productJoins +
		` WHERE ` + strings.Join(where, " AND ") + ` ORDER BY pc.name, p.name`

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
				 selling_price, tax_rate, collection_center,
				 revenue_account_id, cogs_account_id, reorder_level, created_by)
			VALUES ($1,$2,$3,NULLIF($4,''),$5,$6,$7,$8,
			        NULLIF($9::text,'')::uuid, NULLIF($10::text,'')::uuid, $11,$12)
			RETURNING *
		)
		SELECT `+productCols+` FROM ins p`+productJoins,
		req.StationID, req.CategoryID, req.Name, req.SKU, unit,
		req.SellingPrice, req.TaxRate, center,
		req.RevenueAccountID, req.COGSAccountID, req.ReorderLevel, createdBy,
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
			WHERE id = $`+fmt.Sprintf("%d", n)+` RETURNING *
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
