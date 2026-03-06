-- Tenant schema: Notifications and audit log.
-- Depends on 001_core.sql, 002_users.sql.

-- ─── Notifications ─────────────────────────────────────────────────────────────
-- Simple in-app notification feed per user.
-- category: info | warning | alert
CREATE TABLE IF NOT EXISTS notifications (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES users(id),
    category    TEXT        NOT NULL DEFAULT 'info'
                             CHECK (category IN ('info', 'warning', 'alert')),
    title       TEXT        NOT NULL,
    body        TEXT        NOT NULL,
    is_read     BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notif_user        ON notifications(user_id);
CREATE INDEX IF NOT EXISTS idx_notif_user_unread ON notifications(user_id) WHERE is_read = FALSE;
CREATE INDEX IF NOT EXISTS idx_notif_created     ON notifications(created_at DESC);

-- audit_log is defined in 001_core.sql and shared across all modules.
