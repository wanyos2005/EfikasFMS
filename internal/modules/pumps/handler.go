package pumps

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

// ─── Create reading ───────────────────────────────────────────────────────────

func (h *Handler) CreateReading(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	pumpID := chi.URLParam(r, "pumpID")

	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateReadingReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.NozzleID == "" || req.ShiftID == "" {
		response.Error(w, http.StatusBadRequest, "nozzle_id and shift_id are required")
		return
	}
	if req.ReadingType != ReadingTypeOpening && req.ReadingType != ReadingTypeClosing {
		response.Error(w, http.StatusBadRequest, "reading_type must be 'opening' or 'closing'")
		return
	}
	if req.MeterValue < 0 {
		response.Error(w, http.StatusBadRequest, "meter_value must be non-negative")
		return
	}

	reading, err := h.repo.CreateReading(r.Context(), tenant, pumpID, claims.UserID, req)
	if err != nil {
		if errors.Is(err, ErrNozzleNotOnPump) {
			response.Error(w, http.StatusBadRequest, "nozzle does not belong to this pump")
			return
		}
		if errors.Is(err, ErrDuplicateReading) {
			response.Error(w, http.StatusConflict, "a reading of this type already exists for this nozzle and shift")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("pumpID", pumpID).Msg("create reading")
		response.Error(w, http.StatusInternalServerError, "failed to create reading")
		return
	}

	response.JSON(w, http.StatusCreated, reading)
}

// ─── List readings ────────────────────────────────────────────────────────────

func (h *Handler) ListReadings(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	pumpID := chi.URLParam(r, "pumpID")
	shiftID := r.URL.Query().Get("shift_id")

	readings, err := h.repo.ListReadings(r.Context(), tenant, pumpID, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("pumpID", pumpID).Msg("list readings")
		response.Error(w, http.StatusInternalServerError, "failed to list readings")
		return
	}
	if readings == nil {
		readings = []PumpReading{}
	}
	response.JSON(w, http.StatusOK, readings)
}

// ─── Create downtime ──────────────────────────────────────────────────────────

func (h *Handler) CreateDowntime(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	pumpID := chi.URLParam(r, "pumpID")

	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateDowntimeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	dt, err := h.repo.CreateDowntime(r.Context(), tenant, pumpID, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("pumpID", pumpID).Msg("create downtime")
		response.Error(w, http.StatusInternalServerError, "failed to record downtime")
		return
	}

	response.JSON(w, http.StatusCreated, dt)
}
