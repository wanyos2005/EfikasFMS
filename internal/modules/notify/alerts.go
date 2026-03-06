package notify

// alerts.go — Module 2.7: multi-channel alert dispatch, retry, escalation, digest,
// and overdue-invoice checks. All externally-triggered sends are fire-and-forget.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/config"
	"fuel-erp/internal/db"
)

// ─── Alert type constants ─────────────────────────────────────────────────────

const (
	AlertOverdueInvoice  = "overdue_invoice"
	AlertPaymentReceived = "payment_received"
	AlertPODelivered     = "po_delivered"
)

// ─── Package-level credentials (set via InitAlerts) ──────────────────────────

var (
	alertPool *pgxpool.Pool
	alertCfg  *config.Config
)

// InitAlerts stores the pool and config for use by SendAlert and the worker helpers.
// Must be called from main.go before starting the server.
func InitAlerts(pool *pgxpool.Pool, cfg *config.Config) {
	alertPool = pool
	alertCfg = cfg
}

// ─── SendAlert ────────────────────────────────────────────────────────────────

// SendAlert creates an in-app notification for the user, then attempts SMS and/or
// email delivery based on the user's preferences. Fire-and-forget — does not block
// the caller and never returns an error.
func SendAlert(ctx context.Context, tenant, userID, alertType, title, body string) {
	if alertPool == nil {
		return
	}
	go func() {
		bCtx := context.Background()

		conn, err := db.SetSearchPath(bCtx, alertPool, tenant)
		if err != nil {
			log.Error().Err(err).Str("tenant", tenant).Msg("SendAlert: set search_path")
			return
		}
		defer conn.Release()

		// 1. Create in-app notification
		var notifID string
		err = conn.QueryRow(bCtx, `
			INSERT INTO notifications (user_id, category, title, body, channel, delivery_status)
			VALUES ($1, 'alert', $2, $3, 'in_app', 'delivered')
			RETURNING id`, userID, title, body,
		).Scan(&notifID)
		if err != nil {
			log.Error().Err(err).Str("tenant", tenant).Str("user_id", userID).Msg("SendAlert: insert in_app")
			return
		}

		// 2. Fetch user preferences
		var smsEnabled, emailEnabled, digestEnabled bool
		var prefPhone, prefEmail string
		_ = conn.QueryRow(bCtx, `
			SELECT sms, email, digest,
			       COALESCE(phone,''), COALESCE(email_addr,'')
			FROM notification_preferences
			WHERE user_id = $1`, userID,
		).Scan(&smsEnabled, &emailEnabled, &digestEnabled, &prefPhone, &prefEmail)
		// If no prefs row exists, all booleans stay false — in_app only.

		// 3. SMS
		if smsEnabled && alertCfg != nil {
			phone := prefPhone
			if phone == "" {
				_ = conn.QueryRow(bCtx, `SELECT COALESCE(phone,'') FROM users WHERE id=$1`, userID).Scan(&phone)
			}
			if phone != "" {
				status := sendSMS(phone, body)
				_, _ = conn.Exec(bCtx, `
					INSERT INTO notifications (user_id, category, title, body, channel, delivery_status, attempts, last_attempt_at)
					VALUES ($1,'alert',$2,$3,'sms',$4,1,NOW())`,
					userID, title, body, status)
			}
		}

		// 4. Email
		if emailEnabled && alertCfg != nil {
			addr := prefEmail
			if addr == "" {
				_ = conn.QueryRow(bCtx, `SELECT COALESCE(email,'') FROM users WHERE id=$1`, userID).Scan(&addr)
			}
			if addr != "" {
				if digestEnabled {
					// Leave as pending — worker will batch into daily digest
					_, _ = conn.Exec(bCtx, `
						INSERT INTO notifications (user_id, category, title, body, channel, delivery_status, attempts)
						VALUES ($1,'alert',$2,$3,'email','pending',0)`,
						userID, title, body)
				} else {
					status := sendEmail(addr, title, body)
					_, _ = conn.Exec(bCtx, `
						INSERT INTO notifications (user_id, category, title, body, channel, delivery_status, attempts, last_attempt_at)
						VALUES ($1,'alert',$2,$3,'email',$4,1,NOW())`,
						userID, title, body, status)
				}
			}
		}
	}()
}

// ─── Worker helpers ───────────────────────────────────────────────────────────

