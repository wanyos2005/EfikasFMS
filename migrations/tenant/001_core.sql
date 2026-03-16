-- Tenant schema: core hierarchy tables.
-- This SQL is executed once inside a fresh tenant_<slug> schema when a new
-- organisation is provisioned. The search_path is already set before execution.

-- ─── Branches ──────────────────────────────────────────────────────────────── 
CREATE TABLE IF NOT EXISTS branches (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL,
    is_active  BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ─── Stations ─────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS stations (
    id                    UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    branch_id             UUID         NOT NULL REFERENCES branches(id),
    name                  TEXT         NOT NULL,
    address               TEXT,
    gps_lat               NUMERIC(10,7),
    gps_lng               NUMERIC(10,7),
    licence_number        TEXT,
    phone                 TEXT,
    email                 TEXT,
    operating_hours       TEXT,
    currency              TEXT         NOT NULL DEFAULT 'KES',
    vat_rate              NUMERIC(5,2) NOT NULL DEFAULT 16.00,
    receipt_header        TEXT,
    receipt_footer        TEXT,
    receipt_number_format TEXT         NOT NULL DEFAULT 'RCP-{YYYY}-{SEQ}',
    is_active             BOOLEAN      NOT NULL DEFAULT true,
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stations_branch ON stations(branch_id);

-- ─── Pumps ────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS stores(
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT        NOT NULL,
    station_id    UUID        NOT NULL REFERENCES stations(id),
    store_type       TEXT     NOT NULL DEFAULT 'fuel' CHECK (store_type IN ('PMS', 'AGO', 'DPK', 'non_fuel')),
    capacity_litres NUMERIC(12,3), --if store type tank
    is_active     BOOLEAN     NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
);

-- ─── Pumps ────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS pumps (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id    UUID        NOT NULL REFERENCES stations(id),
    name          TEXT        NOT NULL,
    centre_id    UUID        NOT NULL REFERENCES centre(id),
    store_id      UUID        NOT NULL REFERENCES stores(id),
    electronic_cash_reading NUMERIC NOT NULL,
    electronic_meter_reading NUMERIC NOT NULL,
    manual_meter_reading NUMERIC
    serial_number TEXT,
    is_active     BOOLEAN     NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
);

CREATE INDEX IF NOT EXISTS idx_pumps_station ON pumps(station_id);

-- ─── Nozzles ──────────────────────────────────────────────────────────────────
-- source: 'manual' (Phase 1) or 'controller' (Phase 3 hardware integration).
-- This column is added from day one per the architectural requirement in the stack proposal.
-- CREATE TABLE IF NOT EXISTS nozzles (
--     id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
--     pump_id      UUID        NOT NULL REFERENCES pumps(id),
--     label        TEXT        NOT NULL,
--     fuel_product TEXT        NOT NULL CHECK (fuel_product IN ('PMS', 'AGO', 'DPK')),
--     source       TEXT        NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'controller')),
--     is_active    BOOLEAN     NOT NULL DEFAULT true,
--     created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
--     updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
-- );

-- CREATE INDEX IF NOT EXISTS idx_nozzles_pump ON nozzles(pump_id);

-- ─── Audit Log ────────────────────────────────────────────────────────────────
-- Immutable. No UPDATE or DELETE is ever issued against this table.
-- actor_id is TEXT (not a FK) so it can hold a UUID string or "system" for
-- automated events, and so this table can be created before the users table.
CREATE TABLE IF NOT EXISTS audit_log (
    id          BIGSERIAL   PRIMARY KEY,
    actor_id    TEXT,                   -- user UUID string, or NULL / "system" for automated events
    action      TEXT        NOT NULL,   -- e.g. 'branch.create', 'shift.close', 'sale.void'
    entity_type TEXT        NOT NULL,   -- e.g. 'branch', 'station', 'shift', 'sale'
    entity_id   TEXT        NOT NULL,   -- UUID of the affected row
    payload     JSONB,                  -- before/after snapshot or extra context
    ip_address  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_actor   ON audit_log(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_entity  ON audit_log(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at DESC);

CREATE TABLE IF NOT EXISTS centre_types (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id   UUID          NOT NULL REFERENCES stations(id),
    name         TEXT,
    description  TEXT,
    is_active     BOOLEAN     NOT NULL DEFAULT true,
    created_by_id   UUID       NOT NULL REFERENCES users(id), //logged in user
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    );


CREATE TABLE IF NOT EXISTS centres (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id   UUID          NOT NULL REFERENCES stations(id),
    name         TEXT,
    description  TEXT,
    centre_type_id   UUID      NOT NULL REFERENCES centre_types(id),
    is_active     BOOLEAN     NOT NULL DEFAULT true,
    created_by_id   UUID       NOT NULL REFERENCES users(id), //logged in user
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    );