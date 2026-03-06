package pos

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/middleware"
	"fuel-erp/internal/modules/fleet"
	"fuel-erp/internal/response"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// ─── Create sale ──────────────────────────────────────────────────────────────

func (h *Handler) CreateSale(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateSaleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ShiftID == "" || req.NozzleID == "" || req.FuelProduct == "" {
		response.Error(w, http.StatusBadRequest, "shift_id, nozzle_id and fuel_product are required")
		return
	}
	if req.QuantityLitres <= 0 || req.UnitPrice <= 0 {
		response.Error(w, http.StatusBadRequest, "quantity_litres and unit_price must be positive")
		return
	}

	sale, err := h.repo.CreateSale(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		if errors.Is(err, fleet.ErrAccountSuspended) {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, fleet.ErrCreditLimitExceeded) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if errors.Is(err, fleet.ErrVehicleFuelMismatch) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if errors.Is(err, fleet.ErrVehicleTxLimit) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("create sale")
		response.Error(w, http.StatusInternalServerError, "failed to create sale")
		return
	}
	response.JSON(w, http.StatusCreated, sale)
}

// ─── List sales ───────────────────────────────────────────────────────────────

func (h *Handler) ListSales(w http.ResponseWriter, r *http.Request) {
	tenant  := middleware.TenantFromCtx(r.Context())
	shiftID := r.URL.Query().Get("shift_id")
	if shiftID == "" {
		response.Error(w, http.StatusBadRequest, "shift_id query parameter is required")
		return
	}

	sales, err := h.repo.ListSales(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shift_id", shiftID).Msg("list sales")
		response.Error(w, http.StatusInternalServerError, "failed to list sales")
		return
	}
	if sales == nil {
		sales = []Sale{}
	}
	response.JSON(w, http.StatusOK, sales)
}

// ─── Get sale ─────────────────────────────────────────────────────────────────

func (h *Handler) GetSale(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "txID")

	sale, err := h.repo.GetSale(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get sale")
		response.Error(w, http.StatusInternalServerError, "failed to get sale")
		return
	}
	if sale == nil {
		response.Error(w, http.StatusNotFound, "sale not found")
		return
	}
	response.JSON(w, http.StatusOK, sale)
}

// ─── Void sale ────────────────────────────────────────────────────────────────

func (h *Handler) VoidSale(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "txID")
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req VoidSaleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Reason == "" {
		response.Error(w, http.StatusBadRequest, "reason is required to void a sale")
		return
	}

	sale, err := h.repo.VoidSale(r.Context(), tenant, id, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("void sale")
		response.Error(w, http.StatusInternalServerError, "failed to void sale")
		return
	}
	if sale == nil {
		response.Error(w, http.StatusNotFound, "sale not found or already voided")
		return
	}
	response.JSON(w, http.StatusOK, sale)
}

// ─── Reprint receipt ──────────────────────────────────────────────────────────

func (h *Handler) ReprintReceipt(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "txID")

	sale, err := h.repo.GetSale(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("reprint receipt")
		response.Error(w, http.StatusInternalServerError, "failed to fetch sale")
		return
	}
	if sale == nil {
		response.Error(w, http.StatusNotFound, "sale not found")
		return
	}
	// Returns the sale data; the client renders the receipt from it
	response.JSON(w, http.StatusOK, sale)
}

// ─── Drive-off ────────────────────────────────────────────────────────────────

func (h *Handler) CreateDriveOff(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateDriveOffReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ShiftID == "" || req.NozzleID == "" || req.FuelProduct == "" {
		response.Error(w, http.StatusBadRequest, "shift_id, nozzle_id and fuel_product are required")
		return
	}
	if req.QuantityLitres <= 0 || req.UnitPrice <= 0 {
		response.Error(w, http.StatusBadRequest, "quantity_litres and unit_price must be positive")
		return
	}

	driveOff, err := h.repo.CreateDriveOff(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create drive-off")
		response.Error(w, http.StatusInternalServerError, "failed to record drive-off")
		return
	}
	response.JSON(w, http.StatusCreated, driveOff)
}
