package notify

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts notification, audit, preferences, suppression, and escalation
// routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	// Notifications (per-user inbox)
	r.Route("/notify", func(r chi.Router) {
		// ── Static routes FIRST (before parameterised /{notifID}) ──

		// Preferences
		r.Get("/preferences", h.GetPreferences)
		r.Put("/preferences", h.UpsertPreferences)

		// Suppression windows
		r.Route("/suppression-windows", func(r chi.Router) {
			r.Post("/", h.CreateSuppressionWindow)
			r.Get("/", h.ListSuppressionWindows)
			r.Delete("/{winID}", h.DeleteSuppressionWindow)
		})

		// Alert triggers
		r.Route("/alerts", func(r chi.Router) {
			r.Post("/check-overdue", h.CheckOverdueAlerts)
		})

		// Existing notifications CRUD
		r.Get("/", h.ListNotifications)
		r.Post("/", h.CreateNotification)
		r.Post("/read-all", h.MarkAllRead)

		// ── Parameterised routes LAST ──
		r.Post("/{notifID}/read", h.MarkRead)
		r.Post("/{notifID}/escalate", h.ManualEscalate)
	})

	// Audit log (read-only; managers / super_admin)
	r.Get("/audit", h.ListAudit)
}
