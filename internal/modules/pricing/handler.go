package pricing

import (
	"encoding/json"
	"net/http"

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

// ─── List current prices ──────────────────────────────────────────────────────

func (h *Handler) ListPrices(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := r.URL.Query().Get("station_id")
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id query parameter is required")
		return
	}

	prices, err := h.repo.ListCurrentPrices(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("stationID", stationID).Msg("list prices")
		response.Error(w, http.StatusInternalServerError, "failed to list prices")
		return
	}
	if prices == nil {
		prices = []FuelPrice{}
	}
	response.JSON(w, http.StatusOK, prices)
}

// ─── Set price (immediate) ────────────────────────────────────────────────────

func (h *Handler) SetPrice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req SetPriceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.StationID == "" || req.FuelProduct == "" || req.Price <= 0 {
		response.Error(w, http.StatusBadRequest, "station_id, fuel_product and a positive price are required")
		return
	}

	price, err := h.repo.SetPrice(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("set price")
		response.Error(w, http.StatusInternalServerError, "failed to set price")
		return
	}
	response.JSON(w, http.StatusCreated, price)
}

// ─── Schedule price ───────────────────────────────────────────────────────────

func (h *Handler) SchedulePrice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req SchedulePriceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.StationID == "" || req.FuelProduct == "" || req.Price <= 0 {
		response.Error(w, http.StatusBadRequest, "station_id, fuel_product and a positive price are required")
		return
	}
	if req.EffectiveAt.IsZero() {
		response.Error(w, http.StatusBadRequest, "effective_at is required")
		return
	}

	price, err := h.repo.SchedulePrice(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("schedule price")
		response.Error(w, http.StatusInternalServerError, "failed to schedule price")
		return
	}
	response.JSON(w, http.StatusCreated, price)
}

// ─── Approve price ────────────────────────────────────────────────────────────

func (h *Handler) ApprovePrice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	changeID := chi.URLParam(r, "changeID")
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	price, err := h.repo.ApprovePrice(r.Context(), tenant, changeID, claims.UserID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("changeID", changeID).Msg("approve price")
		response.Error(w, http.StatusInternalServerError, "failed to approve price")
		return
	}
	if price == nil {
		response.Error(w, http.StatusNotFound, "pending price change not found")
		return
	}
	response.JSON(w, http.StatusOK, price)
}
