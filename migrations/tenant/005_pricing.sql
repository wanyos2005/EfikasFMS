-- Tenant schema: fuel pricing.
-- Depends on 001_core.sql (stations) and 002_users.sql (users).
--
-- Status flow:
--   pending   → price change scheduled for future approval
--   active    → currently effective (at most one per station+product)
--   superseded → replaced by a newer active price (kept for audit history)

CREATE TABLE IF NOT EXISTS fuel_prices (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id   UUID          NOT NULL REFERENCES stations(id),
    fuel_product TEXT          NOT NULL CHECK (fuel_product IN ('PMS', 'AGO', 'DPK')),
    price        NUMERIC(10,4) NOT NULL CHECK (price > 0),
    effective_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    set_by       UUID          NOT NULL REFERENCES users(id),
    approved_by  UUID          REFERENCES users(id),
    status       TEXT          NOT NULL DEFAULT 'active'
                               CHECK (status IN ('pending', 'active', 'superseded')),
    notes        TEXT,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_prices_station_product ON fuel_prices(station_id, fuel_product);
CREATE INDEX IF NOT EXISTS idx_prices_status          ON fuel_prices(status);
CREATE INDEX IF NOT EXISTS idx_prices_effective       ON fuel_prices(effective_at DESC);
