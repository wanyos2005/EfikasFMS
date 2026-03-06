package users

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/middleware"
)

// RegisterRoutes mounts all user and auth routes onto the /api/v1 router.
// It creates its own auth (no-JWT) and protected (JWT-required) sub-groups internally.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool, maxAttempts, pinCost int) {
	repo := NewRepository(pool)
	h := NewHandler(repo, maxAttempts, pinCost)

	// Auth routes — no JWT required
	r.Post("/auth/login", h.Login)
	r.Post("/auth/pin-login", h.PINLogin)

	// Bootstrap — no JWT required; self-locks after first use
	r.Post("/bootstrap", h.Bootstrap)

	// User CRUD and self-service — JWT required
	r.Group(func(r chi.Router) {
		r.Use(middleware.Authenticate)

		r.Route("/users", func(r chi.Router) {
			r.Get("/", h.ListUsers)
			r.Post("/", h.CreateUser)
			r.Get("/{userID}", h.GetUser)
			r.Patch("/{userID}", h.UpdateUser)
			r.Delete("/{userID}", h.DeactivateUser)
		})

		r.Post("/me/password", h.ChangePassword)
		r.Post("/me/pin", h.ChangePIN)
	})
}
