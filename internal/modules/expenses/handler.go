package expenses

import (
	"encoding/json"
	"errors"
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

// resolveStation returns the station_id preferring an explicit body/query value
// (managers) over the JWT claim (cashiers).
func resolveStation(fromParam, fromJWT string) string {
	if fromParam != "" {
		return fromParam
	}
	return fromJWT
}

// ─── Expense categories ───────────────────────────────────────────────────────

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateCategoryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	cat, err := h.repo.CreateCategory(r.Context(), tenant, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create expense category")
		response.Error(w, http.StatusInternalServerError, "failed to create category")
		return
	}
	response.JSON(w, http.StatusCreated, cat)
}

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	activeOnly := r.URL.Query().Get("active_only") == "true"

	cats, err := h.repo.ListCategories(r.Context(), tenant, activeOnly)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list expense categories")
		response.Error(w, http.StatusInternalServerError, "failed to list categories")
		return
	}
	response.JSON(w, http.StatusOK, cats)
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "catID")
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req UpdateCategoryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cat, err := h.repo.UpdateCategory(r.Context(), tenant, id, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("update expense category")
		response.Error(w, http.StatusInternalServerError, "failed to update category")
		return
	}
	if cat == nil {
		response.Error(w, http.StatusNotFound, "category not found")
		return
	}
	response.JSON(w, http.StatusOK, cat)
}

// ─── Petty cash funds ─────────────────────────────────────────────────────────

func (h *Handler) GetFund(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	fund, err := h.repo.GetFund(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("station", stationID).Msg("get petty cash fund")
		response.Error(w, http.StatusInternalServerError, "failed to get petty cash fund")
		return
	}
	if fund == nil {
		response.Error(w, http.StatusNotFound, "petty cash fund not found for this station")
		return
	}
	response.JSON(w, http.StatusOK, fund)
}

func (h *Handler) InitFund(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req InitFundReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.StationID = resolveStation(req.StationID, claims.StationID)
	if req.StationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	fund, err := h.repo.InitFund(r.Context(), tenant, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("init petty cash fund")
		response.Error(w, http.StatusInternalServerError, "failed to initialise petty cash fund")
		return
	}
	response.JSON(w, http.StatusOK, fund)
}

func (h *Handler) UpdateFundLimit(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	var req UpdateFundLimitReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fund, err := h.repo.UpdateFundLimit(r.Context(), tenant, stationID, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("update fund limit")
		response.Error(w, http.StatusInternalServerError, "failed to update fund limit")
		return
	}
	if fund == nil {
		response.Error(w, http.StatusNotFound, "petty cash fund not found for this station")
		return
	}
	response.JSON(w, http.StatusOK, fund)
}

// ─── Expenses ─────────────────────────────────────────────────────────────────

func (h *Handler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateExpenseReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.StationID = resolveStation(req.StationID, claims.StationID)
	if req.StationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}
	if req.CategoryID == "" {
		response.Error(w, http.StatusBadRequest, "category_id is required")
		return
	}
	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount must be positive")
		return
	}
	if req.Description == "" {
		response.Error(w, http.StatusBadRequest, "description is required")
		return
	}

	expense, err := h.repo.CreateExpense(r.Context(), tenant, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create expense")
		response.Error(w, http.StatusInternalServerError, "failed to create expense")
		return
	}
	response.JSON(w, http.StatusCreated, expense)
}

func (h *Handler) GetExpense(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "expID")

	expense, err := h.repo.GetExpense(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get expense")
		response.Error(w, http.StatusInternalServerError, "failed to get expense")
		return
	}
	if expense == nil {
		response.Error(w, http.StatusNotFound, "expense not found")
		return
	}
	response.JSON(w, http.StatusOK, expense)
}

func (h *Handler) ListExpenses(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	expenses, err := h.repo.ListExpenses(
		r.Context(), tenant, stationID,
		r.URL.Query().Get("shift_id"),
		r.URL.Query().Get("category_id"),
		r.URL.Query().Get("from"),
		r.URL.Query().Get("to"),
	)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list expenses")
		response.Error(w, http.StatusInternalServerError, "failed to list expenses")
		return
	}
	response.JSON(w, http.StatusOK, expenses)
}

