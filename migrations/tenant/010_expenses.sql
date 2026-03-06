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
CREATE TABLE IF NOT EXISTS expenses (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id    UUID          NOT NULL REFERENCES stations(id),
    shift_id      UUID          REFERENCES shifts(id),
    category_id   UUID          NOT NULL REFERENCES expense_categories(id),
    amount        NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    description   TEXT          NOT NULL,
    receipt_ref   TEXT,
    paid_from     TEXT          NOT NULL DEFAULT 'petty_cash'
                                CHECK (paid_from IN ('petty_cash', 'bank')),
    recorded_by   UUID          NOT NULL REFERENCES users(id),
    authorised_by UUID          REFERENCES users(id),
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_expenses_station  ON expenses(station_id);
CREATE INDEX IF NOT EXISTS idx_expenses_shift    ON expenses(shift_id) WHERE shift_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_expenses_category ON expenses(category_id);
CREATE INDEX IF NOT EXISTS idx_expenses_date     ON expenses(created_at);

-- ─── Cash replenishments (petty cash top-ups, manager approval required) ───
CREATE TABLE IF NOT EXISTS cash_replenishments (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id   UUID          NOT NULL REFERENCES stations(id),
    amount       NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    reason       TEXT,
    status       TEXT          NOT NULL DEFAULT 'pending'
                               CHECK (status IN ('pending', 'approved', 'rejected')),
    requested_by UUID          NOT NULL REFERENCES users(id),
    reviewed_by  UUID          REFERENCES users(id),
    reviewed_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_replenishments_station ON cash_replenishments(station_id);
CREATE INDEX IF NOT EXISTS idx_replenishments_status  ON cash_replenishments(status);

-- ─── Bank deposits (cash handed to bank from station vault) ────────────────
CREATE TABLE IF NOT EXISTS bank_deposits (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id   UUID          NOT NULL REFERENCES stations(id),
    shift_id     UUID          REFERENCES shifts(id),
    amount       NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    bank_name    TEXT,
    slip_ref     TEXT,
    deposited_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    recorded_by  UUID          NOT NULL REFERENCES users(id),
    notes        TEXT,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bank_deposits_station ON bank_deposits(station_id);
CREATE INDEX IF NOT EXISTS idx_bank_deposits_date    ON bank_deposits(deposited_at);
