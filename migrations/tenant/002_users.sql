-- Tenant schema: user management tables.
-- Depends on 001_core.sql (references stations).

-- ─── Users ────────────────────────────────────────────────────────────────────
-- password_hash  → manager-level accounts (org_admin, branch_manager, etc.)
-- pin_hash       → cashier / attendant accounts (faster POS login)
-- scope_id       → the branch_id or station_id this user is restricted to
-- must_change_credential → forced reset on first login
CREATE TABLE IF NOT EXISTS users (
    id                     UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id            TEXT        UNIQUE,
    name                   TEXT        NOT NULL,
    email                  TEXT        UNIQUE,
    phone                  TEXT,
    role                   TEXT        NOT NULL CHECK (role IN (
                               'super_admin', 'org_admin', 'branch_manager',
                               'station_manager', 'attendant', 'auditor','dealer'
                           )),
    salary                 NUMERIC
    scope_id               UUID,       -- branch_id (branch_manager) or station_id (station_manager)
    
    failed_login_attempts  INTEGER     NOT NULL DEFAULT 0,
    locked_at              TIMESTAMPTZ,
    last_login_at          TIMESTAMPTZ,
    is_active              BOOLEAN     NOT NULL DEFAULT true,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);



CREATE INDEX IF NOT EXISTS idx_users_email       ON users(email)       WHERE email IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_users_employee_id ON users(employee_id) WHERE employee_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_users_role        ON users(role);

CREATE TABLE IF NOT EXISTS OTP (
    id                     UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 TEXT        UNIQUE,
    otp                    NUMERIC
    is_active              BOOLEAN     NOT NULL DEFAULT true,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expired_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- ─── User ↔ Station assignments ───────────────────────────────────────────────
-- A cashier/attendant can be assigned to one or more stations.
-- Used at POS login to verify the cashier is authorised at that station.
CREATE TABLE IF NOT EXISTS user_stations (
    user_id    UUID NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    station_id UUID NOT NULL REFERENCES stations(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, station_id)
);

CREATE INDEX IF NOT EXISTS idx_user_stations_station ON user_stations(station_id);

-- ─── User activity log ────────────────────────────────────────────────────────
-- Immutable. Records every login, logout, failed attempt, and credential change.
CREATE TABLE IF NOT EXISTS user_activity_log (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id),
    action     TEXT        NOT NULL, -- 'login'|'logout'|'login_failed'|'locked'|'password_changed'|'pin_changed'
    ip_address TEXT,
    user_agent TEXT,
    metadata   JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_activity_user    ON user_activity_log(user_id);
CREATE INDEX IF NOT EXISTS idx_activity_created ON user_activity_log(created_at DESC);

-- ─── Role change log ──────────────────────────────────────────────────────────
-- Immutable. Every role assignment or removal records who authorised it.
CREATE TABLE IF NOT EXISTS role_change_log (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id),
    old_role   TEXT,
    new_role   TEXT        NOT NULL,
    changed_by UUID        NOT NULL REFERENCES users(id),
    reason     TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_role_change_user ON role_change_log(user_id);

CREATE TABLE IF NOT EXISTS user_transactions (
    id               UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    attendant_id      UUID          REFERENCES users(id),        -- NULL = walk-in/cash

    
    shift_id         UUID          REFERENCES shifts(id),
   
    entry_type       TEXT          NOT NULL
                     CHECK (entry_type IN (
                         'opening_balance', -- initial running balance, can be used during migration, can be debit or credit
                         'shift_variance_charge',          -- miscellaneous debit- expenses such as cash variances
                         'shift_variance_payment',         -- payment credits the account  
                         'salary_advance', -- 
                         'salary_disbursment'
                         'statutory_deductions' --these are also deductions,they should be debited
                         'transaction_reversal' --incase of the other entry_type transactions has been reversed, eg wrong salary advance or shift_variance_charge                      
                     )),
    -- ── Audit / cross-reference ───────────────────────────────────────────────
    -- source_transaction_id: for 'transaction' rows, the  that was consumed.

    source_transaction_id    UUID          REFERENCES user_transactions(id), --is required for entry type transaction_reversal
    transaction_type TEXT          NOT NULL DEFAULT 'Debit'
                     CHECK (transaction_type IN ('Debit','Credit')),
    chart_of_accounts UUID  REFERENCES chart_of_accounts(id)         --eg 
   
    payment_method   TEXT          
                     CHECK (payment_method IN ('cash','mpesa','card','credit','invoice')), --eg how salary was disbursed, how charges are offset, did the user pay by mpesa

       -- Balance snapshots after this entry (0 for non-credit sales)
    transaction_amount  NUMERIC(12,2) NOT NULL DEFAULT 0,
    running_balance  NUMERIC(12,2) NOT NULL DEFAULT 0,
    -- Checkout / void status
    status           TEXT          NOT NULL DEFAULT 'active'
                     CHECK (status IN ('completed','void')),
 

    -- References & audit
    receipt_number   TEXT,
   
   
    reference_id     UUID,         -- reversal source, payment_id, etc.
    reference_type   TEXT,         -- 'reversal' | 'payment' | 'void'
    notes            TEXT,
    created_by      UUID          NOT NULL REFERENCES users(id),
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
