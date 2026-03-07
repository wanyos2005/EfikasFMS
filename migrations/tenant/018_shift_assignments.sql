-- ─── Phase 3: Enhance shift_pump_assignments → general staff assignments ───────
-- Extends the existing table to cover shop cashiers and other roles,
-- not just pump operators. Adds role_type, label, notes; makes pump_id nullable.

ALTER TABLE shift_pump_assignments
    ADD COLUMN IF NOT EXISTS role_type TEXT NOT NULL DEFAULT 'pump'
        CHECK (role_type IN ('pump', 'shop', 'other')),
    ADD COLUMN IF NOT EXISTS label TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS notes TEXT,
    ALTER COLUMN pump_id DROP NOT NULL;

-- Drop old unique constraint (pump_id was NOT NULL so simple UNIQUE worked).
-- Replace with a partial unique index that handles nullable pump_id correctly.
ALTER TABLE shift_pump_assignments
    DROP CONSTRAINT IF EXISTS shift_pump_assignments_shift_id_pump_id_key;

-- One operator per pump per shift
CREATE UNIQUE INDEX IF NOT EXISTS idx_spa_pump
    ON shift_pump_assignments(shift_id, pump_id) WHERE pump_id IS NOT NULL;

-- One shop cashier per shift
CREATE UNIQUE INDEX IF NOT EXISTS idx_spa_shop
    ON shift_pump_assignments(shift_id) WHERE role_type = 'shop';
