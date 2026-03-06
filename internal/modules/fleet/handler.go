package fleet

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/middleware"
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

// ─── Fleet accounts ───────────────────────────────────────────────────────────

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req CreateAccountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.CreditLimit < 0 {
		response.Error(w, http.StatusBadRequest, "credit_limit must be non-negative (0 = unlimited)")
		return
	}

	account, err := h.repo.CreateAccount(r.Context(), tenant, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create fleet account")
		response.Error(w, http.StatusInternalServerError, "failed to create fleet account")
		return
	}
	response.JSON(w, http.StatusCreated, account)
}

func (h *Handler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	activeOnly := r.URL.Query().Get("is_active") == "true"

	accounts, err := h.repo.ListAccounts(r.Context(), tenant, activeOnly)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list fleet accounts")
		response.Error(w, http.StatusInternalServerError, "failed to list fleet accounts")
		return
	}
	if accounts == nil {
		accounts = []FleetAccount{}
	}
	response.JSON(w, http.StatusOK, accounts)
}

func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "accountID")

	account, err := h.repo.GetAccount(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get fleet account")
		response.Error(w, http.StatusInternalServerError, "failed to get fleet account")
		return
	}
	if account == nil {
		response.Error(w, http.StatusNotFound, "fleet account not found")
		return
	}
	response.JSON(w, http.StatusOK, account)
}

func (h *Handler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "accountID")

	var req UpdateAccountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	account, err := h.repo.UpdateAccount(r.Context(), tenant, id, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("update fleet account")
		response.Error(w, http.StatusInternalServerError, "failed to update fleet account")
		return
	}
	if account == nil {
		response.Error(w, http.StatusNotFound, "fleet account not found")
		return
	}
	response.JSON(w, http.StatusOK, account)
}

func (h *Handler) SuspendAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "accountID")

	account, err := h.repo.SetSuspended(r.Context(), tenant, id, true, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("suspend fleet account")
		response.Error(w, http.StatusInternalServerError, "failed to suspend fleet account")
		return
	}
	if account == nil {
		response.Error(w, http.StatusNotFound, "fleet account not found")
		return
	}
	response.JSON(w, http.StatusOK, account)
}

func (h *Handler) UnsuspendAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "accountID")

	account, err := h.repo.SetSuspended(r.Context(), tenant, id, false, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("unsuspend fleet account")
		response.Error(w, http.StatusInternalServerError, "failed to unsuspend fleet account")
		return
	}
	if account == nil {
		response.Error(w, http.StatusNotFound, "fleet account not found")
		return
	}
	response.JSON(w, http.StatusOK, account)
}

// ─── Fleet vehicles ───────────────────────────────────────────────────────────

func (h *Handler) CreateVehicle(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	accountID := chi.URLParam(r, "accountID")

	var req CreateVehicleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Registration) == "" {
		response.Error(w, http.StatusBadRequest, "registration is required")
		return
	}

	vehicle, err := h.repo.CreateVehicle(r.Context(), tenant, accountID, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("accountID", accountID).Msg("create fleet vehicle")
		response.Error(w, http.StatusInternalServerError, "failed to create vehicle")
		return
	}
	response.JSON(w, http.StatusCreated, vehicle)
}

func (h *Handler) ListVehicles(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	accountID := chi.URLParam(r, "accountID")

	vehicles, err := h.repo.ListVehicles(r.Context(), tenant, accountID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("accountID", accountID).Msg("list fleet vehicles")
		response.Error(w, http.StatusInternalServerError, "failed to list vehicles")
		return
	}
	if vehicles == nil {
		vehicles = []FleetVehicle{}
	}
	response.JSON(w, http.StatusOK, vehicles)
}

