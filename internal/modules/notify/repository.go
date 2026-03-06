package notify

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Notifications ────────────────────────────────────────────────────────────

const notifColumns = `id, user_id, category, title, body, is_read,
	channel, delivery_status, attempts, last_attempt_at, escalated, created_at`

func scanNotif(row pgx.Row) (*Notification, error) {
	var n Notification
	err := row.Scan(
		&n.ID, &n.UserID, &n.Category, &n.Title, &n.Body, &n.IsRead,
		&n.Channel, &n.DeliveryStatus, &n.Attempts, &n.LastAttemptAt, &n.Escalated,
		&n.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// ListNotifications returns the most recent notifications for the calling user.
func (r *Repository) ListNotifications(ctx context.Context, tenant, userID string, unreadOnly bool, limit int) ([]Notification, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	query := `SELECT ` + notifColumns + ` FROM notifications WHERE user_id = $1`
	if unreadOnly {
		query += ` AND is_read = FALSE`
	}
	query += ` ORDER BY created_at DESC LIMIT $2`

	rows, err := conn.Query(ctx, query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	var notifs []Notification
	for rows.Next() {
		n, err := scanNotif(rows)
		if err != nil {
			return nil, err
		}
		notifs = append(notifs, *n)
	}
	return notifs, rows.Err()
}

// MarkRead marks a single notification as read, only if it belongs to the user.
func (r *Repository) MarkRead(ctx context.Context, tenant, userID, notifID string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx,
		`UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2`,
		notifID, userID,
	)
	return err
}

// MarkAllRead marks all unread notifications for the user as read.
func (r *Repository) MarkAllRead(ctx context.Context, tenant, userID string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx,
		`UPDATE notifications SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	)
	return err
}

// CreateNotification inserts a new in-app notification (channel=in_app, status=delivered).
func (r *Repository) CreateNotification(ctx context.Context, tenant string, req CreateNotificationReq) (*Notification, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	if req.Category == "" {
		req.Category = "info"
	}

	n, err := scanNotif(conn.QueryRow(ctx, `
		INSERT INTO notifications (user_id, category, title, body, channel, delivery_status)
		VALUES ($1, $2, $3, $4, 'in_app', 'delivered')
		RETURNING `+notifColumns,
		req.UserID, req.Category, req.Title, req.Body,
	))
	if err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}
	return n, nil
}

// ─── Audit log ────────────────────────────────────────────────────────────────

// ListAudit returns audit entries filtered by optional entity_type and entity_id.
func (r *Repository) ListAudit(ctx context.Context, tenant, entityType, entityID string, limit int) ([]AuditEntry, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	query := `
		SELECT id, actor_id, action, entity_type, entity_id,
		       payload::text, created_at
		FROM audit_log
		WHERE TRUE`
	args := []any{}
	argIdx := 1

	if entityType != "" {
		query += fmt.Sprintf(" AND entity_type = $%d", argIdx)
		args = append(args, entityType)
		argIdx++
	}
	if entityID != "" {
		query += fmt.Sprintf(" AND entity_id = $%d", argIdx)
		args = append(args, entityID)
		argIdx++
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", argIdx)
	args = append(args, limit)

	rows, err := conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit: %w", err)
	}
	defer rows.Close()

	var entries []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Action, &e.EntityType, &e.EntityID, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// WriteAudit inserts one audit log entry. Intended for use by other modules.
func (r *Repository) WriteAudit(ctx context.Context, tenant string, actorID *string, action, entityType, entityID string, payload []byte) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	var payloadArg interface{}
	if len(payload) > 0 {
		payloadArg = string(payload)
	}

	_, err = conn.Exec(ctx, `
		INSERT INTO audit_log (actor_id, action, entity_type, entity_id, payload)
		VALUES ($1, $2, $3, $4, $5::jsonb)`,
		actorID, action, entityType, entityID, payloadArg,
	)
	return err
}

// ─── Notification preferences ─────────────────────────────────────────────────

const prefsColumns = `id, user_id, in_app, sms, email, digest,
	COALESCE(phone,''), COALESCE(email_addr,''), created_at, updated_at`

func scanPrefs(row pgx.Row) (*NotificationPrefs, error) {
	var p NotificationPrefs
	err := row.Scan(
		&p.ID, &p.UserID, &p.InApp, &p.SMS, &p.Email, &p.Digest,
		&p.Phone, &p.EmailAddr, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetPreferences returns the user's notification preferences, creating a default row if none exists.
func (r *Repository) GetPreferences(ctx context.Context, tenant, userID string) (*NotificationPrefs, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Upsert defaults on first access
	p, err := scanPrefs(conn.QueryRow(ctx, `
		INSERT INTO notification_preferences (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = notification_preferences.updated_at
		RETURNING `+prefsColumns,
		userID,
	))
	if err != nil {
		return nil, fmt.Errorf("get preferences: %w", err)
	}
	return p, nil
}

// UpsertPreferences updates the user's notification preferences.
func (r *Repository) UpsertPreferences(ctx context.Context, tenant, userID string, req UpsertPrefsReq) (*NotificationPrefs, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Build SET clause dynamically based on provided fields
	set := `updated_at = NOW()`
	args := []any{}
	idx := 1

	if req.SMS != nil {
		set += fmt.Sprintf(", sms = $%d", idx)
		args = append(args, *req.SMS)
		idx++
	}
	if req.Email != nil {
		set += fmt.Sprintf(", email = $%d", idx)
		args = append(args, *req.Email)
		idx++
	}
	if req.Digest != nil {
		set += fmt.Sprintf(", digest = $%d", idx)
		args = append(args, *req.Digest)
		idx++
	}
	if req.Phone != "" {
		set += fmt.Sprintf(", phone = $%d", idx)
		args = append(args, req.Phone)
		idx++
	}
	if req.EmailAddr != "" {
		set += fmt.Sprintf(", email_addr = $%d", idx)
		args = append(args, req.EmailAddr)
		idx++
	}

	args = append(args, userID)
	p, err := scanPrefs(conn.QueryRow(ctx, `
		INSERT INTO notification_preferences (user_id)
		VALUES ($`+fmt.Sprintf("%d", idx)+`)
		ON CONFLICT (user_id) DO UPDATE SET `+set+`
		RETURNING `+prefsColumns,
		args...,
	))
	if err != nil {
		return nil, fmt.Errorf("upsert preferences: %w", err)
	}
	return p, nil
}

// ─── Suppression windows ─────────────────────────────────────────────────────

const winColumns = `id, station_id, label, starts_at, ends_at, created_by, created_at`

func scanWindow(row pgx.Row) (*SuppressionWindow, error) {
	var w SuppressionWindow
	err := row.Scan(&w.ID, &w.StationID, &w.Label, &w.StartsAt, &w.EndsAt, &w.CreatedBy, &w.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// CreateSuppressionWindow inserts a new alert suppression window.
func (r *Repository) CreateSuppressionWindow(ctx context.Context, tenant string, req CreateSuppressionReq, creatorID string) (*SuppressionWindow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	startsAt, err := time.Parse(time.RFC3339, req.StartsAt)
	if err != nil {
		return nil, fmt.Errorf("invalid starts_at: %w", err)
	}
	endsAt, err := time.Parse(time.RFC3339, req.EndsAt)
	if err != nil {
		return nil, fmt.Errorf("invalid ends_at: %w", err)
	}

	var stationID interface{}
	if req.StationID != "" {
		stationID = req.StationID
	}

	w, err := scanWindow(conn.QueryRow(ctx, `
		INSERT INTO alert_suppression_windows (station_id, label, starts_at, ends_at, created_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+winColumns,
		stationID, req.Label, startsAt, endsAt, creatorID,
	))
	if err != nil {
		return nil, fmt.Errorf("create suppression window: %w", err)
	}
	return w, nil
}

// ListSuppressionWindows returns all suppression windows, optionally filtered by station.
func (r *Repository) ListSuppressionWindows(ctx context.Context, tenant, stationID string) ([]SuppressionWindow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	query := `SELECT ` + winColumns + ` FROM alert_suppression_windows`
	args := []any{}
	if stationID != "" {
		query += ` WHERE station_id = $1`
		args = append(args, stationID)
	}
	query += ` ORDER BY starts_at DESC`

	rows, err := conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list suppression windows: %w", err)
	}
	defer rows.Close()

	var windows []SuppressionWindow
	for rows.Next() {
		w, err := scanWindow(rows)
		if err != nil {
			return nil, err
		}
		windows = append(windows, *w)
	}
	return windows, rows.Err()
}

// DeleteSuppressionWindow removes a suppression window by ID.
func (r *Repository) DeleteSuppressionWindow(ctx context.Context, tenant, id string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `DELETE FROM alert_suppression_windows WHERE id = $1`, id)
	return err
}

