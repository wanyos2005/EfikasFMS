-- ─── Financial period locking (one record per station per calendar month) ─────
CREATE TABLE IF NOT EXISTS financial_periods (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id   UUID        NOT NULL REFERENCES stations(id),
    period_month DATE        NOT NULL,  -- always first day of month, e.g. 2026-02-01
    status       TEXT        NOT NULL DEFAULT 'open'
                             CHECK (status IN ('open', 'locked')),
    locked_by    UUID        REFERENCES users(id),
    locked_at    TIMESTAMPTZ,
    notes        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(station_id, period_month)
);

CREATE INDEX IF NOT EXISTS idx_fin_periods_station ON financial_periods(station_id);
