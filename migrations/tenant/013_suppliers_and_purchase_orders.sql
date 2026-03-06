-- Module 2.6 — Supplier & Purchase Order Management
-- Migration: 013_suppliers_and_purchase_orders.sql

-- Supplier master (org-wide; one record per real-world supplier company)
CREATE TABLE IF NOT EXISTS suppliers (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL,
    email       TEXT,
    phone       TEXT,
    address     TEXT,
    tax_id      TEXT,
    is_active   BOOLEAN     NOT NULL DEFAULT true,
    created_by  UUID        NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_suppliers_name ON suppliers(name);

-- Purchase orders (one per station per order)
CREATE TABLE IF NOT EXISTS purchase_orders (
    id                     UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id             UUID          NOT NULL REFERENCES stations(id),
    supplier_id            UUID          NOT NULL REFERENCES suppliers(id),
    po_number              TEXT          NOT NULL UNIQUE,
    po_date                TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    expected_delivery_date TIMESTAMPTZ,
    total_amount           NUMERIC(12,2) NOT NULL DEFAULT 0,
    status                 TEXT          NOT NULL DEFAULT 'draft'
                                         CHECK (status IN (
                                             'draft','submitted','approved','rejected',
                                             'partially_delivered','fully_delivered','cancelled'
                                         )),
    submitted_by           UUID          REFERENCES users(id),
    submitted_at           TIMESTAMPTZ,
    approved_by            UUID          REFERENCES users(id),
    approved_at            TIMESTAMPTZ,
    review_notes           TEXT,
    created_by             UUID          NOT NULL REFERENCES users(id),
    created_at             TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_po_station   ON purchase_orders(station_id);
CREATE INDEX IF NOT EXISTS idx_po_supplier  ON purchase_orders(supplier_id);
CREATE INDEX IF NOT EXISTS idx_po_status    ON purchase_orders(status);

-- PO line items (one row per tank/product per PO)
CREATE TABLE IF NOT EXISTS po_line_items (
    id               UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    po_id            UUID          NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    tank_id          UUID          NOT NULL REFERENCES tanks(id),
    fuel_product     TEXT          NOT NULL CHECK (fuel_product IN ('PMS','AGO','DPK')),
    quantity_litres  NUMERIC(12,3) NOT NULL CHECK (quantity_litres > 0),
    unit_price       NUMERIC(10,4) NOT NULL DEFAULT 0,
    total_price      NUMERIC(12,2) GENERATED ALWAYS AS (quantity_litres * unit_price) STORED,
    received_litres  NUMERIC(12,3) NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_po_items_po   ON po_line_items(po_id);
CREATE INDEX IF NOT EXISTS idx_po_items_tank ON po_line_items(tank_id);

-- Supplier invoices (manual; linked to supplier, optionally to a PO)
CREATE TABLE IF NOT EXISTS supplier_invoices (
    id                UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    supplier_id       UUID          NOT NULL REFERENCES suppliers(id),
    purchase_order_id UUID          REFERENCES purchase_orders(id),
    invoice_number    TEXT          NOT NULL UNIQUE,
    invoice_date      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    due_date          TIMESTAMPTZ   NOT NULL,
    total_amount      NUMERIC(12,2) NOT NULL DEFAULT 0,
    paid_amount       NUMERIC(12,2) NOT NULL DEFAULT 0,
    balance_due       NUMERIC(12,2) GENERATED ALWAYS AS (total_amount - paid_amount) STORED,
    status            TEXT          NOT NULL DEFAULT 'unpaid'
                                    CHECK (status IN ('unpaid','partial','paid','overdue')),
    notes             TEXT,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_supplier_inv_supplier ON supplier_invoices(supplier_id);
CREATE INDEX IF NOT EXISTS idx_supplier_inv_status   ON supplier_invoices(status);

-- Supplier payments
CREATE TABLE IF NOT EXISTS supplier_payments (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id     UUID          NOT NULL REFERENCES supplier_invoices(id),
    amount         NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    payment_method TEXT          NOT NULL DEFAULT 'bank_transfer'
                                 CHECK (payment_method IN ('cash','mpesa','bank_transfer','cheque')),
    reference      TEXT,
    recorded_by    UUID          NOT NULL REFERENCES users(id),
    paid_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_supplier_payments_invoice ON supplier_payments(invoice_id);

-- Extend deliveries for PO linking
ALTER TABLE deliveries ADD COLUMN IF NOT EXISTS purchase_order_id  UUID REFERENCES purchase_orders(id);
ALTER TABLE deliveries ADD COLUMN IF NOT EXISTS po_matching_status TEXT DEFAULT 'unmatched'
    CHECK (po_matching_status IN ('matched','unmatched','variance'));
ALTER TABLE deliveries ADD COLUMN IF NOT EXISTS po_variance_litres NUMERIC(12,3);
CREATE INDEX IF NOT EXISTS idx_deliveries_po ON deliveries(purchase_order_id)
    WHERE purchase_order_id IS NOT NULL;
