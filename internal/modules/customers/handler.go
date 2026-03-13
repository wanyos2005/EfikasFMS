package customers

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

// ─── Customer categories ──────────────────────────────────────────────────────

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req CreateCategoryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	cat, err := h.repo.CreateCategory(r.Context(), tenant, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create customer category")
		response.Error(w, http.StatusInternalServerError, "failed to create category")
		return
	}
	response.JSON(w, http.StatusCreated, cat)
}

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	cats, err := h.repo.ListCategories(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list customer categories")
		response.Error(w, http.StatusInternalServerError, "failed to list categories")
		return
	}
	if cats == nil {
		cats = []CustomerCategory{}
	}
	response.JSON(w, http.StatusOK, cats)
}

// ─── Customers ────────────────────────────────────────────────────────────────

func (h *Handler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req CreateCustomerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.CategoryID == "" {
		response.Error(w, http.StatusBadRequest, "category_id is required")
		return
	}
	if req.StationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}
	if req.CreditLimit < 0 {
		response.Error(w, http.StatusBadRequest, "credit_limit must be non-negative (0 = no credit)")
		return
	}

	customer, err := h.repo.CreateCustomer(r.Context(), tenant, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create customer")
		response.Error(w, http.StatusInternalServerError, "failed to create customer")
		return
	}
	response.JSON(w, http.StatusCreated, customer)
}

func (h *Handler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := r.URL.Query().Get("station_id")
	status := r.URL.Query().Get("status")

	customers, err := h.repo.ListCustomers(r.Context(), tenant, stationID, status)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list customers")
		response.Error(w, http.StatusInternalServerError, "failed to list customers")
		return
	}
	if customers == nil {
		customers = []Customer{}
	}
	response.JSON(w, http.StatusOK, customers)
}

func (h *Handler) GetCustomer(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "customerID")

	customer, err := h.repo.GetCustomer(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get customer")
		response.Error(w, http.StatusInternalServerError, "failed to get customer")
		return
	}
	if customer == nil {
		response.Error(w, http.StatusNotFound, "customer not found")
		return
	}
	response.JSON(w, http.StatusOK, customer)
}

func (h *Handler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "customerID")

	var req UpdateCustomerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	customer, err := h.repo.UpdateCustomer(r.Context(), tenant, id, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("update customer")
		response.Error(w, http.StatusInternalServerError, "failed to update customer")
		return
	}
	if customer == nil {
		response.Error(w, http.StatusNotFound, "customer not found")
		return
	}
	response.JSON(w, http.StatusOK, customer)
}

func (h *Handler) SuspendCustomer(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "customerID")

	customer, err := h.repo.SetSuspended(r.Context(), tenant, id, true, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("suspend customer")
		response.Error(w, http.StatusInternalServerError, "failed to suspend customer")
		return
	}
	if customer == nil {
		response.Error(w, http.StatusNotFound, "customer not found")
		return
	}
	response.JSON(w, http.StatusOK, customer)
}

func (h *Handler) UnsuspendCustomer(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "customerID")

	customer, err := h.repo.SetSuspended(r.Context(), tenant, id, false, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("unsuspend customer")
		response.Error(w, http.StatusInternalServerError, "failed to unsuspend customer")
		return
	}
	if customer == nil {
		response.Error(w, http.StatusNotFound, "customer not found")
		return
	}
	response.JSON(w, http.StatusOK, customer)
}

// ─── Customer vehicles ────────────────────────────────────────────────────────

func (h *Handler) CreateVehicle(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	customerID := chi.URLParam(r, "customerID")

	var req CreateVehicleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Registration) == "" {
		response.Error(w, http.StatusBadRequest, "registration is required")
		return
	}

	vehicle, err := h.repo.CreateVehicle(r.Context(), tenant, customerID, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("customerID", customerID).Msg("create customer vehicle")
		response.Error(w, http.StatusInternalServerError, "failed to create vehicle")
		return
	}
	response.JSON(w, http.StatusCreated, vehicle)
}

