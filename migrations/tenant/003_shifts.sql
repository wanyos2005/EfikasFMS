-- Tenant schema: shift management.
-- Depends on 001_core.sql (references stations) and 002_users.sql (references users).

CREATE TABLE IF NOT EXISTS shifts (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id   UUID          NOT NULL REFERENCES stations(id),
    cashier_id   UUID          NOT NULL REFERENCES users(id),
    status       TEXT          NOT NULL DEFAULT 'open'
                               CHECK (status IN ('open', 'closed')),
    opened_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    closed_at    TIMESTAMPTZ,
    opening_cash NUMERIC(12,2) NOT NULL DEFAULT 0,
    closing_cash NUMERIC(12,2),
    notes        TEXT,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shifts_station ON shifts(station_id);
CREATE INDEX IF NOT EXISTS idx_shifts_cashier ON shifts(cashier_id);
CREATE INDEX IF NOT EXISTS idx_shifts_status  ON shifts(status);
CREATE INDEX IF NOT EXISTS idx_shifts_opened  ON shifts(opened_at DESC);

-- Enforce at the database level: only ONE open shift per station at a time.
-- A partial unique index only applies to rows where status = 'open',
-- so closed shifts don't block a station from being reopened later.
CREATE UNIQUE INDEX IF NOT EXISTS idx_shifts_station_open
    ON shifts(station_id) WHERE status = 'open';
