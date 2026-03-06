package pricing

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts pricing routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/pricing", func(r chi.Router) {
		r.Get("/", h.ListPrices)
		r.Post("/", h.SetPrice)
		r.Post("/schedule", h.SchedulePrice)
		r.Post("/approve/{changeID}", h.ApprovePrice)
	})
}