func (h *Handler) UpdateVehicle(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	vehicleID := chi.URLParam(r, "vehicleID")

	var req UpdateVehicleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	vehicle, err := h.repo.UpdateVehicle(r.Context(), tenant, vehicleID, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("vehicleID", vehicleID).Msg("update fleet vehicle")
		response.Error(w, http.StatusInternalServerError, "failed to update vehicle")
		return
	}
	if vehicle == nil {
		response.Error(w, http.StatusNotFound, "vehicle not found")
		return
	}
	response.JSON(w, http.StatusOK, vehicle)
}

func (h *Handler) VerifyVehicle(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req VerifyVehicleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AuthCode == "" {
		response.Error(w, http.StatusBadRequest, "auth_code is required")
		return
	}

	vehicle, err := h.repo.GetVehicleByAuthCode(r.Context(), tenant, req.AuthCode)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("verify fleet vehicle")
		response.Error(w, http.StatusInternalServerError, "failed to verify vehicle")
		return
	}
	if vehicle == nil {
		response.Error(w, http.StatusNotFound, "vehicle not found for this auth code")
		return
	}
	response.JSON(w, http.StatusOK, vehicle)
}

// ─── Fleet invoices ───────────────────────────────────────────────────────────

func (h *Handler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	accountID := chi.URLParam(r, "accountID")

	var req CreateInvoiceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.PeriodFrom == "" || req.PeriodTo == "" || req.DueDate == "" {
		response.Error(w, http.StatusBadRequest, "period_from, period_to and due_date are required")
		return
	}
	if req.TotalAmount <= 0 {
		response.Error(w, http.StatusBadRequest, "total_amount must be positive")
		return
	}

	invoice, err := h.repo.CreateInvoice(r.Context(), tenant, accountID, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("accountID", accountID).Msg("create fleet invoice")
		response.Error(w, http.StatusInternalServerError, "failed to create invoice")
		return
	}
	response.JSON(w, http.StatusCreated, invoice)
}

func (h *Handler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	accountID := chi.URLParam(r, "accountID")
	status := r.URL.Query().Get("status")

	invoices, err := h.repo.ListInvoices(r.Context(), tenant, accountID, status)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("accountID", accountID).Msg("list fleet invoices")
		response.Error(w, http.StatusInternalServerError, "failed to list invoices")
		return
	}
	if invoices == nil {
		invoices = []FleetInvoice{}
	}
	response.JSON(w, http.StatusOK, invoices)
}

func (h *Handler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	invoiceID := chi.URLParam(r, "invoiceID")

	invoice, err := h.repo.GetInvoice(r.Context(), tenant, invoiceID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("invoiceID", invoiceID).Msg("get fleet invoice")
		response.Error(w, http.StatusInternalServerError, "failed to get invoice")
		return
	}
	if invoice == nil {
		response.Error(w, http.StatusNotFound, "invoice not found")
		return
	}
	response.JSON(w, http.StatusOK, invoice)
}

func (h *Handler) RecordPayment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	invoiceID := chi.URLParam(r, "invoiceID")

	var req RecordPaymentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount must be positive")
		return
	}

	payment, err := h.repo.RecordPayment(r.Context(), tenant, invoiceID, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("invoiceID", invoiceID).Msg("record fleet payment")
		response.Error(w, http.StatusInternalServerError, "failed to record payment")
		return
	}
	if payment == nil {
		response.Error(w, http.StatusNotFound, "invoice not found")
		return
	}
	response.JSON(w, http.StatusCreated, payment)
}

// ─── Account statement ────────────────────────────────────────────────────────

func (h *Handler) GetStatement(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	accountID := chi.URLParam(r, "accountID")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	entries, err := h.repo.GetStatement(r.Context(), tenant, accountID, from, to)
	if err != nil {
		if errors.Is(err, ErrAccountSuspended) {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("accountID", accountID).Msg("get statement")
		response.Error(w, http.StatusInternalServerError, "failed to get statement")
		return
	}
	if entries == nil {
		entries = []StatementEntry{}
	}
	response.JSON(w, http.StatusOK, map[string]any{"account_id": accountID, "entries": entries})
}
