package shifts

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

// ─── Helpers ──────────────────────────────────────────────────────────────────

func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.Split(fwd, ",")[0]
	}
	return r.RemoteAddr
}

// ─── Open shift ───────────────────────────────────────────────────────────────

func (h *Handler) OpenShift(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req OpenShiftReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Admins supply station_id in the body; station-scoped roles get it from JWT.
	stationID := req.StationID
	if stationID == "" {
		stationID = claims.StationID
	}
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required")
		return
	}

	shift, err := h.repo.OpenShift(r.Context(), tenant, stationID, claims.UserID, req)
	if err != nil {
		if errors.Is(err, ErrShiftAlreadyOpen) {
			response.Error(w, http.StatusConflict, "a shift is already open for this station")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("stationID", stationID).Msg("open shift")
		response.Error(w, http.StatusInternalServerError, "failed to open shift")
		return
	}

	response.JSON(w, http.StatusCreated, shift)
}

// ─── Get shift ────────────────────────────────────────────────────────────────

func (h *Handler) GetShift(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "shiftID")

	shift, err := h.repo.GetShift(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get shift")
		response.Error(w, http.StatusInternalServerError, "failed to get shift")
		return
	}
	if shift == nil {
		response.Error(w, http.StatusNotFound, "shift not found")
		return
	}
	response.JSON(w, http.StatusOK, shift)
}

// ─── List shifts ──────────────────────────────────────────────────────────────

func (h *Handler) ListShifts(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	f := ListFilter{
		StationID: r.URL.Query().Get("station_id"),
		Status:    ShiftStatus(r.URL.Query().Get("status")),
	}

	shifts, err := h.repo.ListShifts(r.Context(), tenant, f)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list shifts")
		response.Error(w, http.StatusInternalServerError, "failed to list shifts")
		return
	}
	response.JSON(w, http.StatusOK, shifts)
}

// ─── Close shift ──────────────────────────────────────────────────────────────

func (h *Handler) CloseShift(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "shiftID")

	var req CloseShiftReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	shift, err := h.repo.CloseShift(r.Context(), tenant, id, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("close shift")
		response.Error(w, http.StatusInternalServerError, "failed to close shift")
		return
	}
	if shift == nil {
		response.Error(w, http.StatusNotFound, "shift not found or already closed")
		return
	}
	response.JSON(w, http.StatusOK, shift)
}

// ─── Reopen shift ─────────────────────────────────────────────────────────────

func (h *Handler) ReopenShift(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "shiftID")

	shift, err := h.repo.ReopenShift(r.Context(), tenant, id)
	if err != nil {
		if errors.Is(err, ErrShiftAlreadyOpen) {
			response.Error(w, http.StatusConflict, "another shift is already open for this station")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("reopen shift")
		response.Error(w, http.StatusInternalServerError, "failed to reopen shift")
		return
	}
	if shift == nil {
		response.Error(w, http.StatusNotFound, "shift not found or already open")
		return
	}
	response.JSON(w, http.StatusOK, shift)
}

// ─── Shift Templates ──────────────────────────────────────────────────────────

// CreateTemplate  POST /shift-templates
func (h *Handler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateTemplateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.StationID == "" || req.Name == "" || req.StartTime == "" || req.EndTime == "" {
		response.Error(w, http.StatusBadRequest, "station_id, name, start_time and end_time are required")
		return
	}

	tmpl, err := h.repo.CreateTemplate(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create shift template")
		response.Error(w, http.StatusInternalServerError, "failed to create template")
		return
	}
	response.JSON(w, http.StatusCreated, tmpl)
}

// ListTemplates  GET /shift-templates?station_id=X
func (h *Handler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := r.URL.Query().Get("station_id")

	list, err := h.repo.ListTemplates(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list shift templates")
		response.Error(w, http.StatusInternalServerError, "failed to list templates")
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// GetTemplate  GET /shift-templates/{templateID}
func (h *Handler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "templateID")

	tmpl, err := h.repo.GetTemplate(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get shift template")
		response.Error(w, http.StatusInternalServerError, "failed to get template")
		return
	}
	if tmpl == nil {
		response.Error(w, http.StatusNotFound, "template not found")
		return
	}
	response.JSON(w, http.StatusOK, tmpl)
}

// UpdateTemplate  PATCH /shift-templates/{templateID}
func (h *Handler) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "templateID")

	var req UpdateTemplateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tmpl, err := h.repo.UpdateTemplate(r.Context(), tenant, id, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("update shift template")
		response.Error(w, http.StatusInternalServerError, "failed to update template")
		return
	}
	if tmpl == nil {
		response.Error(w, http.StatusNotFound, "template not found")
		return
	}
	response.JSON(w, http.StatusOK, tmpl)
}

// DeleteTemplate  DELETE /shift-templates/{templateID}
func (h *Handler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "templateID")

	if err := h.repo.DeleteTemplate(r.Context(), tenant, id); err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("delete shift template")
		response.Error(w, http.StatusInternalServerError, "failed to delete template")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "template deactivated"})
}

// ─── Nozzle Assignments ───────────────────────────────────────────────────────

