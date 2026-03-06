// Package users implements Module 1.2: User Management & Access Control.
package users

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/auth"
	"fuel-erp/internal/middleware"
	"fuel-erp/internal/response"
)

type Handler struct {
	repo        *Repository
	maxAttempts int
	pinCost     int
}

func NewHandler(repo *Repository, maxAttempts, pinCost int) *Handler {
	return &Handler{repo: repo, maxAttempts: maxAttempts, pinCost: pinCost}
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

func currentUserID(r *http.Request) string {
	if c := middleware.ClaimsFromCtx(r.Context()); c != nil {
		return c.UserID
	}
	return "system"
}

// ─── List users ───────────────────────────────────────────────────────────────

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	users, err := h.repo.ListUsers(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list users")
		response.Error(w, http.StatusInternalServerError, "failed to list users")
		return
	}

	if users == nil {
		users = []User{}
	}
	response.JSON(w, http.StatusOK, users)
}

// ─── Get user ─────────────────────────────────────────────────────────────────

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "userID")

	u, err := h.repo.GetUserByID(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get user")
		response.Error(w, http.StatusInternalServerError, "failed to get user")
		return
	}
	if u == nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}
	response.JSON(w, http.StatusOK, u)
}

// canCreateRole returns nil if the caller's role may create a user with the target role.
// super_admin → any role
// org_admin   → branch_manager, station_manager, cashier, auditor
// branch_manager → station_manager, cashier
// station_manager → cashier only
// cashier / auditor → cannot create users
func canCreateRole(caller, target Role) error {
	allowed := map[Role][]Role{
		RoleSuperAdmin:     {RoleSuperAdmin, RoleOrgAdmin, RoleBranchManager, RoleStationManager, RoleCashier, RoleAuditor},
		RoleOrgAdmin:       {RoleBranchManager, RoleStationManager, RoleCashier, RoleAuditor},
		RoleBranchManager:  {RoleStationManager, RoleCashier},
		RoleStationManager: {RoleCashier},
	}
	for _, r := range allowed[caller] {
		if r == target {
			return nil
		}
	}
	return fmt.Errorf("your role (%s) cannot create users with role %s", caller, target)
}

// ─── Create user ──────────────────────────────────────────────────────────────

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req CreateUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !req.Role.IsValid() {
		response.Error(w, http.StatusBadRequest, "invalid role")
		return
	}

	// Enforce role creation scope: callers may only create roles below their own level.
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := canCreateRole(Role(claims.Role), req.Role); err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}

	row := userRow{User: User{
		EmployeeID: req.EmployeeID,
		Name:       req.Name,
		Email:      req.Email,
		Phone:      req.Phone,
		Role:       req.Role,
		ScopeID:    req.ScopeID,
	}}

	if IsManagerRole(req.Role) {
		if req.Password == nil || *req.Password == "" {
			response.Error(w, http.StatusBadRequest, "password required for this role")
			return
		}
		if err := auth.ValidatePassword(*req.Password); err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		hash, err := auth.HashPassword(*req.Password, h.pinCost)
		if err != nil {
			log.Error().Err(err).Msg("hash password")
			response.Error(w, http.StatusInternalServerError, "failed to create user")
			return
		}
		row.PasswordHash = &hash
	} else {
		// Cashier
		if req.PIN == nil || *req.PIN == "" {
			response.Error(w, http.StatusBadRequest, "pin required for cashier role")
			return
		}
		if err := auth.ValidatePIN(*req.PIN); err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		hash, err := auth.HashPIN(*req.PIN, h.pinCost)
		if err != nil {
			log.Error().Err(err).Msg("hash pin")
			response.Error(w, http.StatusInternalServerError, "failed to create user")
			return
		}
		row.PINHash = &hash
	}

	created, err := h.repo.CreateUser(r.Context(), tenant, row)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create user")
		response.Error(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	if req.Role == RoleCashier && len(req.Stations) > 0 {
		if err := h.repo.AssignStations(r.Context(), tenant, created.ID, req.Stations); err != nil {
			log.Error().Err(err).Str("userID", created.ID).Msg("assign stations on create")
		} else {
			created.Stations = req.Stations
		}
	}

	response.JSON(w, http.StatusCreated, created)
}

// ─── Update user ──────────────────────────────────────────────────────────────

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "userID")

	var req UpdateUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	u, err := h.repo.UpdateUser(r.Context(), tenant, id, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("update user")
		response.Error(w, http.StatusInternalServerError, "failed to update user")
		return
	}
	if u == nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}
	response.JSON(w, http.StatusOK, u)
}

