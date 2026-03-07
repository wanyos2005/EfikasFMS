// Package reports implements Module 1.8: Operational Reporting and
// Module 2.5: Management & Cross-Station Reporting.
package reports

import (
	"net/http"
	"strconv"
	"time"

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

// resolveStation returns the station_id preferring an explicit query value
// (managers) over the JWT claim (cashiers/station_managers).
func resolveStation(fromParam, fromJWT string) string {
	if fromParam != "" {
		return fromParam
	}
	return fromJWT
}

// ─── Shift report ─────────────────────────────────────────────────────────────

// GET /reports/shifts/{shiftID}
func (h *Handler) ShiftReport(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")

	rep, err := h.repo.ShiftReport(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shift", shiftID).Msg("shift report")
		response.Error(w, http.StatusInternalServerError, "failed to generate shift report")
		return
	}
	response.JSON(w, http.StatusOK, rep)
}

// ─── Daily sales ──────────────────────────────────────────────────────────────

// GET /reports/daily?station_id=<uuid>&date=2026-02-27
func (h *Handler) DailySales(w http.ResponseWriter, r *http.Request) {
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

	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	rows, err := h.repo.DailySales(r.Context(), tenant, stationID, date)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("date", date).Msg("daily sales")
		response.Error(w, http.StatusInternalServerError, "failed to generate daily sales report")
		return
	}
	if rows == nil {
		rows = []DailySalesRow{}
	}
	response.JSON(w, http.StatusOK, map[string]any{"date": date, "data": rows})
}

// ─── Pump performance ─────────────────────────────────────────────────────────

// GET /reports/pumps?station_id=<uuid>&from=2026-02-01T00:00:00Z&to=2026-03-01T00:00:00Z
func (h *Handler) PumpPerformance(w http.ResponseWriter, r *http.Request) {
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

	from, to := dateRange(r)

	rows, err := h.repo.PumpPerformance(r.Context(), tenant, stationID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("pump performance")
		response.Error(w, http.StatusInternalServerError, "failed to generate pump performance report")
		return
	}
	if rows == nil {
		rows = []PumpPerformanceRow{}
	}
	response.JSON(w, http.StatusOK, map[string]any{"from": from, "to": to, "data": rows})
}

// ─── Wet stock summary ────────────────────────────────────────────────────────

// GET /reports/stock?station_id=<uuid>
func (h *Handler) WetStockSummary(w http.ResponseWriter, r *http.Request) {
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

	rows, err := h.repo.WetStockSummary(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("wet stock summary")
		response.Error(w, http.StatusInternalServerError, "failed to generate wet stock summary")
		return
	}
	if rows == nil {
		rows = []WetStockRow{}
	}
	response.JSON(w, http.StatusOK, rows)
}

// ─── Drive-offs ───────────────────────────────────────────────────────────────

// GET /reports/drive-offs?station_id=<uuid>&from=...&to=...
func (h *Handler) DriveOffs(w http.ResponseWriter, r *http.Request) {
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

	from, to := dateRange(r)

	rows, err := h.repo.DriveOffs(r.Context(), tenant, stationID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("drive-offs report")
		response.Error(w, http.StatusInternalServerError, "failed to generate drive-offs report")
		return
	}
	if rows == nil {
		rows = []DriveOffRow{}
	}
	response.JSON(w, http.StatusOK, map[string]any{"from": from, "to": to, "data": rows})
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

// dateRange extracts ?from and ?to query params, defaulting to the current calendar month.
func dateRange(r *http.Request) (from, to string) {
	from = r.URL.Query().Get("from")
	to = r.URL.Query().Get("to")

	now := time.Now().UTC()
	if from == "" {
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	}
	if to == "" {
		to = time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	}
	return from, to
}

// parseDateRangeDays parses ?from=YYYY-MM-DD&to=YYYY-MM-DD for the management endpoints.
// Defaults to first day of current month → today.
func parseDateRangeDays(r *http.Request) (from, to time.Time, err error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	if fromStr == "" {
		from = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	} else {
		from, err = time.Parse("2006-01-02", fromStr)
		if err != nil {
			return
		}
	}
	if toStr == "" {
		to = today
	} else {
		to, err = time.Parse("2006-01-02", toStr)
	}
	return
}

// ─── Module 2.5 — Management & Cross-Station Reporting ────────────────────────

// GET /reports/stations/comparison
func (h *Handler) StationComparison(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	branchID := r.URL.Query().Get("branch_id")
	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	result, err := h.repo.GetStationComparison(r.Context(), tenant, branchID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("station comparison")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve station comparison")
		return
	}
	if result == nil {
		result = []StationComparisonRow{}
	}
	response.JSON(w, http.StatusOK, result)
}

// GET /reports/stations/ranking
func (h *Handler) StationRanking(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	branchID := r.URL.Query().Get("branch_id")
	sortBy := r.URL.Query().Get("sort_by") // revenue | volume | margin
	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	result, err := h.repo.GetStationRanking(r.Context(), tenant, branchID, from, to, sortBy)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("station ranking")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve station ranking")
		return
	}
	if result == nil {
		result = []StationRankRow{}
	}
	response.JSON(w, http.StatusOK, result)
}

