package fleet

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts fleet account and credit management routes.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/fleet", func(r chi.Router) {
		// ── Fleet accounts ─────────────────────────────────────────────────────
		r.Post("/accounts", h.CreateAccount)
		r.Get("/accounts", h.ListAccounts) // ?is_active=true

		r.Route("/accounts/{accountID}", func(r chi.Router) {
			r.Get("/", h.GetAccount)
			r.Patch("/", h.UpdateAccount)
			r.Post("/suspend", h.SuspendAccount)
			r.Post("/unsuspend", h.UnsuspendAccount)

			// Vehicles nested under account
			r.Post("/vehicles", h.CreateVehicle)
			r.Get("/vehicles", h.ListVehicles)

			// Invoices nested under account
			r.Post("/invoices", h.CreateInvoice)
			r.Get("/invoices", h.ListInvoices) // ?status=unpaid

			// Account statement (credit sales history)
			r.Get("/statement", h.GetStatement) // ?from=&to=
		})

		// ── Vehicles (direct access) ───────────────────────────────────────────
		r.Patch("/vehicles/{vehicleID}", h.UpdateVehicle)
		r.Post("/vehicles/verify", h.VerifyVehicle) // auth_code lookup for POS

		// ── Invoices (direct access) ───────────────────────────────────────────
		r.Route("/invoices/{invoiceID}", func(r chi.Router) {
			r.Get("/", h.GetInvoice)
			r.Post("/payments", h.RecordPayment)
		})
	})
}
