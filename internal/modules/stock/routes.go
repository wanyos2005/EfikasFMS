package stock

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts stock routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/stock", func(r chi.Router) {
		// Tanks
		r.Get("/tanks", h.ListTanks)
		r.Post("/tanks", h.CreateTank)

		// Dips
		r.Get("/tanks/{tankID}/dips", h.ListDips)
		r.Post("/tanks/{tankID}/dips", h.CreateDip)

		// Deliveries
		r.Get("/deliveries", h.ListDeliveries)
		r.Post("/deliveries", h.CreateDelivery)
		r.Patch("/deliveries/{delivID}/cost", h.UpdateDeliveryCostPrice)
	})
}
