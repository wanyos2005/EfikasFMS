package suppliers

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRoutes mounts supplier & purchase order routes onto the protected (JWT-required) router.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	repo := NewRepository(pool)
	h := NewHandler(repo)

	// Suppliers
	r.Route("/suppliers", func(r chi.Router) {
		r.Post("/", h.CreateSupplier)
		r.Get("/", h.ListSuppliers)
		r.Get("/{supplierID}", h.GetSupplier)
		r.Patch("/{supplierID}", h.UpdateSupplier)
	})

	// Purchase Orders — static report routes BEFORE parameterised /{poID}
	r.Route("/purchase-orders", func(r chi.Router) {
		r.Get("/reports/outstanding", h.OutstandingPOs)

		r.Post("/", h.CreatePO)
		r.Get("/", h.ListPOs)
		r.Get("/{poID}", h.GetPO)
		r.Post("/{poID}/submit", h.SubmitPO)
		r.Post("/{poID}/approve", h.ApprovePO)
		r.Post("/{poID}/reject", h.RejectPO)
		r.Post("/{poID}/cancel", h.CancelPO)
	})

	// Supplier Invoices — static report routes BEFORE parameterised /{invID}
	r.Route("/supplier-invoices", func(r chi.Router) {
		r.Get("/reports/aging", h.InvoiceAging)

		r.Post("/", h.CreateInvoice)
		r.Get("/", h.ListInvoices)
		r.Get("/{invID}", h.GetInvoice)
		r.Get("/{invID}/payments", h.ListPayments)
		r.Post("/{invID}/pay", h.RecordPayment)
	})
}