// IsAlertSuppressed returns true if the current time falls within an active suppression window
// for the given station (or any org-wide window if stationID is nil).
func (r *Repository) IsAlertSuppressed(ctx context.Context, tenant string, stationID *string) bool {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return false
	}
	defer conn.Release()

	var suppressed bool
	if stationID != nil {
		_ = conn.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM alert_suppression_windows
				WHERE NOW() BETWEEN starts_at AND ends_at
				  AND (station_id = $1 OR station_id IS NULL)
			)`, *stationID,
		).Scan(&suppressed)
	} else {
		_ = conn.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM alert_suppression_windows
				WHERE NOW() BETWEEN starts_at AND ends_at
				  AND station_id IS NULL
			)`,
		).Scan(&suppressed)
	}
	return suppressed
}

// ─── Escalation ───────────────────────────────────────────────────────────────

// GetUnescalatedCritical returns unread alert notifications older than 4 hours
// that have not yet been escalated.
func (r *Repository) GetUnescalatedCritical(ctx context.Context, tenant string) ([]Notification, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT `+notifColumns+`
		FROM notifications
		WHERE category = 'alert'
		  AND is_read = false
		  AND escalated = false
		  AND channel = 'in_app'
		  AND created_at < NOW() - INTERVAL '4 hours'
		  AND NOT EXISTS (
			SELECT 1 FROM notification_escalations ne
			WHERE ne.notification_id = notifications.id
		  )
		ORDER BY created_at ASC`)
	if err != nil {
		return nil, fmt.Errorf("get unescalated: %w", err)
	}
	defer rows.Close()

	var notifs []Notification
	for rows.Next() {
		n, err := scanNotif(rows)
		if err != nil {
			return nil, err
		}
		notifs = append(notifs, *n)
	}
	return notifs, rows.Err()
}

// FindManagerFor returns the user_id of the next manager in the hierarchy for the given user.
// Returns nil if no manager is found (e.g. super_admin has no manager).
func (r *Repository) FindManagerFor(ctx context.Context, tenant, userID string) (*string, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var role string
	var scopeID *string
	err = conn.QueryRow(ctx,
		`SELECT role, scope_id::text FROM users WHERE id = $1`, userID,
	).Scan(&role, &scopeID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	var managerID string
	var qErr error

	switch role {
	case "cashier":
		// Find a station_manager for any station this cashier is assigned to
		qErr = conn.QueryRow(ctx, `
			SELECT u.id FROM users u
			WHERE u.role = 'station_manager'
			  AND u.scope_id IN (SELECT station_id FROM user_stations WHERE user_id = $1)
			  AND u.is_active = true
			LIMIT 1`, userID,
		).Scan(&managerID)

	case "station_manager":
		if scopeID == nil {
			return nil, nil
		}
		// station_manager.scope_id = station_id; find branch_manager for that station's branch
		qErr = conn.QueryRow(ctx, `
			SELECT u.id FROM users u
			JOIN stations s ON s.branch_id = u.scope_id
			WHERE s.id = $1
			  AND u.role = 'branch_manager'
			  AND u.is_active = true
			LIMIT 1`, *scopeID,
		).Scan(&managerID)

	case "branch_manager", "org_admin":
		// Escalate to super_admin
		qErr = conn.QueryRow(ctx, `
			SELECT id FROM users
			WHERE role = 'super_admin' AND is_active = true
			LIMIT 1`,
		).Scan(&managerID)

	default:
		return nil, nil
	}

	if qErr != nil {
		return nil, nil // no manager found
	}
	return &managerID, nil
}

// EscalateNotification marks a notification as escalated, records the escalation,
// and inserts a new in-app notification for the manager.
func (r *Repository) EscalateNotification(ctx context.Context, tenant, notifID, toUserID string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	// Get original notification title/body
	var title, body string
	err = conn.QueryRow(ctx,
		`SELECT title, body FROM notifications WHERE id = $1`, notifID,
	).Scan(&title, &body)
	if err != nil {
		return fmt.Errorf("get notification: %w", err)
	}

	// Mark original as escalated
	_, err = conn.Exec(ctx, `UPDATE notifications SET escalated = true WHERE id = $1`, notifID)
	if err != nil {
		return fmt.Errorf("mark escalated: %w", err)
	}

	// Record escalation
	_, err = conn.Exec(ctx, `
		INSERT INTO notification_escalations (notification_id, escalated_to, reason)
		VALUES ($1, $2, 'unacknowledged')`, notifID, toUserID)
	if err != nil {
		return fmt.Errorf("insert escalation record: %w", err)
	}

	// Create new in-app notification for the manager
	_, err = conn.Exec(ctx, `
		INSERT INTO notifications (user_id, category, title, body, channel, delivery_status)
		VALUES ($1, 'alert', $2, $3, 'in_app', 'delivered')`,
		toUserID, "[ESCALATED] "+title, body)
	return err
}

// ─── Retry delivery ───────────────────────────────────────────────────────────

// GetPendingDeliveries returns SMS/email notifications pending delivery with < 3 attempts.
func (r *Repository) GetPendingDeliveries(ctx context.Context, tenant string) ([]Notification, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT `+notifColumns+`
		FROM notifications
		WHERE delivery_status = 'pending'
		  AND attempts < 3
		  AND channel IN ('sms','email')
		ORDER BY created_at ASC
		LIMIT 100`)
	if err != nil {
		return nil, fmt.Errorf("get pending deliveries: %w", err)
	}
	defer rows.Close()

	var notifs []Notification
	for rows.Next() {
		n, err := scanNotif(rows)
		if err != nil {
			return nil, err
		}
		notifs = append(notifs, *n)
	}
	return notifs, rows.Err()
}

