-- ─── Phase 3.3: Non-Fuel Product Catalog & Shop Sales ────────────────────────

-- Product categories (lubricants, LPG, accessories, spares, etc.)
CREATE TABLE IF NOT EXISTS product_categories (
    id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT    NOT NULL UNIQUE,
    description TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed default categories
INSERT INTO product_categories (name, description) VALUES
    ('Lubricants',   'Engine oils, gear oils, greases'),
    ('LPG',          'Liquefied petroleum gas cylinders and accessories'),
    ('Accessories',  'Car accessories and tools'),
    ('Spares',       'Vehicle spare parts'),
    ('Other',        'Miscellaneous shop items')
ON CONFLICT (name) DO NOTHING;

-- Non-fuel products per station
CREATE TABLE IF NOT EXISTS products (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id    UUID        NOT NULL REFERENCES stations(id) ON DELETE CASCADE,
    category_id   UUID        NOT NULL REFERENCES product_categories(id),
    name          TEXT        NOT NULL,
    sku           TEXT,
    unit          TEXT        NOT NULL DEFAULT 'piece'
                              CHECK (unit IN ('piece','litre','kg','pack','cylinder')),
    cost_price    NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (cost_price >= 0),
    selling_price NUMERIC(12,2) NOT NULL             CHECK (selling_price >= 0),
    stock_qty     NUMERIC(12,3) NOT NULL DEFAULT 0,
    reorder_level NUMERIC(12,3) NOT NULL DEFAULT 0,
    is_active     BOOLEAN     NOT NULL DEFAULT true,
    created_by    UUID        REFERENCES users(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_station_sku
    ON products(station_id, lower(sku)) WHERE sku IS NOT NULL AND is_active;

CREATE INDEX IF NOT EXISTS idx_products_station ON products(station_id);
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category_id);

-- Shop sale header (one per checkout, supports multiple items)
CREATE TABLE IF NOT EXISTS shop_sales (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    receipt_number TEXT        NOT NULL UNIQUE,
    shift_id       UUID        NOT NULL REFERENCES shifts(id),
    cashier_id     UUID        NOT NULL REFERENCES users(id),
    payment_method TEXT        NOT NULL
                               CHECK (payment_method IN ('cash','mpesa','card','credit')),
    total_amount   NUMERIC(12,2) NOT NULL,
    status         TEXT        NOT NULL DEFAULT 'completed'
                               CHECK (status IN ('completed','void')),
    notes          TEXT,
    voided_by      UUID        REFERENCES users(id),
    voided_at      TIMESTAMPTZ,
    void_reason    TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shop_sales_shift   ON shop_sales(shift_id);
CREATE INDEX IF NOT EXISTS idx_shop_sales_cashier ON shop_sales(cashier_id);
CREATE INDEX IF NOT EXISTS idx_shop_sales_status  ON shop_sales(status);
CREATE INDEX IF NOT EXISTS idx_shop_sales_created ON shop_sales(created_at);

-- Shop sale line items
CREATE TABLE IF NOT EXISTS shop_sale_items (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    sale_id      UUID        NOT NULL REFERENCES shop_sales(id) ON DELETE CASCADE,
    product_id   UUID        NOT NULL REFERENCES products(id),
    quantity     NUMERIC(12,3) NOT NULL CHECK (quantity > 0),
    unit_price   NUMERIC(12,2) NOT NULL CHECK (unit_price >= 0),
    total_amount NUMERIC(12,2) NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shop_sale_items_sale    ON shop_sale_items(sale_id);
CREATE INDEX IF NOT EXISTS idx_shop_sale_items_product ON shop_sale_items(product_id);

-- Sequence for shop receipt numbers (separate from fuel receipt_seq)
CREATE SEQUENCE IF NOT EXISTS shop_receipt_seq START 1;
