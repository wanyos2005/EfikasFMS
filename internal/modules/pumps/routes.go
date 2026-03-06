package pumps

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts pump reading and downtime routes onto the protected router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Post("/pumps/{pumpID}/readings", h.CreateReading)
	r.Get("/pumps/{pumpID}/readings", h.ListReadings)
	r.Post("/pumps/{pumpID}/downtime", h.CreateDowntime)
}