// RetryDeliveries retries pending SMS/email notifications for a single tenant.
// Called by the background worker on every tick.
func RetryDeliveries(ctx context.Context, repo *Repository, tenant string) {
	notifs, err := repo.GetPendingDeliveries(ctx, tenant)
	if err != nil || len(notifs) == 0 {
		return
	}

	for _, n := range notifs {
		attempts := n.Attempts + 1
		var status string

		switch n.Channel {
		case "sms":
			// Fetch recipient phone: stored in user's prefs or users table
			phone := recipientPhone(ctx, repo, tenant, n.UserID)
			if phone == "" {
				status = "failed"
			} else {
				status = sendSMS(phone, n.Body)
			}
		case "email":
			addr := recipientEmail(ctx, repo, tenant, n.UserID)
			if addr == "" {
				status = "failed"
			} else {
				status = sendEmail(addr, n.Title, n.Body)
			}
		default:
			continue
		}

		if attempts >= 3 && status == "pending" {
			status = "failed"
		}
		_ = repo.UpdateDeliveryStatus(ctx, tenant, n.ID, status, attempts)
	}
}

// EscalateCritical escalates unread critical notifications older than 4 hours
// to the next manager in the hierarchy. Idempotent.
func EscalateCritical(ctx context.Context, repo *Repository, tenant string) {
	notifs, err := repo.GetUnescalatedCritical(ctx, tenant)
	if err != nil || len(notifs) == 0 {
		return
	}

	for _, n := range notifs {
		managerID, err := repo.FindManagerFor(ctx, tenant, n.UserID)
		if err != nil || managerID == nil {
			continue
		}
		if err := repo.EscalateNotification(ctx, tenant, n.ID, *managerID); err != nil {
			log.Error().Err(err).Str("notif_id", n.ID).Msg("escalate notification")
		}
	}
}

// SendDigests compiles and emails a daily digest for each user who has opted in.
// Should be called once per day at 07:00 UTC by the worker.
func SendDigests(ctx context.Context, repo *Repository, tenant string) {
	if alertCfg == nil || alertCfg.ResendAPIKey == "" {
		return
	}

	userIDs, err := repo.GetUsersWithDigestEnabled(ctx, tenant)
	if err != nil || len(userIDs) == 0 {
		return
	}

	for _, userID := range userIDs {
		notifs, err := repo.GetDigestNotifications(ctx, tenant, userID)
		if err != nil || len(notifs) == 0 {
			continue
		}

		addr, err := repo.GetEmailAddrForDigest(ctx, tenant, userID)
		if err != nil || addr == "" {
			continue
		}

		body := buildDigestBody(notifs)
		status := sendEmail(addr, "Your Daily Fuel ERP Summary", body)
		if status == "delivered" {
			_ = repo.MarkDigestSent(ctx, tenant, userID)
		}
	}
}

// CheckOverdueInvoices alerts station managers about overdue supplier invoices.
// Should be called once per hour by the worker. Returns the number of alerts sent.
func CheckOverdueInvoices(ctx context.Context, repo *Repository, tenant string) int {
	overdue, err := repo.GetOverdueInvoicesForAlert(ctx, tenant)
	if err != nil || len(overdue) == 0 {
		return 0
	}

	sent := 0
	for _, inv := range overdue {
		managers, err := repo.GetStationManagers(ctx, tenant, inv.StationID)
		if err != nil {
			continue
		}
		alertTitle := "Overdue Supplier Invoice"
		alertBody := fmt.Sprintf(
			"Invoice %s from %s is overdue. Balance due: %.2f",
			inv.InvoiceNumber, inv.SupplierName, inv.BalanceDue,
		)
		for _, mgr := range managers {
			SendAlert(ctx, tenant, mgr, AlertOverdueInvoice, alertTitle, alertBody)
			sent++
		}
		_ = repo.MarkOverdueAlerted(ctx, tenant, inv.InvoiceID)
	}
	return sent
}

// ─── HTTP handler support ─────────────────────────────────────────────────────

// TriggerOverdueCheck is called from the HTTP handler for POST /notify/alerts/check-overdue.
// It returns counts for the response body.
func TriggerOverdueCheck(ctx context.Context, repo *Repository, tenant string) (alertsSent, invoicesChecked int) {
	overdue, err := repo.GetOverdueInvoicesForAlert(ctx, tenant)
	if err != nil {
		return 0, 0
	}
	invoicesChecked = len(overdue)
	if invoicesChecked == 0 {
		return 0, 0
	}

	for _, inv := range overdue {
		managers, err := repo.GetStationManagers(ctx, tenant, inv.StationID)
		if err != nil {
			continue
		}
		alertTitle := "Overdue Supplier Invoice"
		alertBody := fmt.Sprintf(
			"Invoice %s from %s is overdue. Balance due: %.2f",
			inv.InvoiceNumber, inv.SupplierName, inv.BalanceDue,
		)
		for _, mgr := range managers {
			SendAlert(ctx, tenant, mgr, AlertOverdueInvoice, alertTitle, alertBody)
			alertsSent++
		}
		_ = repo.MarkOverdueAlerted(ctx, tenant, inv.InvoiceID)
	}
	return alertsSent, invoicesChecked
}

