-- ─── Phase 4: Extend shift assignment centers ──────────────────────────────────
-- Adds lubricant and lpg as named collection centers alongside pump and shop.

-- Drop the old CHECK constraint on role_type
ALTER TABLE shift_pump_assignments
    DROP CONSTRAINT IF EXISTS shift_pump_assignments_role_type_check;

-- Re-add with lubricant and lpg included
ALTER TABLE shift_pump_assignments
    ADD CONSTRAINT shift_pump_assignments_role_type_check
    CHECK (role_type IN ('pump','lubricant','lpg','shop','other'));

-- One lubricant cashier per shift
CREATE UNIQUE INDEX IF NOT EXISTS idx_spa_lubricant
    ON shift_pump_assignments(shift_id) WHERE role_type = 'lubricant';

-- One LPG cashier per shift
CREATE UNIQUE INDEX IF NOT EXISTS idx_spa_lpg
    ON shift_pump_assignments(shift_id) WHERE role_type = 'lpg';