// UpdateDeliveryStatus updates the delivery_status, attempts, and last_attempt_at for a notification.
func (r *Repository) UpdateDeliveryStatus(ctx context.Context, tenant, id, status string, attempts int) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `
		UPDATE notifications
		SET delivery_status = $2, attempts = $3, last_attempt_at = NOW()
		WHERE id = $1`,
		id, status, attempts,
	)
	return err
}

// ─── Digest ───────────────────────────────────────────────────────────────────

// GetUsersWithDigestEnabled returns user IDs that have opted in to the daily digest.
func (r *Repository) GetUsersWithDigestEnabled(ctx context.Context, tenant string) ([]string, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT np.user_id FROM notification_preferences np
		WHERE np.digest = true AND np.email = true
		  AND COALESCE(np.email_addr, (SELECT email FROM users WHERE id = np.user_id), '') != ''`)
	if err != nil {
		return nil, fmt.Errorf("get digest users: %w", err)
	}
	defer rows.Close()

	var userIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, id)
	}
	return userIDs, rows.Err()
}

// GetDigestNotifications returns unread in-app info/warning notifications for a user
// that are older than 1 hour (to avoid digesting brand-new items).
func (r *Repository) GetDigestNotifications(ctx context.Context, tenant, userID string) ([]Notification, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT `+notifColumns+`
		FROM notifications
		WHERE user_id = $1
		  AND is_read = false
		  AND channel = 'in_app'
		  AND category IN ('info','warning')
		  AND created_at < NOW() - INTERVAL '1 hour'
		ORDER BY created_at ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("get digest notifications: %w", err)
	}
	defer rows.Close()

	var notifs []Notification
	for rows.Next() {
		n, err := scanNotif(rows)
		if err != nil {
			return nil, err
		}
		notifs = append(notifs, *n)
	}
	return notifs, rows.Err()
}

// MarkDigestSent marks all digest-eligible notifications for the user as read.
func (r *Repository) MarkDigestSent(ctx context.Context, tenant, userID string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `
		UPDATE notifications
		SET is_read = true
		WHERE user_id = $1
		  AND is_read = false
		  AND channel = 'in_app'
		  AND category IN ('info','warning')`,
		userID,
	)
	return err
}

// GetEmailAddrForDigest returns the email address to use for a user's digest.
func (r *Repository) GetEmailAddrForDigest(ctx context.Context, tenant, userID string) (string, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return "", err
	}
	defer conn.Release()

	var addr string
	err = conn.QueryRow(ctx, `
		SELECT COALESCE(
			NULLIF(np.email_addr,''),
			NULLIF(u.email,''),
			''
		)
		FROM notification_preferences np
		JOIN users u ON u.id = np.user_id
		WHERE np.user_id = $1`, userID,
	).Scan(&addr)
	if err != nil {
		return "", err
	}
	return addr, nil
}

// ─── Overdue invoice alerts ───────────────────────────────────────────────────

// GetOverdueInvoicesForAlert returns invoices that are overdue and have not been
// alerted in the last 24 hours.
func (r *Repository) GetOverdueInvoicesForAlert(ctx context.Context, tenant string) ([]OverdueInvoiceAlert, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT si.id, si.invoice_number, s.name, si.balance_due, po.station_id::text
		FROM supplier_invoices si
		JOIN suppliers s ON s.id = si.supplier_id
		LEFT JOIN purchase_orders po ON po.id = si.purchase_order_id
		WHERE si.due_date < NOW()
		  AND si.status IN ('unpaid','partial')
		  AND (si.last_overdue_alert_at IS NULL
		       OR si.last_overdue_alert_at < NOW() - INTERVAL '24 hours')`)
	if err != nil {
		return nil, fmt.Errorf("get overdue invoices: %w", err)
	}
	defer rows.Close()

	var alerts []OverdueInvoiceAlert
	for rows.Next() {
		var a OverdueInvoiceAlert
		var stationID *string
		if err := rows.Scan(&a.InvoiceID, &a.InvoiceNumber, &a.SupplierName, &a.BalanceDue, &stationID); err != nil {
			return nil, err
		}
		a.StationID = stationID
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

// MarkOverdueAlerted updates last_overdue_alert_at to prevent duplicate alerts.
func (r *Repository) MarkOverdueAlerted(ctx context.Context, tenant, invoiceID string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx,
		`UPDATE supplier_invoices SET last_overdue_alert_at = NOW() WHERE id = $1`, invoiceID)
	return err
}

