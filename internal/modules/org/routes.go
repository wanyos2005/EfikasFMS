package org

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/middleware"
)

// RegisterRoutes wires all Module 1.1 routes onto the given router.
// The router passed in is already scoped to /api/v1 with JWT auth applied.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool, pinCost int) {
	repo := NewRepository(pool)
	h := NewHandler(repo, pinCost)

	// ── System routes — super_admin only ─────────────────────────────────────
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireRole("super_admin"))

		r.Route("/system/tenants", func(r chi.Router) {
			r.Get("/", h.ListTenants)
			r.Post("/", h.CreateTenant)
			r.Get("/{slug}", h.GetTenant)
		})

		// Onboard a new tenant + create its first org_admin in one request
		r.Post("/system/onboard", h.OnboardTenant)
	})

	// ── Tenant-scoped routes (X-Tenant header required) ──────────────────────

	// Branches
	r.Route("/branches", func(r chi.Router) {
		r.Get("/", h.ListBranches)
		r.Post("/", h.CreateBranch)
		r.Route("/{branchID}", func(r chi.Router) {
			r.Get("/", h.GetBranch)
			r.Patch("/", h.UpdateBranch)
			// Stations nested under branch
			r.Route("/stations", func(r chi.Router) {
				r.Get("/", h.ListStations)
				r.Post("/", h.CreateStation)
			})
		})
	})

	// Stations — flat list + create (branch_id required in body)
	r.Get("/stations", h.ListAllStations)
	r.Post("/stations", h.CreateStation)

	// Stations (direct access by ID)
	r.Route("/stations/{stationID}", func(r chi.Router) {
		r.Get("/", h.GetStation)
		r.Patch("/", h.UpdateStation)
		// Pumps nested under station
		r.Route("/pumps", func(r chi.Router) {
			r.Get("/", h.ListPumps)
			r.Post("/", h.CreatePump)
		})
		// Nozzles flat list for a station (across all pumps)
		r.Get("/nozzles", h.ListNozzlesByStation)
	})

	// Pumps (direct access by ID)
	r.Route("/pumps/{pumpID}", func(r chi.Router) {
		r.Get("/", h.GetPump)
		r.Patch("/", h.UpdatePump)
		r.Delete("/", h.DeletePump)
		// Nozzles nested under pump
		r.Route("/nozzles", func(r chi.Router) {
			r.Get("/", h.ListNozzles)
			r.Post("/", h.CreateNozzle)
		})
	})

	// Nozzles (direct access by ID)
	r.Route("/nozzles/{nozzleID}", func(r chi.Router) {
		r.Get("/", h.GetNozzle)
		r.Patch("/", h.UpdateNozzle)
	})
}
