package expenses

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts cash and expense management routes.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	// ── Expense categories ──────────────────────────────────────────────────
	r.Route("/expenses", func(r chi.Router) {
		r.Post("/categories", h.CreateCategory)
		r.Get("/categories", h.ListCategories) // ?active_only=true
		r.Patch("/categories/{catID}", h.UpdateCategory)

		r.Post("/", h.CreateExpense)
		r.Get("/", h.ListExpenses) // ?station_id=&shift_id=&from=&to=&category_id=
		r.Get("/{expID}", h.GetExpense)
	})

	// ── Petty cash, replenishments, deposits, reconciliation ────────────────
	r.Route("/cash", func(r chi.Router) {
		// Petty cash funds
		r.Get("/funds", h.GetFund)           // ?station_id=
		r.Post("/funds", h.InitFund)         // create or upsert
		r.Patch("/funds", h.UpdateFundLimit) // ?station_id=

		// Replenishments
		r.Post("/replenishments", h.RequestReplenishment)
		r.Get("/replenishments", h.ListReplenishments) // ?station_id=&status=
		r.Post("/replenishments/{repID}/approve", h.ApproveReplenishment)
		r.Post("/replenishments/{repID}/reject", h.RejectReplenishment)

		// Bank deposits
		r.Post("/deposits", h.RecordDeposit)
		r.Get("/deposits", h.ListDeposits) // ?station_id=&from=&to=

		// Analytics
		r.Get("/reconciliation", h.GetReconciliation) // ?shift_id=
		r.Get("/movements", h.ListMovements)           // ?station_id=&from=&to=
		r.Get("/summary", h.GetMonthlySummary)         // ?station_id=&month=2026-02
	})
}
