package customers

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts customer account, vehicle, ledger and statement routes.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/customers", func(r chi.Router) {

		// ── Categories ─────────────────────────────────────────────────────────
		r.Get("/categories", h.ListCategories)
		r.Post("/categories", h.CreateCategory)

		// ── Customer list & create ─────────────────────────────────────────────
		r.Get("/", h.ListCustomers)   // ?station_id=&status=
		r.Post("/", h.CreateCustomer)

		// ── Per-customer routes ────────────────────────────────────────────────
		r.Route("/{customerID}", func(r chi.Router) {
			r.Get("/", h.GetCustomer)
			r.Patch("/", h.UpdateCustomer)
			r.Post("/suspend", h.SuspendCustomer)
			r.Post("/unsuspend", h.UnsuspendCustomer)

			// Vehicles
			r.Post("/vehicles", h.CreateVehicle)
			r.Get("/vehicles", h.ListVehicles)

			// Ledger — transactions must come before statement to avoid param capture
			r.Get("/transactions", h.ListTransactions)  // ?from=&to=&type=
			r.Post("/payments", h.RecordPayment)
			r.Post("/adjustments", h.RecordAdjustment)

			// Statement (date-range slice of the ledger)
			r.Get("/statement", h.GetStatement) // ?from=&to=
		})

		// ── Vehicles (direct access — used by POS auth code lookup) ───────────
		// Static route BEFORE parameterised /{vehicleID}
		r.Post("/vehicles/verify", h.VerifyVehicle)
		r.Patch("/vehicles/{vehicleID}", h.UpdateVehicle)

		// ── Transactions (direct access — void by transaction ID) ─────────────
		r.Post("/transactions/{txID}/void", h.VoidTransaction)
	})
}