// GetStationManagers returns user IDs of managers to notify for an invoice's station.
// If stationID is set, returns the station_manager of that station plus org_admin + super_admin.
// Otherwise returns org_admin + super_admin only.
func (r *Repository) GetStationManagers(ctx context.Context, tenant string, stationID *string) ([]string, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var rows pgx.Rows
	if stationID != nil {
		rows, err = conn.Query(ctx, `
			SELECT id FROM users
			WHERE is_active = true
			  AND (
			    (role = 'station_manager' AND scope_id = $1)
			    OR role IN ('org_admin','super_admin')
			  )`, *stationID)
	} else {
		rows, err = conn.Query(ctx, `
			SELECT id FROM users
			WHERE is_active = true
			  AND role IN ('org_admin','super_admin')`)
	}
	if err != nil {
		return nil, fmt.Errorf("get station managers: %w", err)
	}
	defer rows.Close()

	var userIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, id)
	}
	return userIDs, rows.Err()
}

// ─── Tenant list (public schema) ──────────────────────────────────────────────

// GetActiveTenants returns the slugs of all active tenants from the public schema.
// Used by the background worker to iterate across tenants.
func (r *Repository) GetActiveTenants(ctx context.Context) []string {
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return nil
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `SELECT slug FROM public.tenants WHERE is_active = true`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var slugs []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			continue
		}
		slugs = append(slugs, s)
	}
	return slugs
}
