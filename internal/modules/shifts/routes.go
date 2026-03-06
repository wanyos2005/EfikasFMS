package shifts

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts shift and shift-template routes onto the protected router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	// Shift operations
	r.Route("/shifts", func(r chi.Router) {
		r.Get("/", h.ListShifts)
		r.Post("/", h.OpenShift)
		r.Get("/{shiftID}", h.GetShift)
		r.Post("/{shiftID}/close", h.CloseShift)
		r.Post("/{shiftID}/reopen", h.ReopenShift)
		// Nozzle-to-cashier assignments for this shift
		r.Get("/{shiftID}/assignments", h.ListAssignments)
		r.Post("/{shiftID}/assignments", h.AssignPump)
		r.Delete("/{shiftID}/assignments/{assignID}", h.RemoveAssignment)
	})

	// Shift template management (org/branch admin: configure shift patterns per station)
	r.Route("/shift-templates", func(r chi.Router) {
		r.Get("/", h.ListTemplates)
		r.Post("/", h.CreateTemplate)
		r.Get("/{templateID}", h.GetTemplate)
		r.Patch("/{templateID}", h.UpdateTemplate)
		r.Delete("/{templateID}", h.DeleteTemplate)
	})
}