// AssignPump  POST /shifts/{shiftID}/assignments
func (h *Handler) AssignPump(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")

	var req AssignPumpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.PumpID == "" || req.CashierID == "" {
		response.Error(w, http.StatusBadRequest, "pump_id and cashier_id are required")
		return
	}

	a, err := h.repo.AssignPump(r.Context(), tenant, shiftID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shiftID", shiftID).Msg("assign pump")
		response.Error(w, http.StatusInternalServerError, "failed to assign pump")
		return
	}
	response.JSON(w, http.StatusCreated, a)
}

// ListAssignments  GET /shifts/{shiftID}/assignments
func (h *Handler) ListAssignments(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")

	list, err := h.repo.ListAssignments(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shiftID", shiftID).Msg("list assignments")
		response.Error(w, http.StatusInternalServerError, "failed to list assignments")
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// RemoveAssignment  DELETE /shifts/{shiftID}/assignments/{assignID}
func (h *Handler) RemoveAssignment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "assignID")

	if err := h.repo.RemoveAssignment(r.Context(), tenant, id); err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("remove assignment")
		response.Error(w, http.StatusInternalServerError, "failed to remove assignment")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "assignment removed"})
}

// ─── Staff Assignments ────────────────────────────────────────────────────────

// ListStaffAssignments  GET /shifts/{shiftID}/staff
func (h *Handler) ListStaffAssignments(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")

	list, err := h.repo.ListStaffAssignments(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shiftID", shiftID).Msg("list staff assignments")
		response.Error(w, http.StatusInternalServerError, "failed to list staff assignments")
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// AddStaffAssignment  POST /shifts/{shiftID}/staff
func (h *Handler) AddStaffAssignment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")

	var req AddStaffAssignmentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.UserID == "" || req.RoleType == "" || req.Label == "" {
		response.Error(w, http.StatusBadRequest, "user_id, role_type and label are required")
		return
	}

	a, err := h.repo.AddStaffAssignment(r.Context(), tenant, shiftID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shiftID", shiftID).Msg("add staff assignment")
		response.Error(w, http.StatusConflict, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, a)
}

// RemoveStaffAssignment  DELETE /shifts/{shiftID}/staff/{assignID}
func (h *Handler) RemoveStaffAssignment(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "assignID")

	if err := h.repo.RemoveStaffAssignment(r.Context(), tenant, id); err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("remove staff assignment")
		response.Error(w, http.StatusInternalServerError, "failed to remove staff assignment")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "assignment removed"})
}

// ─── Reconciliation ───────────────────────────────────────────────────────────

// GetReconciliationPrefill  GET /shifts/{shiftID}/reconciliation/prefill
func (h *Handler) GetReconciliationPrefill(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")

	data, err := h.repo.GetReconciliationPrefill(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shiftID", shiftID).Msg("reconciliation prefill")
		response.Error(w, http.StatusInternalServerError, "failed to load reconciliation data")
		return
	}
	if data == nil {
		response.Error(w, http.StatusNotFound, "shift not found")
		return
	}
	response.JSON(w, http.StatusOK, data)
}

// ReconcileShift  POST /shifts/{shiftID}/reconcile
func (h *Handler) ReconcileShift(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req ReconcileReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	rec, err := h.repo.ReconcileShift(r.Context(), tenant, shiftID, claims.UserID, req)
	if err != nil {
		if errors.Is(err, ErrShiftNotOpen) {
			response.Error(w, http.StatusConflict, "shift is not open")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Str("shiftID", shiftID).Msg("reconcile shift")
		response.Error(w, http.StatusInternalServerError, "failed to reconcile shift")
		return
	}
	response.JSON(w, http.StatusCreated, rec)
}

// GetReconciliation  GET /shifts/{shiftID}/reconciliation
func (h *Handler) GetReconciliation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")

	rec, err := h.repo.GetReconciliation(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("shiftID", shiftID).Msg("get reconciliation")
		response.Error(w, http.StatusInternalServerError, "failed to get reconciliation")
		return
	}
	if rec == nil {
		response.Error(w, http.StatusNotFound, "reconciliation not found")
		return
	}
	response.JSON(w, http.StatusOK, rec)
}

// GetCenterDetail  GET /shifts/{shiftID}/center-detail?center_type=X[&pump_id=Y]
func (h *Handler) GetCenterDetail(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := chi.URLParam(r, "shiftID")
	centerType := r.URL.Query().Get("center_type")
	pumpID := r.URL.Query().Get("pump_id")

	if centerType == "" && pumpID == "" {
		response.Error(w, http.StatusBadRequest, "center_type or pump_id required")
		return
	}
	if centerType == "" {
		centerType = "pump"
	}

	detail, err := h.repo.GetCenterDetail(r.Context(), tenant, shiftID, centerType, pumpID)
	if err != nil {
		log.Error().Err(err).Str("shiftID", shiftID).Msg("center detail")
		response.Error(w, http.StatusInternalServerError, "failed to load center detail")
		return
	}
	response.JSON(w, http.StatusOK, detail)
}


// ListAllStaffDebits  GET /shifts/staff-debits?station_id=X
func (h *Handler) ListAllStaffDebits(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := r.URL.Query().Get("station_id")
	if stationID == "" {
		// Fall back to station from JWT claims if not supplied
		claims := middleware.ClaimsFromCtx(r.Context())
		stationID = claims.StationID
	}
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id required")
		return
	}
	items, err := h.repo.ListAllStaffDebits(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("stationID", stationID).Msg("list staff debits")
		response.Error(w, http.StatusInternalServerError, "failed to load staff debits")
		return
	}
	response.JSON(w, http.StatusOK, items)
}