// ─── Private helpers ──────────────────────────────────────────────────────────

func recipientPhone(ctx context.Context, repo *Repository, tenant, userID string) string {
	prefs, err := repo.GetPreferences(ctx, tenant, userID)
	if err != nil {
		return ""
	}
	if prefs.Phone != "" {
		return prefs.Phone
	}
	// Fall back to users table
	conn, err := db.SetSearchPath(ctx, repo.pool, tenant)
	if err != nil {
		return ""
	}
	defer conn.Release()
	var phone string
	_ = conn.QueryRow(ctx, `SELECT COALESCE(phone,'') FROM users WHERE id=$1`, userID).Scan(&phone)
	return phone
}

func recipientEmail(ctx context.Context, repo *Repository, tenant, userID string) string {
	prefs, err := repo.GetPreferences(ctx, tenant, userID)
	if err != nil {
		return ""
	}
	if prefs.EmailAddr != "" {
		return prefs.EmailAddr
	}
	conn, err := db.SetSearchPath(ctx, repo.pool, tenant)
	if err != nil {
		return ""
	}
	defer conn.Release()
	var addr string
	_ = conn.QueryRow(ctx, `SELECT COALESCE(email,'') FROM users WHERE id=$1`, userID).Scan(&addr)
	return addr
}

func buildDigestBody(notifs []Notification) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("You have %d unread notification(s):\n\n", len(notifs)))
	for i, n := range notifs {
		sb.WriteString(fmt.Sprintf("%d. [%s] %s\n   %s\n   %s\n\n",
			i+1, n.Category, n.Title, n.Body,
			n.CreatedAt.Format(time.RFC3339)))
	}
	return sb.String()
}

// ─── sendSMS — Africa's Talking ───────────────────────────────────────────────

// sendSMS sends a message via Africa's Talking API.
// Returns "delivered", "failed", or "no_credentials".
func sendSMS(phone, body string) string {
	if alertCfg == nil || alertCfg.ATAPIKey == "" || alertCfg.ATUsername == "" {
		return "no_credentials"
	}

	form := url.Values{}
	form.Set("username", alertCfg.ATUsername)
	form.Set("to", phone)
	form.Set("message", body)
	if alertCfg.ATSenderID != "" {
		form.Set("from", alertCfg.ATSenderID)
	}

	req, err := http.NewRequest("POST",
		"https://api.africastalking.com/version1/messaging",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "failed"
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("apiKey", alertCfg.ATAPIKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Warn().Err(err).Str("phone", phone).Msg("SMS send failed")
		return "failed"
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "delivered"
	}
	log.Warn().Int("status", resp.StatusCode).Str("phone", phone).Msg("SMS non-2xx response")
	return "failed"
}

// ─── sendEmail — Resend.com ───────────────────────────────────────────────────

// sendEmail sends an email via Resend.com API.
// Returns "delivered", "failed", or "no_credentials".
func sendEmail(toAddr, subject, body string) string {
	if alertCfg == nil || alertCfg.ResendAPIKey == "" || alertCfg.EmailFromAddr == "" {
		return "no_credentials"
	}

	from := alertCfg.EmailFromAddr
	if alertCfg.EmailFromName != "" {
		from = alertCfg.EmailFromName + " <" + alertCfg.EmailFromAddr + ">"
	}

	payload := map[string]interface{}{
		"from":    from,
		"to":      []string{toAddr},
		"subject": subject,
		"text":    body,
	}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "failed"
	}

	req, err := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewReader(jsonData))
	if err != nil {
		return "failed"
	}
	req.Header.Set("Authorization", "Bearer "+alertCfg.ResendAPIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Warn().Err(err).Str("to", toAddr).Msg("email send failed")
		return "failed"
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "delivered"
	}
	log.Warn().Int("status", resp.StatusCode).Str("to", toAddr).Msg("email non-2xx response")
	return "failed"
}
