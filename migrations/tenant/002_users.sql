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
                               'station_manager', 'cashier', 'auditor'
                           )),
    scope_id               UUID,       -- branch_id (branch_manager) or station_id (station_manager)
    password_hash          TEXT,
    pin_hash               TEXT,
    must_change_credential BOOLEAN     NOT NULL DEFAULT true,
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
