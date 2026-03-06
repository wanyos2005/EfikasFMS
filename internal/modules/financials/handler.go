package financials

import (
	"encoding/json"
	"net/http"
	"time"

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

// resolveStation returns the station_id, preferring an explicit value over the JWT claim.
func resolveStation(fromParam, fromJWT string) string {
	if fromParam != "" {
		return fromParam
	}
	return fromJWT
}

// parseDateRange parses ?from=YYYY-MM-DD&to=YYYY-MM-DD, defaulting to current month start..today.
func parseDateRange(r *http.Request) (from, to time.Time, err error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	if fromStr == "" {
		// default: first day of current month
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

// ─── Station P&L ──────────────────────────────────────────────────────────────

func (h *Handler) GetStationPL(w http.ResponseWriter, r *http.Request) {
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

	from, to, err := parseDateRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	pl, err := h.repo.GetStationPL(r.Context(), tenant, stationID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("get station P&L")
		response.Error(w, http.StatusInternalServerError, "failed to compute P&L")
		return
	}
	response.JSON(w, http.StatusOK, pl)
}

// ─── Debtors ──────────────────────────────────────────────────────────────────

func (h *Handler) GetDebtors(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	debtors, err := h.repo.GetDebtors(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("get debtors")
		response.Error(w, http.StatusInternalServerError, "failed to retrieve debtors")
		return
	}
	if debtors == nil {
		debtors = []DebtorBalance{}
	}
	response.JSON(w, http.StatusOK, debtors)
}

// ─── Cash vs Billed ───────────────────────────────────────────────────────────

func (h *Handler) GetCashVsBilled(w http.ResponseWriter, r *http.Request) {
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

	from, to, err := parseDateRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	cvb, err := h.repo.GetCashVsBilled(r.Context(), tenant, stationID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("get cash vs billed")
		response.Error(w, http.StatusInternalServerError, "failed to compute cash vs billed")
		return
	}
	response.JSON(w, http.StatusOK, cvb)
}

// ─── CSV export ───────────────────────────────────────────────────────────────

func (h *Handler) ExportPLCSV(w http.ResponseWriter, r *http.Request) {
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

	from, to, err := parseDateRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid date format; use YYYY-MM-DD")
		return
	}

	data, err := h.repo.ExportPLCSV(r.Context(), tenant, stationID, from, to)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("export P&L CSV")
		response.Error(w, http.StatusInternalServerError, "failed to export CSV")
		return
	}

	filename := "pl-" + from.Format("200601") + ".csv"
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ─── Financial periods ────────────────────────────────────────────────────────

func (h *Handler) LockPeriod(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req LockPeriodReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	stationID := resolveStation(req.StationID, claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required (body field or cashier JWT)")
		return
	}
	if req.PeriodMonth == "" {
		response.Error(w, http.StatusBadRequest, "period_month is required (e.g. '2026-02')")
		return
	}

	fp, err := h.repo.LockPeriod(r.Context(), tenant, req, stationID, claims.UserID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("lock period")
		response.Error(w, http.StatusInternalServerError, "failed to lock period")
		return
	}
	response.JSON(w, http.StatusOK, fp)
}

func (h *Handler) ListPeriods(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)

	periods, err := h.repo.ListPeriods(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list periods")
		response.Error(w, http.StatusInternalServerError, "failed to list periods")
		return
	}
	if periods == nil {
		periods = []FinancialPeriod{}
	}
	response.JSON(w, http.StatusOK, periods)
}
