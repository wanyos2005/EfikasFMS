package shop

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts shop routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	// Product categories (global, not tenant-scoped for catalog data)
	r.Get("/shop/categories", h.ListCategories)

	// Products (per-station)
	r.Route("/shop/products", func(r chi.Router) {
		r.Get("/", h.ListProducts)
		r.Post("/", h.CreateProduct)
		r.Get("/{productID}", h.GetProduct)
		r.Patch("/{productID}", h.UpdateProduct)
	})

	// Shop sales (non-fuel POS)
	r.Route("/shop/sales", func(r chi.Router) {
		r.Get("/", h.ListShopSales)
		r.Post("/", h.CreateShopSale)
		r.Get("/{saleID}", h.GetShopSale)
		r.Post("/{saleID}/void", h.VoidShopSale)
	})
}