// GET /reports/branch/pl
func (h *Handler) BranchPLHandler(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	branchID := r.URL.Query().Get("branch_id")
	if branchID == "" {
		response.Error(w, http.StatusBadRequest, "branch_id is required")
		return
	}

	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	pl, err := h.repo.GetBranchPL(r.Context(), tenant, branchID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("branch P&L")
		response.Error(w, http.StatusInternalServerError, "failed to compute branch P&L")
		return
	}
	response.JSON(w, http.StatusOK, pl)
}

// GET /reports/org/pl
func (h *Handler) OrgPLHandler(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	pl, err := h.repo.GetOrgPL(r.Context(), tenant, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("org P&L")
		response.Error(w, http.StatusInternalServerError, "failed to compute org P&L")
		return
	}
	response.JSON(w, http.StatusOK, pl)
}

// GET /reports/product-mix
func (h *Handler) ProductMix(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := r.URL.Query().Get("station_id")
	if stationID == "" && claims.StationID != "" {
		stationID = claims.StationID
	}
	branchID := r.URL.Query().Get("branch_id")

	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	result, err := h.repo.GetProductMix(r.Context(), tenant, stationID, branchID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("product mix")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve product mix")
		return
	}
	if result == nil {
		result = []ProductMixRow{}
	}
	response.JSON(w, http.StatusOK, result)
}

// GET /reports/fleet/top-customers
func (h *Handler) TopFleetCustomers(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	result, err := h.repo.GetTopFleetCustomers(r.Context(), tenant, from, to, limit)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("top fleet customers")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve top fleet customers")
		return
	}
	if result == nil {
		result = []TopCustomerRow{}
	}
	response.JSON(w, http.StatusOK, result)
}

// GET /reports/attendant
func (h *Handler) AttendantPerformance(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := r.URL.Query().Get("station_id")
	if stationID == "" && claims.StationID != "" {
		stationID = claims.StationID
	}
	branchID := r.URL.Query().Get("branch_id")

	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	result, err := h.repo.GetAttendantPerformance(r.Context(), tenant, stationID, branchID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("attendant performance")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve attendant performance")
		return
	}
	if result == nil {
		result = []AttendantRow{}
	}
	response.JSON(w, http.StatusOK, result)
}

// GET /reports/throughput-trend
func (h *Handler) ThroughputTrend(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := r.URL.Query().Get("station_id")
	if stationID == "" {
		stationID = claims.StationID
	}
	// stationID may be empty for admin users — repo aggregates all stations in that case

	months := 12
	if v := r.URL.Query().Get("months"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			months = n
		}
	}

	result, err := h.repo.GetThroughputTrend(r.Context(), tenant, stationID, months)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("throughput trend")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve throughput trend")
		return
	}
	if result == nil {
		result = []ThroughputMonth{}
	}
	response.JSON(w, http.StatusOK, result)
}

// GET /reports/shop?station_id=<uuid>&from=YYYY-MM-DD&to=YYYY-MM-DD
func (h *Handler) ShopSalesReport(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := r.URL.Query().Get("station_id")
	if stationID == "" && claims.StationID != "" {
		stationID = claims.StationID
	}

	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	result, err := h.repo.GetShopSalesReport(r.Context(), tenant, stationID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("shop sales report")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve shop sales report")
		return
	}
	if result == nil {
		result = []ShopSalesRow{}
	}
	response.JSON(w, http.StatusOK, result)
}

// GET /reports/stock/variance-comparison
func (h *Handler) StockVarianceComparison(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	branchID := r.URL.Query().Get("branch_id")
	from, to, err := parseDateRangeDays(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	result, err := h.repo.GetStockVarianceComparison(r.Context(), tenant, branchID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("stock variance comparison")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve stock variance comparison")
		return
	}
	if result == nil {
		result = []StockVarianceRow{}
	}
	response.JSON(w, http.StatusOK, result)
}
