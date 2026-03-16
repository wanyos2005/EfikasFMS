-- Tenant schema: Wet-stock management (tanks, dips, deliveries).
-- Depends on 001_core.sql, 002_users.sql, 003_shifts.sql.

-- ─── Tank dips ─────────────────────────────────────────────────────────────────
-- Manual dip-stick measurements recorded each shift.
-- volume_litres is the calibrated volume read from the tank's strapping chart.
CREATE TABLE IF NOT EXISTS tank_dips (
    id                           PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id                     UUID          NOT NULL REFERENCES tanks(id),
    shift_id                     UUID          REFERENCES shifts(id),     -- optional; linked when taken at shift open/close


    dip_in_litres                NUMERIC(8,2)  NOT NULL CHECK (dip_in_litres >= 0),

     --from all pumps connected to the store-tank, Gotten from pump reading
    total_meter_reading_litres   NUMERIC(12,3) NOT NULL CHECK (total_meter_reading >= 0),
   

    variance                     NUMERIC(12,3) NOT NULL CHECK (variance >= 0), 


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
