-- ─── Add cost price to deliveries (nullable — existing rows have no cost) ────
ALTER TABLE deliveries
    ADD COLUMN IF NOT EXISTS cost_price_per_litre NUMERIC(10,4);

-- ─── Period reconciliation records (one per tank per period) ─────────────────
CREATE TABLE IF NOT EXISTS stock_reconciliations (
    id                UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id        UUID          NOT NULL REFERENCES stations(id),
    tank_id           UUID          NOT NULL REFERENCES tanks(id),
    period_start      DATE          NOT NULL,
    period_end        DATE          NOT NULL,
    status            TEXT          NOT NULL DEFAULT 'draft'
                                    CHECK (status IN ('draft','submitted','approved','rejected')),
    -- snapshot values captured at create time (recomputed if recreated)
    opening_volume    NUMERIC(12,2) NOT NULL,
    deliveries_in     NUMERIC(12,2) NOT NULL DEFAULT 0,
    sales_out         NUMERIC(12,2) NOT NULL DEFAULT 0,
    theoretical_stock NUMERIC(12,2) NOT NULL,
    actual_stock      NUMERIC(12,2) NOT NULL,
    variance_litres   NUMERIC(12,2) NOT NULL,  -- actual - theoretical (negative = loss)
    variance_pct      NUMERIC(6,3)  NOT NULL,  -- variance / theoretical * 100
    avg_cost_price    NUMERIC(10,4),            -- weighted avg cost of deliveries in period
    shrinkage_cost    NUMERIC(12,2),            -- ABS(variance_litres) * avg_cost_price when variance < 0
    -- workflow
    submitted_by      UUID          REFERENCES users(id),
    submitted_at      TIMESTAMPTZ,
    reviewed_by       UUID          REFERENCES users(id),
    reviewed_at       TIMESTAMPTZ,
    review_notes      TEXT,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stock_recon_station ON stock_reconciliations(station_id);
CREATE INDEX IF NOT EXISTS idx_stock_recon_tank    ON stock_reconciliations(tank_id);
CREATE INDEX IF NOT EXISTS idx_stock_recon_status  ON stock_reconciliations(status);
CREATE INDEX IF NOT EXISTS idx_stock_recon_period  ON stock_reconciliations(period_start, period_end);

-- ─── Shrinkage allocations (variance breakdown by category) ──────────────────
CREATE TABLE IF NOT EXISTS shrinkage_allocations (
    id                UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    reconciliation_id UUID          NOT NULL REFERENCES stock_reconciliations(id) ON DELETE CASCADE,
    category          TEXT          NOT NULL
                                    CHECK (category IN ('evaporation','measurement_error','theft','other')),
    litres            NUMERIC(12,2) NOT NULL CHECK (litres >= 0),
    notes             TEXT,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shrinkage_recon ON shrinkage_allocations(reconciliation_id);
