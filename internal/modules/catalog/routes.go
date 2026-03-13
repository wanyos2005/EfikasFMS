package catalog

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts product catalog routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	// Product categories
	r.Get("/catalog/categories", h.ListCategories)
	r.Post("/catalog/categories", h.CreateCategory)

	// Products (per-station)
	r.Route("/catalog/products", func(r chi.Router) {
		r.Get("/", h.ListProducts)
		r.Post("/", h.CreateProduct)
		r.Get("/{productID}", h.GetProduct)
		r.Patch("/{productID}", h.UpdateProduct)
	})
}
