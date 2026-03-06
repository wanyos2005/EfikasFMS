// Package notify implements Module 1.9 + Module 2.7: Notifications, Audit Log,
// multi-channel alert dispatch, preferences, suppression, and escalation.
package notify

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/db"
	"fuel-erp/internal/middleware"
	"fuel-erp/internal/response"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// ─── Notifications ────────────────────────────────────────────────────────────

// GET /notify?unread=true&limit=20
func (h *Handler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	unreadOnly := r.URL.Query().Get("unread") == "true"
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}

	notifs, err := h.repo.ListNotifications(r.Context(), tenant, claims.UserID, unreadOnly, limit)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list notifications")
		response.Error(w, http.StatusInternalServerError, "failed to list notifications")
		return
	}
	if notifs == nil {
		notifs = []Notification{}
	}
	response.JSON(w, http.StatusOK, notifs)
}

// POST /notify/{notifID}/read
func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	notifID := chi.URLParam(r, "notifID")

	if err := h.repo.MarkRead(r.Context(), tenant, claims.UserID, notifID); err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("notif_id", notifID).Msg("mark read")
		response.Error(w, http.StatusInternalServerError, "failed to mark notification as read")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /notify/read-all
func (h *Handler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := h.repo.MarkAllRead(r.Context(), tenant, claims.UserID); err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("mark all read")
		response.Error(w, http.StatusInternalServerError, "failed to mark all notifications as read")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /notify  (admin/system use — push a notification to any user)
func (h *Handler) CreateNotification(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateNotificationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.UserID == "" || req.Title == "" || req.Body == "" {
		response.Error(w, http.StatusBadRequest, "user_id, title, and body are required")
		return
	}

	notif, err := h.repo.CreateNotification(r.Context(), tenant, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create notification")
		response.Error(w, http.StatusInternalServerError, "failed to create notification")
		return
	}
	response.JSON(w, http.StatusCreated, notif)
}

// ─── Audit log ────────────────────────────────────────────────────────────────

// GET /audit?entity_type=sale&entity_id=<uuid>&limit=50
func (h *Handler) ListAudit(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	entityType := r.URL.Query().Get("entity_type")
	entityID := r.URL.Query().Get("entity_id")
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}

	entries, err := h.repo.ListAudit(r.Context(), tenant, entityType, entityID, limit)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list audit")
		response.Error(w, http.StatusInternalServerError, "failed to list audit log")
		return
	}
	if entries == nil {
		entries = []AuditEntry{}
	}
	response.JSON(w, http.StatusOK, entries)
}

// ─── Notification preferences ─────────────────────────────────────────────────

// GET /notify/preferences
func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	prefs, err := h.repo.GetPreferences(r.Context(), tenant, claims.UserID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("get preferences")
		response.Error(w, http.StatusInternalServerError, "failed to get preferences")
		return
	}
	response.JSON(w, http.StatusOK, prefs)
}

// PUT /notify/preferences
func (h *Handler) UpsertPreferences(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req UpsertPrefsReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	prefs, err := h.repo.UpsertPreferences(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("upsert preferences")
		response.Error(w, http.StatusInternalServerError, "failed to update preferences")
		return
	}
	response.JSON(w, http.StatusOK, prefs)
}

// ─── Suppression windows ──────────────────────────────────────────────────────

// POST /notify/suppression-windows
func (h *Handler) CreateSuppressionWindow(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateSuppressionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Label == "" {
		response.Error(w, http.StatusBadRequest, "label is required")
		return
	}
	if req.StartsAt == "" || req.EndsAt == "" {
		response.Error(w, http.StatusBadRequest, "starts_at and ends_at are required")
		return
	}

	win, err := h.repo.CreateSuppressionWindow(r.Context(), tenant, req, claims.UserID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create suppression window")
		response.Error(w, http.StatusInternalServerError, "failed to create suppression window")
		return
	}
	response.JSON(w, http.StatusCreated, win)
}

// GET /notify/suppression-windows?station_id=<uuid>
func (h *Handler) ListSuppressionWindows(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := r.URL.Query().Get("station_id")

	windows, err := h.repo.ListSuppressionWindows(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list suppression windows")
		response.Error(w, http.StatusInternalServerError, "failed to list suppression windows")
		return
	}
	if windows == nil {
		windows = []SuppressionWindow{}
	}
	response.JSON(w, http.StatusOK, windows)
}

// DELETE /notify/suppression-windows/{winID}
func (h *Handler) DeleteSuppressionWindow(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "winID")

	if err := h.repo.DeleteSuppressionWindow(r.Context(), tenant, id); err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("win_id", id).Msg("delete suppression window")
		response.Error(w, http.StatusInternalServerError, "failed to delete suppression window")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ─── Escalation ───────────────────────────────────────────────────────────────

// POST /notify/{notifID}/escalate
func (h *Handler) ManualEscalate(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	notifID := chi.URLParam(r, "notifID")

	// Look up the notification owner
	conn, err := db.SetSearchPath(r.Context(), h.repo.pool, tenant)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db error")
		return
	}
	var notifOwner string
	err = conn.QueryRow(r.Context(), `SELECT user_id FROM notifications WHERE id=$1`, notifID).Scan(&notifOwner)
	conn.Release()
	if err != nil {
		response.Error(w, http.StatusNotFound, "notification not found")
		return
	}

	managerID, err := h.repo.FindManagerFor(r.Context(), tenant, notifOwner)
	if err != nil || managerID == nil {
		response.Error(w, http.StatusUnprocessableEntity, "no manager found for escalation")
		return
	}

	if err := h.repo.EscalateNotification(r.Context(), tenant, notifID, *managerID); err != nil {
		log.Error().Err(err).Str("notif_id", notifID).Msg("manual escalate")
		response.Error(w, http.StatusInternalServerError, "failed to escalate notification")
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"escalated":    true,
		"escalated_to": *managerID,
	})
}

// ─── Overdue check ────────────────────────────────────────────────────────────

// POST /notify/alerts/check-overdue
func (h *Handler) CheckOverdueAlerts(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	alertsSent, invoicesChecked := TriggerOverdueCheck(r.Context(), h.repo, tenant)

	response.JSON(w, http.StatusOK, map[string]int{
		"alerts_sent":      alertsSent,
		"invoices_checked": invoicesChecked,
	})
}