// ─── Cash replenishments ──────────────────────────────────────────────────────

func (h *Handler) RequestReplenishment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req RequestReplenishmentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.StationID = resolveStation(req.StationID, claims.StationID)
	if req.StationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}
	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount must be positive")
		return
	}

	rep, err := h.repo.RequestReplenishment(r.Context(), tenant, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("request replenishment")
		response.Error(w, http.StatusInternalServerError, "failed to request replenishment")
		return
	}
	response.JSON(w, http.StatusCreated, rep)
}

func (h *Handler) ListReplenishments(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	reps, err := h.repo.ListReplenishments(r.Context(), tenant, stationID, r.URL.Query().Get("status"))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list replenishments")
		response.Error(w, http.StatusInternalServerError, "failed to list replenishments")
		return
	}
	response.JSON(w, http.StatusOK, reps)
}

func (h *Handler) ApproveReplenishment(w http.ResponseWriter, r *http.Request) {
	h.reviewReplenishment(w, r, true)
}

func (h *Handler) RejectReplenishment(w http.ResponseWriter, r *http.Request) {
	h.reviewReplenishment(w, r, false)
}

func (h *Handler) reviewReplenishment(w http.ResponseWriter, r *http.Request, approve bool) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "repID")
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	rep, err := h.repo.ReviewReplenishment(r.Context(), tenant, id, approve, claims.UserID, r.RemoteAddr)
	if err != nil {
		if errors.Is(err, ErrReplenishmentNotPending) {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("review replenishment")
		response.Error(w, http.StatusInternalServerError, "failed to review replenishment")
		return
	}
	if rep == nil {
		response.Error(w, http.StatusNotFound, "replenishment not found")
		return
	}
	response.JSON(w, http.StatusOK, rep)
}

// ─── Bank deposits ────────────────────────────────────────────────────────────

func (h *Handler) RecordDeposit(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req RecordDepositReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.StationID = resolveStation(req.StationID, claims.StationID)
	if req.StationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}
	if req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount must be positive")
		return
	}

	deposit, err := h.repo.RecordDeposit(r.Context(), tenant, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("record bank deposit")
		response.Error(w, http.StatusInternalServerError, "failed to record deposit")
		return
	}
	response.JSON(w, http.StatusCreated, deposit)
}

func (h *Handler) ListDeposits(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	deposits, err := h.repo.ListDeposits(r.Context(), tenant, stationID,
		r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list bank deposits")
		response.Error(w, http.StatusInternalServerError, "failed to list deposits")
		return
	}
	response.JSON(w, http.StatusOK, deposits)
}

// ─── Cash reconciliation & analytics ─────────────────────────────────────────

func (h *Handler) GetReconciliation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	shiftID := r.URL.Query().Get("shift_id")
	if shiftID == "" {
		response.Error(w, http.StatusBadRequest, "shift_id is required")
		return
	}

	rec, err := h.repo.GetReconciliation(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shift_id", shiftID).Msg("get reconciliation")
		response.Error(w, http.StatusInternalServerError, "failed to compute reconciliation")
		return
	}
	if rec == nil {
		response.Error(w, http.StatusNotFound, "shift not found")
		return
	}
	response.JSON(w, http.StatusOK, rec)
}

func (h *Handler) ListMovements(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	movements, err := h.repo.ListMovements(r.Context(), tenant, stationID,
		r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list cash movements")
		response.Error(w, http.StatusInternalServerError, "failed to list movements")
		return
	}
	response.JSON(w, http.StatusOK, movements)
}

func (h *Handler) GetMonthlySummary(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	month := r.URL.Query().Get("month")
	if month == "" {
		response.Error(w, http.StatusBadRequest, "month is required (format: 2026-02)")
		return
	}

	totals, err := h.repo.GetMonthlySummary(r.Context(), tenant, stationID, month)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("get monthly expense summary")
		response.Error(w, http.StatusInternalServerError, "failed to get monthly summary")
		return
	}
	response.JSON(w, http.StatusOK, totals)
}