// ─── Deactivate user ──────────────────────────────────────────────────────────

func (h *Handler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "userID")

	f := false
	u, err := h.repo.UpdateUser(r.Context(), tenant, id, UpdateUserReq{IsActive: &f})
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("deactivate user")
		response.Error(w, http.StatusInternalServerError, "failed to deactivate user")
		return
	}
	if u == nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}
	response.JSON(w, http.StatusOK, u)
}

// ─── Change password ──────────────────────────────────────────────────────────

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req ChangePasswordReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	row, err := h.repo.GetUserRowByID(r.Context(), tenant, claims.UserID)
	if err != nil || row == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if row.PasswordHash == nil || !auth.CheckPassword(*row.PasswordHash, req.OldPassword) {
		response.Error(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	if err := auth.ValidatePassword(req.NewPassword); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := auth.HashPassword(req.NewPassword, h.pinCost)
	if err != nil {
		log.Error().Err(err).Msg("hash new password")
		response.Error(w, http.StatusInternalServerError, "failed to update password")
		return
	}
	if err := h.repo.UpdatePasswordHash(r.Context(), tenant, claims.UserID, hash); err != nil {
		log.Error().Err(err).Str("userID", claims.UserID).Msg("update password hash")
		response.Error(w, http.StatusInternalServerError, "failed to update password")
		return
	}

	h.repo.WriteActivity(r.Context(), tenant, claims.UserID, ActionPasswordChanged, clientIP(r), r.UserAgent(), nil)
	response.JSON(w, http.StatusOK, map[string]string{"message": "password updated"})
}

// ─── Change PIN ───────────────────────────────────────────────────────────────

func (h *Handler) ChangePIN(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req ChangePINReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	row, err := h.repo.GetUserRowByID(r.Context(), tenant, claims.UserID)
	if err != nil || row == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if row.PINHash == nil || !auth.CheckPIN(*row.PINHash, req.OldPIN) {
		response.Error(w, http.StatusUnauthorized, "current PIN is incorrect")
		return
	}
	if err := auth.ValidatePIN(req.NewPIN); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := auth.HashPIN(req.NewPIN, h.pinCost)
	if err != nil {
		log.Error().Err(err).Msg("hash new pin")
		response.Error(w, http.StatusInternalServerError, "failed to update PIN")
		return
	}
	if err := h.repo.UpdatePINHash(r.Context(), tenant, claims.UserID, hash); err != nil {
		log.Error().Err(err).Str("userID", claims.UserID).Msg("update pin hash")
		response.Error(w, http.StatusInternalServerError, "failed to update PIN")
		return
	}

	h.repo.WriteActivity(r.Context(), tenant, claims.UserID, ActionPINChanged, clientIP(r), r.UserAgent(), nil)
	response.JSON(w, http.StatusOK, map[string]string{"message": "PIN updated"})
}

// ─── Bootstrap ────────────────────────────────────────────────────────────────

// Bootstrap creates the first super_admin user for a freshly provisioned tenant.
// It refuses to run if any user already exists, making it a one-time-only endpoint.
// No JWT is required — the tenant just needs to exist (schema provisioned).
func (h *Handler) Bootstrap(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	// Block if any user already exists
	exists, err := h.repo.HasAnyUser(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("bootstrap check")
		response.Error(w, http.StatusInternalServerError, "bootstrap check failed")
		return
	}
	if exists {
		response.Error(w, http.StatusForbidden, "tenant already has users; bootstrap not allowed")
		return
	}

	var req CreateUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Force org_admin — new tenants never receive super_admin
	req.Role = RoleOrgAdmin

	if req.Password == nil || *req.Password == "" {
		response.Error(w, http.StatusBadRequest, "password is required")
		return
	}
	if err := auth.ValidatePassword(*req.Password); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := auth.HashPassword(*req.Password, h.pinCost)
	if err != nil {
		log.Error().Err(err).Msg("bootstrap hash password")
		response.Error(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	row := userRow{User: User{
		Name:  req.Name,
		Email: req.Email,
		Role:  RoleOrgAdmin,
	}}
	row.PasswordHash = &hash

	created, err := h.repo.CreateUser(r.Context(), tenant, row)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("bootstrap create user")
		response.Error(w, http.StatusInternalServerError, "failed to create org admin")
		return
	}

	response.JSON(w, http.StatusCreated, created)
}
