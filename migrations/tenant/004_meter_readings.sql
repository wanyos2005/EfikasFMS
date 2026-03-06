-- Tenant schema: pump meter readings and downtime.
-- Depends on 001_core.sql (nozzles, pumps) and 003_shifts.sql (shifts).

-- ─── Pump readings ────────────────────────────────────────────────────────────
-- Records the physical odometer (meter) value on a nozzle at shift open/close.
-- Volume dispensed for a shift = closing meter_value - opening meter_value.
CREATE TABLE IF NOT EXISTS pump_readings (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    nozzle_id    UUID          NOT NULL REFERENCES nozzles(id),
    shift_id     UUID          NOT NULL REFERENCES shifts(id),
    reading_type TEXT          NOT NULL CHECK (reading_type IN ('opening', 'closing')),
    meter_value  NUMERIC(12,3) NOT NULL,
    recorded_by  UUID          NOT NULL REFERENCES users(id),
    recorded_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_readings_nozzle ON pump_readings(nozzle_id);
CREATE INDEX IF NOT EXISTS idx_readings_shift  ON pump_readings(shift_id);

-- Exactly one opening and one closing reading allowed per nozzle per shift.
CREATE UNIQUE INDEX IF NOT EXISTS idx_readings_nozzle_shift_type
    ON pump_readings(nozzle_id, shift_id, reading_type);

-- ─── Pump downtime ────────────────────────────────────────────────────────────
-- Tracks periods when a pump is offline (breakdown, maintenance, etc.).
-- ended_at = NULL means the pump is currently down.
CREATE TABLE IF NOT EXISTS pump_downtime (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    pump_id     UUID        NOT NULL REFERENCES pumps(id),
    shift_id    UUID        REFERENCES shifts(id),  -- optional: which shift recorded it
    reason      TEXT,
    started_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at    TIMESTAMPTZ,
    recorded_by UUID        NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_downtime_pump  ON pump_downtime(pump_id);
CREATE INDEX IF NOT EXISTS idx_downtime_shift ON pump_downtime(shift_id) WHERE shift_id IS NOT NULL;
