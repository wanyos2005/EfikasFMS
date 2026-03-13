-- ─── Module 2.1: Customer Accounts & Credit Management ───────────────────────
-- Covers: customer categories, customer master, vehicles, unified sales &
--         credit ledger (customer_transactions), payments.
-- Design: append-only ledger — running_balance snapshot on every row;
--         reversals add new rows, never update/delete historical rows.
-- Line-item detail → sale_items table (016_sales_stock_ledger.sql).

-- ─── Customer categories ──────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS customer_categories (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL UNIQUE,
    description TEXT,
    is_active   BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ─── Customer accounts ────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS customers (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT          NOT NULL,
    category_id    UUID          NOT NULL REFERENCES customer_categories(id),
    station_id     UUID          NOT NULL REFERENCES stations(id),
    contact_person TEXT,
    contact_phone  TEXT,
    contact_email  TEXT,
    credit_limit   NUMERIC(12,2) NOT NULL DEFAULT 0,   -- 0 = no credit
    billing_cycle  TEXT          NOT NULL DEFAULT 'monthly'
                                 CHECK (billing_cycle IN ('weekly','monthly','bimonthly')),
    is_suspended   BOOLEAN       NOT NULL DEFAULT false,
    status         TEXT          NOT NULL DEFAULT 'Active'
                                 CHECK (status IN ('Active','Limit reached','Suspended','Under Review')),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customers_station  ON customers(station_id);
CREATE INDEX IF NOT EXISTS idx_customers_category ON customers(category_id);

-- ─── Customer vehicles ────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS customer_vehicles (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id        UUID          NOT NULL REFERENCES customers(id),
    registration       TEXT          NOT NULL,
    make               TEXT,
    model              TEXT,
    fuel_type          TEXT          NOT NULL DEFAULT 'any'
                                     CHECK (fuel_type IN ('PMS','AGO','DPK','any')),
    driver_name        TEXT,
    auth_code          TEXT,         -- virtual code used at pump; auto-generated if blank
    tx_limit_litres    NUMERIC(10,3),
    daily_limit_litres NUMERIC(10,3),
    is_active          BOOLEAN       NOT NULL DEFAULT true,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customer_vehicles_customer ON customer_vehicles(customer_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_customer_vehicles_auth
    ON customer_vehicles(auth_code) WHERE auth_code IS NOT NULL;

-- ─── Customer transactions (unified sales & credit ledger) ───────────────────
-- Single source of truth for ALL sales (cash, mpesa, card, credit) and all
-- credit account events (charges, payments, reversals, adjustments).
-- customer_id is NULL for anonymous/walk-in cash sales.
-- For non-credit sales: running_balance = 0, available_limit = 0 (no account).
-- For credit sales: running_balance and available_limit are live snapshots.
-- Never update or delete historical rows — append reversals instead.
-- Line item detail → sale_items table (016_sales_stock_ledger.sql), FK to this id.
CREATE TABLE IF NOT EXISTS customer_transactions (
    id               UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id      UUID          REFERENCES customers(id),        -- NULL = walk-in/cash
    vehicle_id       UUID          REFERENCES customer_vehicles(id),
    shift_id         UUID          REFERENCES shifts(id),
    cashier_id       UUID          REFERENCES users(id), --served by

    entry_type       TEXT          NOT NULL
                     CHECK (entry_type IN (
                         'opening_balance', -- initial running balance
                         'sale',            -- sale (cash or credit)
                         'charge',          -- miscellaneous debit
                         'payment',         -- payment credits the account
                         'reversal',        -- voided sale reverses a charge
                         'adjustment',      -- manual correction by manager
                         'writeoff'         -- bad debt written off
                     )),
    transaction_type TEXT          NOT NULL DEFAULT 'Debit'
                     CHECK (transaction_type IN ('Debit','Credit')),
    payment_method   TEXT          NOT NULL DEFAULT 'cash'
                     CHECK (payment_method IN ('cash','mpesa','card','credit','invoice')),

    -- Transaction totals (line-item detail lives in sale_items — 016_shop_products.sql)
    total_selling_price NUMERIC(12,2),                        -- total revenue for this entry
    total_cost_price    NUMERIC(12,2),                        -- total COGS (for margin reporting)
    discount_amount     NUMERIC(12,2) NOT NULL DEFAULT 0,     -- overall transaction discount

    -- Balance snapshots after this entry (0 for non-credit sales)
    running_balance  NUMERIC(12,2) NOT NULL DEFAULT 0,
    available_limit  NUMERIC(12,2) NOT NULL DEFAULT 0,

    -- Checkout / void status
    status           TEXT          NOT NULL DEFAULT 'completed'
                     CHECK (status IN ('completed','void')),
    void_reason      TEXT,

    -- References & audit
    receipt_number   TEXT,
    lpo_number       TEXT,
    pump_id          UUID          REFERENCES pumps(id),
    centre_id        UUID,         -- FK to centres(id) added later (p1_collection_centres migration)
    reference_id     UUID,         -- reversal source, payment_id, etc.
    reference_type   TEXT,         -- 'reversal' | 'payment' | 'void'
    notes            TEXT,
    recorded_by      UUID          NOT NULL REFERENCES users(id),
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customer_tx_customer  ON customer_transactions(customer_id)
    WHERE customer_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_shift     ON customer_transactions(shift_id)
    WHERE shift_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_receipt   ON customer_transactions(receipt_number)
    WHERE receipt_number IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_vehicle   ON customer_transactions(vehicle_id)
    WHERE vehicle_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_created   ON customer_transactions(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_customer_tx_ref       ON customer_transactions(reference_id)
    WHERE reference_id IS NOT NULL;

-- ─── Customer payments ────────────────────────────────────────────────────────
-- Each payment row also creates a corresponding customer_transactions row (entry_type='payment').
CREATE TABLE IF NOT EXISTS customer_payments (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id    UUID          NOT NULL REFERENCES customers(id),
    amount         NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    payment_method TEXT          NOT NULL DEFAULT 'bank_transfer'
                                 CHECK (payment_method IN ('cash','mpesa','bank_transfer','cheque')),
    reference      TEXT,
    notes          TEXT,
    recorded_by    UUID          NOT NULL REFERENCES users(id),
    paid_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customer_payments_customer ON customer_payments(customer_id);

-- ─── Extend sales table for credit sales ─────────────────────────────────────
ALTER TABLE sales ADD COLUMN IF NOT EXISTS customer_id         UUID REFERENCES customers(id);
ALTER TABLE sales ADD COLUMN IF NOT EXISTS customer_vehicle_id UUID REFERENCES customer_vehicles(id);

CREATE INDEX IF NOT EXISTS idx_sales_customer
    ON sales(customer_id) WHERE customer_id IS NOT NULL;
