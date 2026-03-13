-- Tenant schema: Wet-stock management (tanks, dips, deliveries).
-- Depends on 001_core.sql, 002_users.sql, 003_shifts.sql.

-- ─── Storage tanks ─────────────────────────────────────────────────────────────
-- One row per physical underground storage tank at the station.
CREATE TABLE IF NOT EXISTS tanks (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id      UUID          NOT NULL REFERENCES stations(id),
    name            TEXT          NOT NULL,
    fuel_product    TEXT          NOT NULL CHECK (fuel_product IN ('PMS', 'AGO', 'DPK')),
    capacity_litres NUMERIC(12,3) NOT NULL CHECK (capacity_litres > 0),
    is_active       BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tanks_station ON tanks(station_id);

-- ─── Tank dips ─────────────────────────────────────────────────────────────────
-- Manual dip-stick measurements recorded each shift.
-- volume_litres is the calibrated volume read from the tank's strapping chart.
CREATE TABLE IF NOT EXISTS tank_dips (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    tank_id         UUID          NOT NULL REFERENCES tanks(id),
    shift_id        UUID          REFERENCES shifts(id),     -- optional; linked when taken at shift open/close
    dip_cm          NUMERIC(8,2)  NOT NULL CHECK (dip_cm >= 0),
    volume_litres   NUMERIC(12,3) NOT NULL CHECK (volume_litres >= 0),
    recorded_by     UUID          NOT NULL REFERENCES users(id),
    recorded_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dips_tank    ON tank_dips(tank_id);
CREATE INDEX IF NOT EXISTS idx_dips_shift   ON tank_dips(shift_id);
CREATE INDEX IF NOT EXISTS idx_dips_recorded ON tank_dips(recorded_at DESC);

-- ─── Fuel deliveries ──────────────────────────────────────────────────────────
-- Records each tanker delivery to the station.
CREATE TABLE IF NOT EXISTS deliveries (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id      UUID          NOT NULL REFERENCES stations(id),
    tank_id         UUID          NOT NULL REFERENCES tanks(id),
    fuel_product    TEXT          NOT NULL CHECK (fuel_product IN ('PMS', 'AGO', 'DPK')),
    quantity_litres NUMERIC(12,3) NOT NULL CHECK (quantity_litres > 0),
    supplier        TEXT          NOT NULL,
    delivery_note   TEXT,
    delivered_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    received_by     UUID          NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_deliveries_station   ON deliveries(station_id);
CREATE INDEX IF NOT EXISTS idx_deliveries_tank      ON deliveries(tank_id);
CREATE INDEX IF NOT EXISTS idx_deliveries_delivered ON deliveries(delivered_at DESC);
