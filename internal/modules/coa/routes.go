package coa

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/middleware"
)

func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	adminRoles := middleware.RequireRole("station_manager", "branch_manager", "org_admin", "super_admin")

	r.Route("/coa", func(r chi.Router) {
		r.Get("/", h.ListAccounts)               // any authenticated user
		r.Get("/{id}", h.GetAccount)             // any authenticated user
		r.With(adminRoles).Post("/", h.CreateAccount)
		r.With(adminRoles).Patch("/{id}", h.UpdateAccount)
		r.With(adminRoles).Delete("/{id}", h.DeleteAccount)
	})
}
