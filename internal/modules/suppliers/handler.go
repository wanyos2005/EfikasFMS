package suppliers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/middleware"
	"fuel-erp/internal/modules/notify"
	"fuel-erp/internal/response"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.Split(fwd, ",")[0]
	}
	return r.RemoteAddr
}

func currentUserID(r *http.Request) string {
	if claims := middleware.ClaimsFromCtx(r.Context()); claims != nil {
		return claims.UserID
	}
	return "system"
}

// ─── Suppliers ────────────────────────────────────────────────────────────────

func (h *Handler) CreateSupplier(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	userID := currentUserID(r)

	var req CreateSupplierReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	s, err := h.repo.CreateSupplier(r.Context(), tenant, req, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create supplier")
		return
	}
	response.JSON(w, http.StatusCreated, s)
}

func (h *Handler) ListSuppliers(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	activeOnly := r.URL.Query().Get("active") == "true"

	suppliers, err := h.repo.ListSuppliers(r.Context(), tenant, activeOnly)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list suppliers")
		return
	}
	response.JSON(w, http.StatusOK, suppliers)
}

func (h *Handler) GetSupplier(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "supplierID")

	s, err := h.repo.GetSupplier(r.Context(), tenant, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "supplier not found")
		return
	}
	response.JSON(w, http.StatusOK, s)
}

func (h *Handler) UpdateSupplier(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "supplierID")
	userID := currentUserID(r)
	ip := clientIP(r)

	var req UpdateSupplierReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	s, err := h.repo.UpdateSupplier(r.Context(), tenant, id, req, userID, ip)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to update supplier")
		return
	}
	response.JSON(w, http.StatusOK, s)
}

// ─── Purchase Orders ──────────────────────────────────────────────────────────

func (h *Handler) CreatePO(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	userID := currentUserID(r)
	ip := clientIP(r)

	var req CreatePOReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Resolve station_id: managers supply it, station_manager/cashier from JWT
	stationID := req.StationID
	if stationID == "" && claims != nil {
		stationID = claims.StationID
	}
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}
	if req.SupplierID == "" {
		response.Error(w, http.StatusBadRequest, "supplier_id is required")
		return
	}
	if len(req.LineItems) == 0 {
		response.Error(w, http.StatusBadRequest, "at least one line item is required")
		return
	}

	po, err := h.repo.CreatePO(r.Context(), tenant, stationID, userID, ip, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create purchase order")
		return
	}
	response.JSON(w, http.StatusCreated, po)
}

func (h *Handler) ListPOs(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	q := r.URL.Query()

	pos, err := h.repo.ListPOs(r.Context(), tenant,
		q.Get("station_id"), q.Get("supplier_id"), q.Get("status"),
		q.Get("from"), q.Get("to"),
	)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list purchase orders")
		return
	}
	response.JSON(w, http.StatusOK, pos)
}

func (h *Handler) GetPO(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "poID")

	po, err := h.repo.GetPO(r.Context(), tenant, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "purchase order not found")
		return
	}
	response.JSON(w, http.StatusOK, po)
}

func (h *Handler) SubmitPO(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "poID")
	userID := currentUserID(r)
	ip := clientIP(r)

	po, err := h.repo.SubmitPO(r.Context(), tenant, id, userID, ip)
	if err != nil {
		if errors.Is(err, ErrPONotDraft) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to submit purchase order")
		return
	}
	response.JSON(w, http.StatusOK, po)
}

func (h *Handler) ApprovePO(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "poID")
	userID := currentUserID(r)
	ip := clientIP(r)

	var req ReviewPOReq
	_ = json.NewDecoder(r.Body).Decode(&req)

	po, err := h.repo.ApprovePO(r.Context(), tenant, id, userID, ip, req.Notes)
	if err != nil {
		if errors.Is(err, ErrPONotSubmitted) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to approve purchase order")
		return
	}
	response.JSON(w, http.StatusOK, po)
}