func (h *Handler) ListVehicles(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	customerID := chi.URLParam(r, "customerID")

	vehicles, err := h.repo.ListVehicles(r.Context(), tenant, customerID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("customerID", customerID).Msg("list customer vehicles")
		response.Error(w, http.StatusInternalServerError, "failed to list vehicles")
		return
	}
	if vehicles == nil {
		vehicles = []CustomerVehicle{}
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
		log.Error().Err(err).Str("tenant", tenant).Str("vehicleID", vehicleID).Msg("update customer vehicle")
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
		log.Error().Err(err).Str("tenant", tenant).Msg("verify customer vehicle")
		response.Error(w, http.StatusInternalServerError, "failed to verify vehicle")
		return
	}
	if vehicle == nil {
		response.Error(w, http.StatusNotFound, "vehicle not found for this auth code")
		return
	}
	response.JSON(w, http.StatusOK, vehicle)
}

// ─── Transaction ledger ───────────────────────────────────────────────────────

func (h *Handler) RecordPayment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	customerID := chi.URLParam(r, "customerID")

	var req RecordPaymentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount must be positive")
		return
	}

	payment, err := h.repo.RecordPayment(r.Context(), tenant, customerID, req, currentUserID(r), clientIP(r))
	if err != nil {
		if errors.Is(err, ErrCustomerNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("customerID", customerID).Msg("record customer payment")
		response.Error(w, http.StatusInternalServerError, "failed to record payment")
		return
	}
	response.JSON(w, http.StatusCreated, payment)
}

func (h *Handler) RecordAdjustment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	customerID := chi.URLParam(r, "customerID")

	var req RecordAdjustmentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount must be positive")
		return
	}
	dir := strings.ToLower(req.Direction)
	if dir != "debit" && dir != "credit" {
		response.Error(w, http.StatusBadRequest, "direction must be 'debit' or 'credit'")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		response.Error(w, http.StatusBadRequest, "reason is required")
		return
	}

	tx, err := h.repo.RecordAdjustment(r.Context(), tenant, customerID, req, currentUserID(r), clientIP(r))
	if err != nil {
		if errors.Is(err, ErrCustomerNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, ErrCustomerSuspended) {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("customerID", customerID).Msg("record adjustment")
		response.Error(w, http.StatusInternalServerError, "failed to record adjustment")
		return
	}
	response.JSON(w, http.StatusCreated, tx)
}

func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	customerID := chi.URLParam(r, "customerID")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	entryType := r.URL.Query().Get("type")

	txs, err := h.repo.ListTransactions(r.Context(), tenant, customerID, from, to, entryType)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("customerID", customerID).Msg("list transactions")
		response.Error(w, http.StatusInternalServerError, "failed to list transactions")
		return
	}
	if txs == nil {
		txs = []CustomerTransaction{}
	}
	response.JSON(w, http.StatusOK, txs)
}

func (h *Handler) VoidTransaction(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	txID := chi.URLParam(r, "txID")

	var req VoidTransactionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		response.Error(w, http.StatusBadRequest, "reason is required")
		return
	}

	reversal, err := h.repo.VoidTransaction(r.Context(), tenant, txID, req, currentUserID(r), clientIP(r))
	if err != nil {
		if errors.Is(err, ErrTransactionNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, ErrAlreadyVoided) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if errors.Is(err, ErrCustomerSuspended) {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("txID", txID).Msg("void transaction")
		response.Error(w, http.StatusInternalServerError, "failed to void transaction")
		return
	}
	response.JSON(w, http.StatusCreated, reversal)
}

// ─── Statement ────────────────────────────────────────────────────────────────

func (h *Handler) GetStatement(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	customerID := chi.URLParam(r, "customerID")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	stmt, err := h.repo.GetStatement(r.Context(), tenant, customerID, from, to)
	if err != nil {
		if errors.Is(err, ErrCustomerNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("customerID", customerID).Msg("get customer statement")
		response.Error(w, http.StatusInternalServerError, "failed to get statement")
		return
	}
	response.JSON(w, http.StatusOK, stmt)
}
