-- Tenant schema: Module 2.7 — Enhanced Notifications & Alert Engine.
-- Extends notifications with multi-channel delivery, preferences, suppression, and escalation.
-- Depends on 002_users.sql (users), 001_core.sql (stations), 013_suppliers_and_purchase_orders.sql.

-- ─── Extend notifications ──────────────────────────────────────────────────────
-- Add per-channel delivery tracking to the existing notifications table.
ALTER TABLE notifications
    ADD COLUMN IF NOT EXISTS channel         TEXT NOT NULL DEFAULT 'in_app'
        CHECK (channel IN ('in_app','sms','email')),
    ADD COLUMN IF NOT EXISTS delivery_status TEXT NOT NULL DEFAULT 'delivered'
        CHECK (delivery_status IN ('delivered','pending','failed','no_credentials')),
    ADD COLUMN IF NOT EXISTS attempts        INT  NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_attempt_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS escalated       BOOLEAN NOT NULL DEFAULT false;

-- Index for retry worker: quickly find pending deliveries
CREATE INDEX IF NOT EXISTS idx_notif_pending
    ON notifications(delivery_status, attempts)
    WHERE delivery_status = 'pending';

-- ─── Notification preferences ─────────────────────────────────────────────────
-- Per-user opt-in/out of SMS, email, and daily digest.
-- in_app is always on and cannot be disabled.
CREATE TABLE IF NOT EXISTS notification_preferences (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL UNIQUE REFERENCES users(id),
    in_app     BOOLEAN     NOT NULL DEFAULT true,
    sms        BOOLEAN     NOT NULL DEFAULT false,
    email      BOOLEAN     NOT NULL DEFAULT false,
    digest     BOOLEAN     NOT NULL DEFAULT false,   -- batch non-critical into daily email
    phone      TEXT,        -- override; falls back to users.phone
    email_addr TEXT,        -- override; falls back to users.email
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ─── Alert suppression windows ────────────────────────────────────────────────
-- Non-critical (info/warning) alerts are silenced during these periods
-- (e.g. planned maintenance windows).
CREATE TABLE IF NOT EXISTS alert_suppression_windows (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    station_id UUID        REFERENCES stations(id),  -- NULL = org-wide
    label      TEXT        NOT NULL,
    starts_at  TIMESTAMPTZ NOT NULL,
    ends_at    TIMESTAMPTZ NOT NULL,
    created_by UUID        NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_suppression_active
    ON alert_suppression_windows(starts_at, ends_at);

-- ─── Escalation log ───────────────────────────────────────────────────────────
-- Records every time an unacknowledged alert was escalated to a manager.
CREATE TABLE IF NOT EXISTS notification_escalations (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id UUID        NOT NULL REFERENCES notifications(id),
    escalated_to    UUID        NOT NULL REFERENCES users(id),
    reason          TEXT        NOT NULL DEFAULT 'unacknowledged',
    escalated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_escalations_notif ON notification_escalations(notification_id);

-- ─── Overdue invoice alert dedup ──────────────────────────────────────────────
-- Prevents more than one overdue-invoice alert per invoice per day.
ALTER TABLE supplier_invoices
    ADD COLUMN IF NOT EXISTS last_overdue_alert_at TIMESTAMPTZ;
