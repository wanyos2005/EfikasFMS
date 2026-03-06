package users

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"

	"fuel-erp/internal/auth"
	"fuel-erp/internal/middleware"
	"fuel-erp/internal/response"
)

// ─── Password login (managers) ────────────────────────────────────────────────

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req LoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "email and password are required")
		return
	}

	ip := clientIP(r)
	ua := r.UserAgent()

	row, err := h.repo.GetUserForLogin(r.Context(), tenant, req.Email)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("email", req.Email).Msg("login db error")
		response.Error(w, http.StatusInternalServerError, "login failed")
		return
	}

	// User not found — return generic error to avoid user enumeration
	if row == nil {
		response.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Account locked
	if isLocked(row) {
		h.repo.WriteActivity(r.Context(), tenant, row.ID, ActionLocked, ip, ua, nil)
		response.Error(w, http.StatusForbidden, "account is locked")
		return
	}

	// Account inactive
	if !row.IsActive {
		response.Error(w, http.StatusForbidden, "account is inactive")
		return
	}

	// Wrong password
	if row.PasswordHash == nil || !auth.CheckPassword(*row.PasswordHash, req.Password) {
		_ = h.repo.RecordFailedLogin(r.Context(), tenant, row.ID, h.maxAttempts)
		h.repo.WriteActivity(r.Context(), tenant, row.ID, ActionLoginFailed, ip, ua, nil)
		response.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Success
	_ = h.repo.RecordSuccessfulLogin(r.Context(), tenant, row.ID)
	h.repo.WriteActivity(r.Context(), tenant, row.ID, ActionLogin, ip, ua, nil)

	scopeID := ""
	if row.ScopeID != nil {
		scopeID = *row.ScopeID
	}
	tokenStr, err := auth.IssueJWT(row.ID, tenant, string(row.Role), scopeID, h.jwtExpiryHours())
	if err != nil {
		log.Error().Err(err).Str("userID", row.ID).Msg("issue jwt")
		response.Error(w, http.StatusInternalServerError, "login failed")
		return
	}

	response.JSON(w, http.StatusOK, LoginResponse{
		Token:     tokenStr,
		ExpiresIn: h.jwtExpiryHours() * 3600,
		User:      row.User,
	})
}

// ─── PIN login (cashiers) ─────────────────────────────────────────────────────

func (h *Handler) PINLogin(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req PINLoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.EmployeeID == "" || req.PIN == "" || req.StationID == "" {
		response.Error(w, http.StatusBadRequest, "employee_id, pin and station_id are required")
		return
	}

	ip := clientIP(r)
	ua := r.UserAgent()

	row, err := h.repo.GetUserForPINLogin(r.Context(), tenant, req.EmployeeID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("employeeID", req.EmployeeID).Msg("pin login db error")
		response.Error(w, http.StatusInternalServerError, "login failed")
		return
	}

	if row == nil {
		response.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if isLocked(row) {
		h.repo.WriteActivity(r.Context(), tenant, row.ID, ActionLocked, ip, ua, nil)
		response.Error(w, http.StatusForbidden, "account is locked")
		return
	}

	if !row.IsActive {
		response.Error(w, http.StatusForbidden, "account is inactive")
		return
	}

	// Verify the cashier is assigned to the station they declared.
	// GetUserForPINLogin already fetched station assignments into row.Stations.
	if !containsStation(row.Stations, req.StationID) {
		response.Error(w, http.StatusForbidden, "not assigned to this station")
		return
	}

	if row.PINHash == nil || !auth.CheckPIN(*row.PINHash, req.PIN) {
		_ = h.repo.RecordFailedLogin(r.Context(), tenant, row.ID, h.maxAttempts)
		h.repo.WriteActivity(r.Context(), tenant, row.ID, ActionLoginFailed, ip, ua, nil)
		response.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	_ = h.repo.RecordSuccessfulLogin(r.Context(), tenant, row.ID)
	h.repo.WriteActivity(r.Context(), tenant, row.ID, ActionLogin, ip, ua,
		map[string]string{"station_id": req.StationID})

	tokenStr, err := auth.IssueJWT(row.ID, tenant, string(row.Role), req.StationID, h.jwtExpiryHours())
	if err != nil {
		log.Error().Err(err).Str("userID", row.ID).Msg("issue jwt")
		response.Error(w, http.StatusInternalServerError, "login failed")
		return
	}

	response.JSON(w, http.StatusOK, LoginResponse{
		Token:     tokenStr,
		ExpiresIn: h.jwtExpiryHours() * 3600,
		User:      row.User,
	})
}

// jwtExpiryHours returns a safe default; a real implementation would read from config.
func (h *Handler) jwtExpiryHours() int {
	return 12
}

func containsStation(stations []string, id string) bool {
	for _, s := range stations {
		if s == id {
			return true
		}
	}
	return false
}
