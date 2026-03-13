-- Migration 015: Shift templates and pump-to-cashier assignments
-- Phase 3.1 — Shift Configuration

-- Shift templates: configurable per station by org/branch admin.
-- A station may define 1, 2, or 3 shift patterns (Day, Night, etc.).
CREATE TABLE IF NOT EXISTS shift_templates (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id  UUID NOT NULL REFERENCES stations(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,           -- "Day", "Night", "Morning", "Afternoon"
    start_time  TIME NOT NULL,           -- e.g. 06:00:00
    end_time    TIME NOT NULL,           -- e.g. 18:00:00
    order_index INT  NOT NULL DEFAULT 0, -- 0 = first shift of day
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_by  UUID REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Prevent duplicate active template names on the same station
CREATE UNIQUE INDEX IF NOT EXISTS idx_shift_templates_station_name
    ON shift_templates(station_id, lower(name)) WHERE is_active;

-- Which cashier operates which pump for a given shift.
-- A pump can have multiple nozzles; the cashier is accountable for all nozzles on their pump.
CREATE TABLE IF NOT EXISTS shift_pump_assignments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shift_id    UUID NOT NULL REFERENCES shifts(id) ON DELETE CASCADE,
    centre_id     UUID NOT NULL REFERENCES centres(id),
    cashier_id  UUID NOT NULL REFERENCES users(id),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(shift_id, centre_id) -- one cashier per pump per shift
);

CREATE INDEX IF NOT EXISTS idx_spa_shift   ON shift_pump_assignments(shift_id);
CREATE INDEX IF NOT EXISTS idx_spa_cashier ON shift_pump_assignments(cashier_id);

-- Link a shift to the template it was opened from
ALTER TABLE shifts
    ADD COLUMN IF NOT EXISTS template_id UUID REFERENCES shift_templates(id);
