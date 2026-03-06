package reconciliation

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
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

func resolveStation(fromParam, fromJWT string) string {
	if fromParam != "" {
		return fromParam
	}
	return fromJWT
}

// ─── Theoretical stock (on-demand) ───────────────────────────────────────────

func (h *Handler) GetTheoreticalStock(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	tankID := r.URL.Query().Get("tank_id")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	if tankID == "" || from == "" || to == "" {
		response.Error(w, http.StatusBadRequest, "tank_id, from, and to are required")
		return
	}

	result, err := h.repo.ComputeTheoretical(r.Context(), tenant, tankID, from, to)
	if err != nil {
		if errors.Is(err, ErrNoOpeningDip) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("compute theoretical stock")
		response.Error(w, http.StatusInternalServerError, "failed to compute theoretical stock")
		return
	}
	response.JSON(w, http.StatusOK, result)
}

// ─── Reconciliation CRUD ──────────────────────────────────────────────────────

func (h *Handler) CreateReconciliation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateReconReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.TankID == "" || req.PeriodStart == "" || req.PeriodEnd == "" {
		response.Error(w, http.StatusBadRequest, "tank_id, period_start, and period_end are required")
		return
	}

	rec, err := h.repo.CreateReconciliation(r.Context(), tenant, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		if errors.Is(err, ErrNoOpeningDip) {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("create reconciliation")
		response.Error(w, http.StatusInternalServerError, "failed to create reconciliation")
		return
	}
	response.JSON(w, http.StatusCreated, rec)
}

func (h *Handler) ListReconciliations(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	tankID := r.URL.Query().Get("tank_id")
	status := r.URL.Query().Get("status")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	list, err := h.repo.ListReconciliations(r.Context(), tenant, stationID, tankID, status, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list reconciliations")
		response.Error(w, http.StatusInternalServerError, "failed to list reconciliations")
		return
	}
	if list == nil {
		list = []StockReconciliation{}
	}
	response.JSON(w, http.StatusOK, list)
}

func (h *Handler) GetReconciliation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "recID")

	rec, err := h.repo.GetReconciliation(r.Context(), tenant, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "reconciliation not found")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("get reconciliation")
		response.Error(w, http.StatusInternalServerError, "failed to get reconciliation")
		return
	}
	response.JSON(w, http.StatusOK, rec)
}

// ─── Workflow transitions ─────────────────────────────────────────────────────

func (h *Handler) SubmitReconciliation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := chi.URLParam(r, "recID")

	rec, err := h.repo.SubmitReconciliation(r.Context(), tenant, id, claims.UserID, r.RemoteAddr)
	if err != nil {
		if errors.Is(err, ErrReconciliationNotDraft) {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "reconciliation not found")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("submit reconciliation")
		response.Error(w, http.StatusInternalServerError, "failed to submit reconciliation")
		return
	}
	response.JSON(w, http.StatusOK, rec)
}

func (h *Handler) ApproveReconciliation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := chi.URLParam(r, "recID")

	var req ReviewReconReq
	_ = json.NewDecoder(r.Body).Decode(&req) // notes optional

	rec, err := h.repo.ApproveReconciliation(r.Context(), tenant, id, claims.UserID, req.Notes, r.RemoteAddr)
	if err != nil {
		if errors.Is(err, ErrReconciliationNotSubmitted) {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "reconciliation not found")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("approve reconciliation")
		response.Error(w, http.StatusInternalServerError, "failed to approve reconciliation")
		return
	}
	response.JSON(w, http.StatusOK, rec)
}

func (h *Handler) RejectReconciliation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := chi.URLParam(r, "recID")

	var req ReviewReconReq
	_ = json.NewDecoder(r.Body).Decode(&req) // notes optional

	rec, err := h.repo.RejectReconciliation(r.Context(), tenant, id, claims.UserID, req.Notes, r.RemoteAddr)
	if err != nil {
		if errors.Is(err, ErrReconciliationNotSubmitted) {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "reconciliation not found")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("reject reconciliation")
		response.Error(w, http.StatusInternalServerError, "failed to reject reconciliation")
		return
	}
	response.JSON(w, http.StatusOK, rec)
}

// ─── Shrinkage allocations ────────────────────────────────────────────────────

func (h *Handler) AddShrinkageAllocation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	reconciliationID := chi.URLParam(r, "recID")

	var req AddShrinkageReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	valid := map[string]bool{"evaporation": true, "measurement_error": true, "theft": true, "other": true}
	if !valid[req.Category] {
		response.Error(w, http.StatusBadRequest, "category must be one of: evaporation, measurement_error, theft, other")
		return
	}
	if req.Litres < 0 {
		response.Error(w, http.StatusBadRequest, "litres must be non-negative")
		return
	}

	alloc, err := h.repo.AddShrinkageAllocation(r.Context(), tenant, reconciliationID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("add shrinkage allocation")
		response.Error(w, http.StatusInternalServerError, "failed to add shrinkage allocation")
		return
	}
	response.JSON(w, http.StatusCreated, alloc)
}

// ─── Analytics ────────────────────────────────────────────────────────────────

func (h *Handler) GetVarianceTrend(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	tankID := r.URL.Query().Get("tank_id")
	if tankID == "" {
		response.Error(w, http.StatusBadRequest, "tank_id is required")
		return
	}

	months := 12
	if v := r.URL.Query().Get("months"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			months = n
		}
	}

	trend, err := h.repo.GetVarianceTrend(r.Context(), tenant, tankID, months)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("variance trend")
		response.Error(w, http.StatusInternalServerError, "failed to get variance trend")
		return
	}
	if trend == nil {
		trend = []VarianceTrendEntry{}
	}
	response.JSON(w, http.StatusOK, trend)
}

func (h *Handler) GetSupplierPerformance(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required (query param or cashier JWT)")
		return
	}

	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	list, err := h.repo.GetSupplierPerformance(r.Context(), tenant, stationID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("supplier performance")
		response.Error(w, http.StatusInternalServerError, "failed to get supplier performance")
		return
	}
	if list == nil {
		list = []SupplierDelivery{}
	}
	response.JSON(w, http.StatusOK, list)
}

func (h *Handler) GetYTDShrinkageCost(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required (query param or cashier JWT)")
		return
	}

	year := 0
	if v := r.URL.Query().Get("year"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			year = n
		}
	}
	if year == 0 {
		response.Error(w, http.StatusBadRequest, "year is required (e.g. 2026)")
		return
	}

	result, err := h.repo.GetYTDShrinkageCost(r.Context(), tenant, stationID, year)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("ytd shrinkage cost")
		response.Error(w, http.StatusInternalServerError, "failed to get YTD shrinkage cost")
		return
	}
	response.JSON(w, http.StatusOK, result)
}
