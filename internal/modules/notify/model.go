package notify

import "time"

// ─── Notification ─────────────────────────────────────────────────────────────

type Notification struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	Category       string     `json:"category"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	IsRead         bool       `json:"is_read"`
	Channel        string     `json:"channel"`         // in_app | sms | email
	DeliveryStatus string     `json:"delivery_status"` // delivered | pending | failed | no_credentials
	Attempts       int        `json:"attempts"`
	LastAttemptAt  *time.Time `json:"last_attempt_at,omitempty"`
	Escalated      bool       `json:"escalated"`
	CreatedAt      time.Time  `json:"created_at"`
}

// ─── Audit entry ──────────────────────────────────────────────────────────────

type AuditEntry struct {
	ID         int64      `json:"id"`
	ActorID    *string    `json:"actor_id,omitempty"`
	Action     string     `json:"action"`
	EntityType string     `json:"entity_type"`
	EntityID   string     `json:"entity_id"`
	Payload    *string    `json:"payload,omitempty"` // raw JSON string
	CreatedAt  time.Time  `json:"created_at"`
}

// ─── Notification preferences ─────────────────────────────────────────────────

type NotificationPrefs struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	InApp     bool      `json:"in_app"`
	SMS       bool      `json:"sms"`
	Email     bool      `json:"email"`
	Digest    bool      `json:"digest"`    // batch non-critical into daily email
	Phone     string    `json:"phone,omitempty"`
	EmailAddr string    `json:"email_addr,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ─── Suppression window ───────────────────────────────────────────────────────

type SuppressionWindow struct {
	ID        string    `json:"id"`
	StationID *string   `json:"station_id,omitempty"` // NULL = org-wide
	Label     string    `json:"label"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

// ─── Escalation log ───────────────────────────────────────────────────────────

type NotificationEscalation struct {
	ID             string    `json:"id"`
	NotificationID string    `json:"notification_id"`
	EscalatedTo    string    `json:"escalated_to"`
	Reason         string    `json:"reason"`
	EscalatedAt    time.Time `json:"escalated_at"`
}

// ─── Internal alert types ─────────────────────────────────────────────────────

// OverdueInvoiceAlert holds data for generating an overdue-invoice alert.
// Not exposed directly over HTTP.
type OverdueInvoiceAlert struct {
	InvoiceID     string
	InvoiceNumber string
	SupplierName  string
	BalanceDue    float64
	StationID     *string
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateNotificationReq struct {
	UserID   string `json:"user_id"`
	Category string `json:"category"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

type UpsertPrefsReq struct {
	SMS       *bool  `json:"sms"`
	Email     *bool  `json:"email"`
	Digest    *bool  `json:"digest"`
	Phone     string `json:"phone"`
	EmailAddr string `json:"email_addr"`
}

type CreateSuppressionReq struct {
	StationID string `json:"station_id"` // optional; omit for org-wide
	Label     string `json:"label"`
	StartsAt  string `json:"starts_at"` // RFC3339
	EndsAt    string `json:"ends_at"`   // RFC3339
}
