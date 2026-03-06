-- Tenant schema: Point-of-Sale transactions.
-- Depends on 001_core.sql, 002_users.sql, 003_shifts.sql, 005_pricing.sql.

-- ─── Sales transactions ───────────────────────────────────────────────────────
-- Each row is one fuel dispensing event at a nozzle.
-- payment_method: cash | mpesa | card | credit
-- status:         completed | void
CREATE TABLE IF NOT EXISTS sales (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    receipt_number TEXT          NOT NULL,
    shift_id       UUID          NOT NULL REFERENCES shifts(id),
    nozzle_id      UUID          NOT NULL REFERENCES nozzles(id),
    cashier_id     UUID          NOT NULL REFERENCES users(id),
    fuel_product   TEXT          NOT NULL CHECK (fuel_product IN ('PMS', 'AGO', 'DPK')),
    quantity_litres NUMERIC(10,3) NOT NULL CHECK (quantity_litres > 0),
    unit_price     NUMERIC(10,4) NOT NULL CHECK (unit_price > 0),
    total_amount   NUMERIC(12,2) GENERATED ALWAYS AS (quantity_litres * unit_price) STORED,
    payment_method TEXT          NOT NULL DEFAULT 'cash'
                                 CHECK (payment_method IN ('cash', 'mpesa', 'card', 'credit')),
    status         TEXT          NOT NULL DEFAULT 'completed'
                                 CHECK (status IN ('completed', 'void')),
    voided_by      UUID          REFERENCES users(id),
    voided_at      TIMESTAMPTZ,
    void_reason    TEXT,
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sales_shift          ON sales(shift_id);
CREATE INDEX IF NOT EXISTS idx_sales_nozzle         ON sales(nozzle_id);
CREATE INDEX IF NOT EXISTS idx_sales_cashier        ON sales(cashier_id);
CREATE INDEX IF NOT EXISTS idx_sales_receipt        ON sales(receipt_number);
CREATE INDEX IF NOT EXISTS idx_sales_status         ON sales(status);
CREATE INDEX IF NOT EXISTS idx_sales_created        ON sales(created_at DESC);

-- ─── Drive-off log ────────────────────────────────────────────────────────────
-- Records instances where a vehicle was fuelled but drove off without paying.
CREATE TABLE IF NOT EXISTS drive_offs (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    shift_id        UUID          NOT NULL REFERENCES shifts(id),
    nozzle_id       UUID          NOT NULL REFERENCES nozzles(id),
    cashier_id      UUID          NOT NULL REFERENCES users(id),
    fuel_product    TEXT          NOT NULL CHECK (fuel_product IN ('PMS', 'AGO', 'DPK')),
    quantity_litres NUMERIC(10,3) NOT NULL CHECK (quantity_litres > 0),
    unit_price      NUMERIC(10,4) NOT NULL CHECK (unit_price > 0),
    estimated_amount NUMERIC(12,2) GENERATED ALWAYS AS (quantity_litres * unit_price) STORED,
    vehicle_reg     TEXT,
    description     TEXT,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_driveoffs_shift   ON drive_offs(shift_id);
CREATE INDEX IF NOT EXISTS idx_driveoffs_created ON drive_offs(created_at DESC);

-- ─── Receipt number sequence ──────────────────────────────────────────────────
-- One sequence per station, resets can be done manually if needed.
CREATE SEQUENCE IF NOT EXISTS receipt_seq START 1;
