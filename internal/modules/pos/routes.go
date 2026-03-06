package pos

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts POS routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	r.Route("/pos", func(r chi.Router) {
		r.Get("/sales", h.ListSales)
		r.Post("/sales", h.CreateSale)
		r.Get("/sales/{txID}", h.GetSale)
		r.Post("/sales/{txID}/void", h.VoidSale)
		r.Post("/sales/{txID}/receipt", h.ReprintReceipt)
		r.Post("/drive-offs", h.CreateDriveOff)
	})
}
