package shifts

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/middleware"
)

// RegisterRoutes mounts shift and shift-template routes onto the protected router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	// Admin roles allowed to manage shifts (close, reconcile, reopen, assign pumps)
	adminRoles := middleware.RequireRole(
		"station_manager", "branch_manager", "org_admin", "super_admin",
	)

	// Shift operations
	r.Route("/shifts", func(r chi.Router) {
		r.Get("/", h.ListShifts)
		r.With(adminRoles).Post("/", h.OpenShift)
		// Static routes BEFORE parameterised /{shiftID}
		r.With(adminRoles).Get("/staff-debits", h.ListAllStaffDebits)
		r.Get("/{shiftID}", h.GetShift)

		// Close / reopen / reconcile — admins only, not cashiers
		r.With(adminRoles).Post("/{shiftID}/close", h.CloseShift)
		r.With(adminRoles).Post("/{shiftID}/reopen", h.ReopenShift)
		r.With(adminRoles).Post("/{shiftID}/reconcile", h.ReconcileShift)
		r.With(adminRoles).Get("/{shiftID}/reconciliation/prefill", h.GetReconciliationPrefill)

		// Reconciliation result is readable by anyone with shift access
		r.Get("/{shiftID}/reconciliation", h.GetReconciliation)
		// Per-centre transaction detail (for the reconciliation drill-down report)
		r.Get("/{shiftID}/center-detail", h.GetCenterDetail)

		// Nozzle-to-cashier assignments — admins only
		r.With(adminRoles).Get("/{shiftID}/assignments", h.ListAssignments)
		r.With(adminRoles).Post("/{shiftID}/assignments", h.AssignPump)
		r.With(adminRoles).Delete("/{shiftID}/assignments/{assignID}", h.RemoveAssignment)

		// Staff assignments (pump/shop/other) — admins only
		r.With(adminRoles).Get("/{shiftID}/staff", h.ListStaffAssignments)
		r.With(adminRoles).Post("/{shiftID}/staff", h.AddStaffAssignment)
		r.With(adminRoles).Delete("/{shiftID}/staff/{assignID}", h.RemoveStaffAssignment)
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
