package financials

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts financial management routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/financials", func(r chi.Router) {
		// P&L statement
		r.Get("/pl", h.GetStationPL)

		// Outstanding debtors (org-level)
		r.Get("/debtors", h.GetDebtors)

		// Cash collected vs revenue billed
		r.Get("/cash-vs-billed", h.GetCashVsBilled)

		// CSV journal export
		r.Get("/export", h.ExportPLCSV)

		// Period locking
		r.Post("/periods/lock", h.LockPeriod)
		r.Get("/periods", h.ListPeriods)
	})
}