func (h *Handler) RejectPO(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "poID")
	userID := currentUserID(r)
	ip := clientIP(r)

	var req ReviewPOReq
	_ = json.NewDecoder(r.Body).Decode(&req)

	po, err := h.repo.RejectPO(r.Context(), tenant, id, userID, ip, req.Notes)
	if err != nil {
		if errors.Is(err, ErrPONotSubmitted) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to reject purchase order")
		return
	}
	response.JSON(w, http.StatusOK, po)
}

func (h *Handler) CancelPO(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "poID")
	userID := currentUserID(r)
	ip := clientIP(r)

	po, err := h.repo.CancelPO(r.Context(), tenant, id, userID, ip)
	if err != nil {
		if errors.Is(err, ErrPOCancelled) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if strings.Contains(err.Error(), "can only cancel") {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to cancel purchase order")
		return
	}
	response.JSON(w, http.StatusOK, po)
}

// ─── Supplier Invoices ────────────────────────────────────────────────────────

func (h *Handler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	userID := currentUserID(r)
	ip := clientIP(r)

	var req CreateInvoiceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.SupplierID == "" {
		response.Error(w, http.StatusBadRequest, "supplier_id is required")
		return
	}
	if req.InvoiceNumber == "" {
		response.Error(w, http.StatusBadRequest, "invoice_number is required")
		return
	}
	if req.DueDate == "" {
		response.Error(w, http.StatusBadRequest, "due_date is required")
		return
	}

	inv, err := h.repo.CreateInvoice(r.Context(), tenant, userID, ip, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create invoice")
		return
	}
	response.JSON(w, http.StatusCreated, inv)
}

func (h *Handler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	q := r.URL.Query()

	invoices, err := h.repo.ListInvoices(r.Context(), tenant, q.Get("supplier_id"), q.Get("status"))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list invoices")
		return
	}
	response.JSON(w, http.StatusOK, invoices)
}

func (h *Handler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "invID")

	inv, err := h.repo.GetInvoice(r.Context(), tenant, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "invoice not found")
		return
	}
	response.JSON(w, http.StatusOK, inv)
}

func (h *Handler) RecordPayment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "invID")
	userID := currentUserID(r)
	ip := clientIP(r)

	var req RecordPaymentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount must be greater than zero")
		return
	}

	inv, err := h.repo.RecordPayment(r.Context(), tenant, id, userID, ip, req)
	if err != nil {
		if errors.Is(err, ErrInvAlreadyPaid) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to record payment")
		return
	}

	// Notify the acting user that the payment was recorded (fire-and-forget)
	notify.SendAlert(r.Context(), tenant, userID, notify.AlertPaymentReceived,
		"Supplier Payment Recorded",
		fmt.Sprintf("KES %.2f paid against invoice %s (%s)",
			req.Amount, inv.InvoiceNumber, inv.SupplierName))

	response.JSON(w, http.StatusOK, inv)
}

func (h *Handler) ListPayments(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "invID")

	payments, err := h.repo.ListPayments(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("invoice_id", id).Msg("list payments")
		response.Error(w, http.StatusInternalServerError, "failed to list payments")
		return
	}
	response.JSON(w, http.StatusOK, payments)
}

// ─── Reports ──────────────────────────────────────────────────────────────────

func (h *Handler) OutstandingPOs(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	q := r.URL.Query()

	pos, err := h.repo.GetOutstandingPOs(r.Context(), tenant, q.Get("station_id"), q.Get("supplier_id"))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to get outstanding purchase orders")
		return
	}
	response.JSON(w, http.StatusOK, pos)
}

func (h *Handler) InvoiceAging(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	supplierID := r.URL.Query().Get("supplier_id")

	aging, err := h.repo.GetInvoiceAging(r.Context(), tenant, supplierID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to get invoice aging")
		return
	}
	response.JSON(w, http.StatusOK, aging)
}
