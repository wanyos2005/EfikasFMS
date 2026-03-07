-- ─── Phase 3.2: Shift Close Reconciliation ────────────────────────────────────

CREATE TABLE IF NOT EXISTS shift_reconciliations (
    id                    UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    shift_id              UUID          NOT NULL UNIQUE REFERENCES shifts(id),

    -- Fuel revenue by payment method (completed fuel sales)
    cash_sales            NUMERIC(12,2) NOT NULL DEFAULT 0,
    mpesa_sales           NUMERIC(12,2) NOT NULL DEFAULT 0,
    card_sales            NUMERIC(12,2) NOT NULL DEFAULT 0,
    credit_sales          NUMERIC(12,2) NOT NULL DEFAULT 0,
    total_fuel_revenue    NUMERIC(12,2) NOT NULL DEFAULT 0,

    -- Shop (non-fuel) revenue
    shop_cash_sales       NUMERIC(12,2) NOT NULL DEFAULT 0,
    shop_total_revenue    NUMERIC(12,2) NOT NULL DEFAULT 0,

    -- Cash variance
    opening_cash          NUMERIC(12,2) NOT NULL DEFAULT 0,
    cash_counted          NUMERIC(12,2) NOT NULL,
    expected_cash         NUMERIC(12,2) NOT NULL DEFAULT 0,
    cash_variance         NUMERIC(12,2) NOT NULL DEFAULT 0,

    -- Meter vs POS volume reconciliation
    meter_volume_sold     NUMERIC(12,3) NOT NULL DEFAULT 0,
    pos_volume_sold       NUMERIC(12,3) NOT NULL DEFAULT 0,
    meter_variance_litres NUMERIC(12,3) NOT NULL DEFAULT 0,

    -- Per-tank wet stock summary (JSONB array)
    tank_summary          JSONB         NOT NULL DEFAULT '[]',

    notes                 TEXT,
    submitted_by          UUID          NOT NULL REFERENCES users(id),
    submitted_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at            TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reconciliations_shift ON shift_reconciliations(shift_id);
