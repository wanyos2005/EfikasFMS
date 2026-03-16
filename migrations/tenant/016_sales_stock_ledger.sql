-- ─── Phase 3.3 & 4: Non-Fuel Product Catalog, Inventory Ledger & Shop POS ────
-- Covers: product categories, unified products, purchase receipts,
--         inventory_ledger (FIFO batches + full audit log), shop POS sales.
--
-- inventory_ledger replaces both purchases_lines and stock_movements:
--   movement_type = 'delivery' rows are FIFO batches; remaining_qty decrements
--   as stock is consumed oldest-first. All other movement types (sale,
--   adjustment, writeoff, etc.) leave the delivery-specific columns NULL.
--
-- quantity field: positive = stock in, negative = stock out.
-- running_qty: snapshot of total stock on hand after each movement (fast reporting).
-- Fuel operational data (tanks, dips, meter readings) stays in dedicated tables.

-- ─── Product categories ───────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS product_categories (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL UNIQUE,
    description TEXT,
    is_active   BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO product_categories (name, description) VALUES
    ('Lubricants',  'Engine oils, gear oils, greases'),
    ('LPG',         'Liquefied petroleum gas cylinders and accessories'),
    ('Accessories', 'Car accessories and tools'),
    ('Spares',      'Vehicle spare parts'),
    ('Other',       'Miscellaneous shop items'),
    ('Fuel',        'Diesel, Petrol and Kerosine')
ON CONFLICT (name) DO NOTHING;

-- ─── Products (unified catalog — fuel and non-fuel) ───────────────────────────
-- Fuel is a category here for catalog/FIFO purposes; operational fuel data stays
-- in tanks, dips and meter-reading tables.
CREATE TABLE IF NOT EXISTS products (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id    UUID          NOT NULL REFERENCES stations(id) ON DELETE CASCADE,
    category_id   UUID          NOT NULL REFERENCES product_categories(id),
    sku           TEXT,
    name          TEXT          NOT NULL,
    description   TEXT          NOT NULL DEFAULT '',
    unit               TEXT          NOT NULL DEFAULT 'piece'
                                     CHECK (unit IN ('piece','litre','kg','pack','cylinder')),
    selling_price      NUMERIC(12,2) NOT NULL DEFAULT 0,
    tax_rate           NUMERIC(5,2)  NOT NULL DEFAULT 0
                                     CHECK (tax_rate IN (0, 8, 16)),   -- VAT %: 0, 8, 16
    collection_center  TEXT          NOT NULL DEFAULT 'shop'
                                     CHECK (collection_center IN ('pump','shop','lubricant','lpg')),
    revenue_account_id UUID          REFERENCES chart_of_accounts(id),
    cogs_account_id    UUID          REFERENCES chart_of_accounts(id),
    reorder_level      NUMERIC(12,3) NOT NULL DEFAULT 0,
    is_active          BOOLEAN       NOT NULL DEFAULT true,
    created_by         UUID          REFERENCES users(id),
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_station_sku
    ON products(station_id, lower(sku)) WHERE sku IS NOT NULL AND is_active;
CREATE INDEX IF NOT EXISTS idx_products_station  ON products(station_id);
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category_id);

-- ─── Purchase header (delivery document — fuel and non-fuel) ─────────────────
-- One header per delivery event; inventory_ledger rows (below) detail individual
-- product batches received under this delivery.
CREATE TABLE IF NOT EXISTS purchases_header (
    id                   UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id           UUID          NOT NULL REFERENCES stations(id),
    control_amount       NUMERIC(12,2) NOT NULL CHECK (control_amount >= 0),
    variable_charges     NUMERIC(12,2),           -- transport charge for non-fuel
    transport_charges    NUMERIC(12,2),           -- fuel product transport cost
    loan_charges         NUMERIC(12,2),
    delivery_note_number TEXT,
    invoice_number       TEXT,
    transporter_id       UUID          REFERENCES supplier_transporter(id),
    vehicle_id           UUID          REFERENCES transporter_vehicles(id),
    driver_details       JSONB,                   -- driver name and phone number
    payment_method       TEXT          NOT NULL DEFAULT 'invoice'
                                       CHECK (payment_method IN ('cash','invoice')),
    transaction_date     TIMESTAMPTZ   NOT NULL,
    received_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    supplier_id          UUID          REFERENCES supplier_transporter(id),
    attendant            UUID          REFERENCES users(id),
    created_by           UUID          REFERENCES users(id),
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_purchases_header_station  ON purchases_header(station_id);
CREATE INDEX IF NOT EXISTS idx_purchases_header_supplier ON purchases_header(supplier_id);
CREATE INDEX IF NOT EXISTS idx_purchases_header_received ON purchases_header(received_at DESC);

-- ─── Inventory ledger (append-only — FIFO batches + all stock movements) ─────
-- Single row per inventory event for every product.
--
-- ── FIFO BATCH ROWS (movement_type IN ('delivery', 'opening')) ───────────────
--   Both delivery and opening rows act as FIFO batches and MUST have:
--     received_qty  = quantity received / set as opening balance
--     remaining_qty = starts equal to received_qty; decrements as stock is sold
--     unit_cost     = cost per unit (KES) — critical for COGS calculation
--     is_exhausted  = set true when remaining_qty reaches 0
--
--   'delivery' rows: goods received from a supplier (purchase_header_id populated)
--   'opening' rows:  initial stock when a product is first set up in the system
--                    (purchase_header_id = NULL). Use this for stock on hand at
--                    go-live. Must supply unit_cost (e.g. last known landed cost).
--                    Do NOT use 'opening' for stock-takes after go-live — use
--                    'adjustment' instead.
--
-- ── OUTFLOW ROWS (movement_type IN ('sale', 'writeoff')) ─────────────────────
--   quantity is negative. Delivery-specific columns are NULL.
--   source_batch_id points to the specific delivery/opening batch row that was
--   consumed (set by consumeFIFO). Required for correct void reversals.
--
-- ── REVERSAL / CORRECTION ROWS (void_reversal, adjustment) ──────────────────
--   'void_reversal': inserted when a sale is voided (positive quantity = stock back).
--                    ALSO, the original delivery/opening batch(es) referenced via
--                    source_batch_id on the sale rows have their remaining_qty
--                    incremented back. This ensures voided stock re-enters FIFO and
--                    can be resold. Do not omit batch restoration — running_qty and
--                    FIFO batches must stay in sync.
--   'adjustment':    manual stock-take correction (±). Does NOT touch FIFO batches.
--                    Running qty is adjusted but cost basis is unaffected.
--
-- ── STOCK ON HAND ────────────────────────────────────────────────────────────
--   Current stock: SELECT running_qty FROM inventory_ledger
--                  WHERE product_id = $1 ORDER BY created_at DESC LIMIT 1
--   Available FIFO qty: SELECT SUM(remaining_qty) FROM inventory_ledger
--                       WHERE product_id = $1
--                         AND movement_type IN ('delivery','opening')
--                         AND NOT is_exhausted
--   These two values should always match. If they diverge, a void restoration
--   was not applied correctly.
--
-- ── COGS ─────────────────────────────────────────────────────────────────────
--   COGS at time of sale is captured in sale_items.unit_cost (weighted avg of
--   FIFO batches consumed). Do NOT compute COGS by looking back at ledger rows.
CREATE TABLE IF NOT EXISTS inventory_ledger (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id         UUID          NOT NULL REFERENCES products(id),
    station_id         UUID          NOT NULL REFERENCES stations(id),
    store_id           UUID,                   -- FK to stores(id) added in later migration

    movement_type      TEXT          NOT NULL
                       CHECK (movement_type IN (
                           'opening',          -- initial stock balance (FIFO batch, unit_cost required)
                           'delivery',         -- goods received from supplier (FIFO batch)
                           'sale',             -- stock consumed via POS sale (negative quantity)
                           'void_reversal',    -- voided sale restores stock (positive quantity)
                           'adjustment',       -- manual stock-take correction (± quantity)
                           'writeoff'          -- damaged / expired goods removed (negative quantity)
                       )),

    -- Net stock change for this event (positive = in, negative = out)
    quantity           NUMERIC(12,3) NOT NULL,
    -- Running stock on hand after this movement (snapshot for fast reporting)
    running_qty        NUMERIC(12,3) NOT NULL,

    -- ── FIFO batch fields (delivery AND opening rows) ─────────────────────────
    -- Null for sale, void_reversal, adjustment, writeoff rows.
    purchase_header_id UUID          REFERENCES purchases_header(id),
    received_qty       NUMERIC(12,3) CHECK (received_qty > 0),    -- actual qty in this batch
    remaining_qty      NUMERIC(12,3) CHECK (remaining_qty >= 0),  -- unconsumed qty (FIFO cursor)
    expected_qty       NUMERIC(12,3) CHECK (expected_qty > 0),    -- qty per delivery note
    variance           NUMERIC(12,3),                              -- received_qty - expected_qty
    unit_cost          NUMERIC(12,2) CHECK (unit_cost >= 0),      -- cost per unit (KES)
    discount           NUMERIC(12,2),
    vat_rate           NUMERIC(12,4),
    vat_amount         NUMERIC(12,2),
    gross_amount       NUMERIC(12,2) CHECK (gross_amount >= 0),   -- total landed cost this batch
    -- Fuel deliveries: dip-stick readings bracketing the delivery event
    dippings_before    NUMERIC(12,3),
    dippings_after     NUMERIC(12,3),
    -- Set true when remaining_qty reaches 0; excluded from FIFO consumption queries
    is_exhausted       BOOLEAN       NOT NULL DEFAULT false,

    -- ── Audit / cross-reference ───────────────────────────────────────────────
    -- source_batch_id: for 'sale' rows, the delivery/opening batch that was consumed.
    --   Set by consumeFIFO. Used by VoidReceipt to restore the exact batch.
    --   NULL for delivery, opening, adjustment, writeoff rows.
    source_batch_id    UUID          REFERENCES inventory_ledger(id),

    -- reference_id usage by movement_type:
    --   'sale'          → sale_items.id        (exact line item that consumed this stock)
    --   'void_reversal' → sale_items.id        (original sale line being reversed)
    --   'delivery'      → purchases_header.id  (delivery document)
    --   'adjustment'    → customer_transactions.id (manager-initiated correction)
    --   'writeoff'      → customer_transactions.id (writeoff approval record)
    --   'opening'       → NULL
    shift_id           UUID          REFERENCES shifts(id),
    reference_id       UUID,--foreign key to different tables
    reference_type     TEXT          CHECK (reference_type IN (
                           'sale_item',            -- sale / void_reversal rows
                           'purchase_header',       -- delivery rows
                           'customer_transaction',  -- adjustment / writeoff rows
                           'manual'                 -- catch-all for edge cases
                       )), --foreign key to different tables
    notes              TEXT,
    recorded_by        UUID          REFERENCES users(id),
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_inv_ledger_product     ON inventory_ledger(product_id);
CREATE INDEX IF NOT EXISTS idx_inv_ledger_station     ON inventory_ledger(station_id);
CREATE INDEX IF NOT EXISTS idx_inv_ledger_created     ON inventory_ledger(created_at DESC);
-- FIFO query index: oldest non-exhausted batch (delivery OR opening) first per product
CREATE INDEX IF NOT EXISTS idx_inv_ledger_fifo        ON inventory_ledger(product_id, created_at ASC)
    WHERE movement_type IN ('delivery','opening') AND NOT is_exhausted;
CREATE INDEX IF NOT EXISTS idx_inv_ledger_ref         ON inventory_ledger(reference_id)
    WHERE reference_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_inv_ledger_header      ON inventory_ledger(purchase_header_id)
    WHERE purchase_header_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_inv_ledger_source      ON inventory_ledger(source_batch_id)
    WHERE source_batch_id IS NOT NULL;

-- ─── Sale line items ──────────────────────────────────────────────────────────
-- One row per product per checkout (cash, mpesa, card, or credit).
-- Parent: customer_transactions — one tx row per checkout receipt, N sale_items per tx.
--
-- collection_centre_id + cashier_id at the item level enable accurate:
--   - per-cashier commission computation  (even within a single mixed-centre receipt)
--   - per-centre sales accountability     (forecourt vs shop vs LPG bay, etc.)
--
-- shift_id is on customer_transactions (the transaction belongs to one shift);
-- commission queries JOIN through customer_transactions to get the shift.
--
-- cogs_amount: total FIFO cost for this line item, computed by consumeFIFO as
--   SUM(batch_qty × batch.unit_cost) across all inventory_ledger sale rows for this item.
--   This is NOT weighted-average cost (WAC). It is the exact FIFO total.
--   Example: sell 80L spanning batch A (70L @ 120) and batch B (10L @ 135):
--     cogs_amount = (70 × 120) + (10 × 135) = 9,750  — true FIFO, not 80 × 121.875.
--   Per-batch detail lives in inventory_ledger (WHERE reference_id = sale_items.id).
--   P&L margin = total_amount − cogs_amount.
CREATE TABLE IF NOT EXISTS sale_items (
    id                   UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id       UUID          NOT NULL REFERENCES customer_transactions(id) ON DELETE CASCADE,
    product_id           UUID          NOT NULL REFERENCES products(id),
    -- Attribution (may differ per item when a single receipt spans multiple centres)
    collection_centre_id UUID,                   -- FK to collection_centres(id) added in p1 migration
    attendant_id           UUID          REFERENCES users(id),
    vehicle_id           UUID          REFERENCES vehicles(id),
    vehicle_registration TEXT,          --for walking customers
    -- Quantities and pricing
    quantity             NUMERIC(12,3) NOT NULL CHECK (quantity > 0),
    unit_price           NUMERIC(12,2) NOT NULL CHECK (unit_price >= 0),
    discount_amount      NUMERIC(12,2) NOT NULL DEFAULT 0,
    cogs_amount          NUMERIC(12,2),           -- exact FIFO total cost for this line (see note above)
    total_selling_price  NUMERIC(12,2) NOT NULL,  -- (unit_price * quantity) - discount_amount
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sale_items_transaction ON sale_items(transaction_id);
CREATE INDEX IF NOT EXISTS idx_sale_items_product     ON sale_items(product_id);
CREATE INDEX IF NOT EXISTS idx_sale_items_cashier     ON sale_items(cashier_id)
    WHERE cashier_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_sale_items_centre      ON sale_items(collection_centre_id)
    WHERE collection_centre_id IS NOT NULL;

-- Sequence for shop / sale receipt numbers (separate from fuel receipt_seq)
CREATE SEQUENCE IF NOT EXISTS shop_receipt_seq START 1;



CREATE TABLE product_selling_prices (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id    UUID          NOT NULL REFERENCES products(id),
    selling_price NUMERIC(12,2) NOT NULL CHECK (selling_price >= 0),
    vat_rate    NUMERIC(12,2) NOT NULL CHECK (vat_rate >= 0),
    effective_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    set_by        UUID          NOT NULL REFERENCES users(id),
    approved_by   UUID          REFERENCES users(id),
    is_active        BOOLEAN          NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- At most one active price per product (mirrors fuel_prices intent)
CREATE UNIQUE INDEX idx_product_selling_prices_active
    ON product_selling_prices(product_id) WHERE is_active = TRUE;

CREATE INDEX idx_product_selling_prices_product    ON product_selling_prices(product_id);
CREATE INDEX idx_product_selling_prices_effective  ON product_selling_prices(effective_at DESC);