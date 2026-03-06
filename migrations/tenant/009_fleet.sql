-- Tenant schema: Fleet Account & Credit Customer Management (Module 2.1)
-- Depends on 001_core.sql (audit_log), 002_users.sql (users), 006_pos.sql (sales)

-- ─── Fleet accounts ───────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS fleet_accounts (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT          NOT NULL,
    contact_person  TEXT,
    contact_phone   TEXT,
    contact_email   TEXT,
    credit_limit    NUMERIC(12,2) NOT NULL DEFAULT 0,      -- 0 = unlimited
    billing_cycle   TEXT          NOT NULL DEFAULT 'monthly'
                                  CHECK (billing_cycle IN ('weekly', 'monthly', 'bimonthly')),
    current_balance NUMERIC(12,2) NOT NULL DEFAULT 0,      -- running debt; positive = owes money
    is_suspended    BOOLEAN       NOT NULL DEFAULT false,
    is_active       BOOLEAN       NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- ─── Fleet vehicles ───────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS fleet_vehicles (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id         UUID          NOT NULL REFERENCES fleet_accounts(id),
    registration       TEXT          NOT NULL,
    make               TEXT,
    model              TEXT,
    fuel_type          TEXT          NOT NULL DEFAULT 'any'
                                     CHECK (fuel_type IN ('PMS', 'AGO', 'DPK', 'any')),
    driver_name        TEXT,
    auth_code          TEXT,         -- virtual code used at pump; auto-generated if blank
    tx_limit_litres    NUMERIC(10,3),
    daily_limit_litres NUMERIC(10,3),
    is_active          BOOLEAN       NOT NULL DEFAULT true,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_fleet_vehicles_account ON fleet_vehicles(account_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_fleet_vehicles_auth
    ON fleet_vehicles(auth_code) WHERE auth_code IS NOT NULL;

-- ─── Fleet invoices ───────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS fleet_invoices (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id     UUID          NOT NULL REFERENCES fleet_accounts(id),
    invoice_number TEXT          NOT NULL UNIQUE,
    period_from    TIMESTAMPTZ   NOT NULL,
    period_to      TIMESTAMPTZ   NOT NULL,
    total_amount   NUMERIC(12,2) NOT NULL DEFAULT 0,
    paid_amount    NUMERIC(12,2) NOT NULL DEFAULT 0,
    balance_due    NUMERIC(12,2) GENERATED ALWAYS AS (total_amount - paid_amount) STORED,
    status         TEXT          NOT NULL DEFAULT 'unpaid'
                                 CHECK (status IN ('unpaid', 'partial', 'paid', 'overdue')),
    due_date       TIMESTAMPTZ   NOT NULL,
    notes          TEXT,
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_fleet_invoices_account ON fleet_invoices(account_id);
CREATE INDEX IF NOT EXISTS idx_fleet_invoices_status  ON fleet_invoices(status);

-- ─── Fleet payments ───────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS fleet_payments (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id     UUID          NOT NULL REFERENCES fleet_invoices(id),
    account_id     UUID          NOT NULL REFERENCES fleet_accounts(id),
    amount         NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    payment_method TEXT          NOT NULL DEFAULT 'bank_transfer'
                                 CHECK (payment_method IN ('cash', 'mpesa', 'bank_transfer', 'cheque')),
    reference      TEXT,
    recorded_by    UUID          NOT NULL REFERENCES users(id),
    paid_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_fleet_payments_invoice ON fleet_payments(invoice_id);
CREATE INDEX IF NOT EXISTS idx_fleet_payments_account ON fleet_payments(account_id);

CREATE SEQUENCE IF NOT EXISTS invoice_seq START 1;

-- ─── Extend sales table ───────────────────────────────────────────────────────
-- Nullable: non-credit sales will have NULLs; credit sales reference the account/vehicle.
ALTER TABLE sales ADD COLUMN IF NOT EXISTS fleet_account_id UUID REFERENCES fleet_accounts(id);
ALTER TABLE sales ADD COLUMN IF NOT EXISTS fleet_vehicle_id  UUID REFERENCES fleet_vehicles(id);

CREATE INDEX IF NOT EXISTS idx_sales_fleet_account
    ON sales(fleet_account_id) WHERE fleet_account_id IS NOT NULL;
