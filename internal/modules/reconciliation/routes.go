package reconciliation

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts wet stock reconciliation routes.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/reconciliation", func(r chi.Router) {
		// Analytics — register static paths before the {recID} parameter
		r.Get("/theoretical", h.GetTheoreticalStock)           // ?tank_id=&from=&to=
		r.Get("/variance-trend", h.GetVarianceTrend)           // ?tank_id=&months=12
		r.Get("/supplier-performance", h.GetSupplierPerformance) // ?station_id=&from=&to=
		r.Get("/ytd-cost", h.GetYTDShrinkageCost)              // ?station_id=&year=2026

		// CRUD + workflow
		r.Post("/", h.CreateReconciliation)
		r.Get("/", h.ListReconciliations) // ?station_id=&tank_id=&status=&from=&to=

		r.Route("/{recID}", func(r chi.Router) {
			r.Get("/", h.GetReconciliation)
			r.Post("/submit", h.SubmitReconciliation)
			r.Post("/approve", h.ApproveReconciliation)
			r.Post("/reject", h.RejectReconciliation)
			r.Post("/shrinkage", h.AddShrinkageAllocation)
		})
	})
}
