-- ─── Phase 5: Per-center shift reconciliation + variance resolutions ──────────

-- Extend shift_reconciliations with payment-verification flags
ALTER TABLE shift_reconciliations
    ADD COLUMN IF NOT EXISTS mpesa_verified BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS card_verified  BOOLEAN NOT NULL DEFAULT false;

-- Per-collection-center cash reconciliation (one row per pump/lubricant/lpg/shop per shift)
CREATE TABLE IF NOT EXISTS shift_center_reconciliations (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    reconciliation_id  UUID          NOT NULL REFERENCES shift_reconciliations(id) ON DELETE CASCADE,
    center_type        TEXT          NOT NULL,   -- 'pump' | 'lubricant' | 'lpg' | 'shop'
    center_label       TEXT          NOT NULL,   -- e.g. "Pump 1", "Lubricant", "Shop"
    pump_id            UUID,                     -- set only for center_type = 'pump'
    assigned_user_id   UUID          REFERENCES users(id),
    assigned_user_name TEXT          NOT NULL DEFAULT '',
    expected_cash      NUMERIC(12,2) NOT NULL DEFAULT 0,
    actual_cash        NUMERIC(12,2) NOT NULL DEFAULT 0,
    variance           NUMERIC(12,2) NOT NULL DEFAULT 0, -- actual - expected (negative = short)
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_scr_reconciliation ON shift_center_reconciliations(reconciliation_id);

-- How each variance was resolved (one row per centre with a non-zero variance)
CREATE TABLE IF NOT EXISTS shift_variance_resolutions (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    reconciliation_id  UUID          NOT NULL REFERENCES shift_reconciliations(id) ON DELETE CASCADE,
    center_recon_id    UUID          REFERENCES shift_center_reconciliations(id),
    center_label       TEXT          NOT NULL DEFAULT '',
    resolution_type    TEXT          NOT NULL
                                     CHECK (resolution_type IN
                                         ('employee_debit','company_writeoff','adjusted','iou')),
    amount             NUMERIC(12,2) NOT NULL,  -- absolute value of variance being resolved
    assigned_user_id   UUID          REFERENCES users(id),
    resolved_by        UUID          NOT NULL REFERENCES users(id),
    notes              TEXT,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_svr_reconciliation ON shift_variance_resolutions(reconciliation_id);
