-- Tenant schema: Cash & Expense Management (Module 2.2)
-- Depends on 001_core.sql (stations, audit_log), 002_users.sql (users), 003_shifts.sql (shifts)

-- ─── Expense categories (org-level, configurable) ──────────────────────────
CREATE TABLE IF NOT EXISTS expense_categories (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL,
    is_active  BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed common categories on first provision (safe: table is brand new per tenant)
INSERT INTO expense_categories (name) VALUES
  ('Pump Maintenance'),
  ('Generator Fuel'),
  ('Utilities'),
  ('Cleaning'),
  ('Staff Welfare'),
  ('Stationery'),
  ('Miscellaneous');

-- ─── Petty cash funds (one per station) ────────────────────────────────────
CREATE TABLE IF NOT EXISTS petty_cash_funds (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id      UUID          NOT NULL UNIQUE REFERENCES stations(id),
    current_balance NUMERIC(12,2) NOT NULL DEFAULT 0,
    auth_limit      NUMERIC(12,2) NOT NULL DEFAULT 0,  -- 0 = no per-transaction limit
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- ─── Expenses ──────────────────────────────────────────────────────────────

--expense items
CREATE TABLE IF NOT EXISTS expenses_items (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT,
    VAT_percent       NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    created_by UUID          REFERENCES users(id),
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    chart_of_account_id    UUID          REFERENCES chart_of_accounts(id),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
    status     BOOLEAN         NOT NULL DEFAULT TRUE
    is_active   BOOLEAN         NOT NULL DEFAULT TRUE                               
);

CREATE TABLE IF NOT EXISTS expenses_header (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id    UUID          NOT NULL REFERENCES stations(id),
    shift_id      UUID          REFERENCES shifts(id),
    attendant_id      UUID      REFERENCES users(id),
    control_amount        NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    invoice_number       TEXT,
    expense_date    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    accounting_date    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    payment_method     TEXT          NOT NULL DEFAULT 'FC_cash'
                                CHECK (payment_method IN ('FC_cash', 'bank_account','cash_in_hand', 'mpesa', 'ac_offset_customer', 'bill_supplier')),
    created_by UUID          REFERENCES users(id),
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    status     TEXT          NOT NULL DEFAULT 'pending'
                                CHECK (status IN ('approved', 'revoked','re-allocated', 'pending')),
);



CREATE TABLE IF NOT EXISTS expenses_lines (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    expenses_header_id    UUID          NOT NULL REFERENCES expenses_headers(id),
    expense_item    UUID          NOT NULL REFERENCES expenses_items(id), 
    description       TEXT,
    amount       NUMERIC(12,2) NOT NULL CHECK (amount > 0),--inclusive of vat
    created_by UUID          REFERENCES users(id),
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

