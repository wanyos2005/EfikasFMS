package reports

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts reporting routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/reports", func(r chi.Router) {
		// Module 1.8 — Operational Reporting
		r.Get("/shifts/{shiftID}", h.ShiftReport)
		r.Get("/daily", h.DailySales)
		r.Get("/pumps", h.PumpPerformance)
		r.Get("/stock", h.WetStockSummary)
		r.Get("/drive-offs", h.DriveOffs)

		// Module 2.5 — Management & Cross-Station Reporting
		r.Get("/stations/comparison", h.StationComparison)
		r.Get("/stations/ranking", h.StationRanking)
		r.Get("/branch/pl", h.BranchPLHandler)
		r.Get("/org/pl", h.OrgPLHandler)
		r.Get("/product-mix", h.ProductMix)
		r.Get("/fleet/top-customers", h.TopFleetCustomers)
		r.Get("/attendant", h.AttendantPerformance)
		r.Get("/throughput-trend", h.ThroughputTrend)
		r.Get("/shop", h.ShopSalesReport)
		r.Get("/stock/variance-comparison", h.StockVarianceComparison)
	})
}
