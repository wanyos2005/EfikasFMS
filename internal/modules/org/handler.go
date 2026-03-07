package org

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/auth"
	"fuel-erp/internal/db"
	"fuel-erp/internal/middleware"
	"fuel-erp/internal/response"
)

// Handler holds the repository and handles HTTP requests for Module 1.1.
type Handler struct {
	repo    *Repository
	pinCost int
}

func NewHandler(repo *Repository, pinCost int) *Handler {
	return &Handler{repo: repo, pinCost: pinCost}
}

// clientIP extracts the real client IP, respecting reverse proxy headers.
func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	return r.RemoteAddr
}

// currentUserID extracts the authenticated user's ID from the request context.
func currentUserID(r *http.Request) string {
	if claims := middleware.ClaimsFromCtx(r.Context()); claims != nil {
		return claims.UserID
	}
	return "system"
}

// ─── Tenant handlers (Super Admin only) ──────────────────────────────────────

func (h *Handler) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var req CreateTenantReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Slug) == "" {
		response.Error(w, http.StatusBadRequest, "slug is required")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Plan == "" {
		req.Plan = "starter"
	}

	// Insert row in public.tenants
	tenant, err := h.repo.CreateTenant(r.Context(), req)
	if err != nil {
		log.Error().Err(err).Str("slug", req.Slug).Msg("create tenant")
		response.Error(w, http.StatusInternalServerError, "failed to create tenant")
		return
	}

	// Provision the private schema + tables for this tenant
	if err := db.ProvisionTenant(r.Context(), h.repo.pool, tenant.Slug); err != nil {
		log.Error().Err(err).Str("slug", tenant.Slug).Msg("provision tenant schema")
		response.Error(w, http.StatusInternalServerError, "tenant registered but schema provisioning failed")
		return
	}

	response.JSON(w, http.StatusCreated, tenant)
}

func (h *Handler) ListTenants(w http.ResponseWriter, r *http.Request) {
	tenants, err := h.repo.ListTenants(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("list tenants")
		response.Error(w, http.StatusInternalServerError, "failed to list tenants")
		return
	}
	response.JSON(w, http.StatusOK, tenants)
}

func (h *Handler) GetTenant(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	tenant, err := h.repo.GetTenantBySlug(r.Context(), slug)
	if err != nil {
		log.Error().Err(err).Str("slug", slug).Msg("get tenant")
		response.Error(w, http.StatusInternalServerError, "failed to get tenant")
		return
	}
	if tenant == nil {
		response.Error(w, http.StatusNotFound, "tenant not found")
		return
	}
	response.JSON(w, http.StatusOK, tenant)
}

// OnboardTenant provisions a new tenant and creates its first org_admin atomically.
// Requires super_admin role (enforced by router middleware).
func (h *Handler) OnboardTenant(w http.ResponseWriter, r *http.Request) {
	var req OnboardReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	req.Name = strings.TrimSpace(req.Name)
	req.AdminName = strings.TrimSpace(req.AdminName)
	req.AdminEmail = strings.TrimSpace(strings.ToLower(req.AdminEmail))

	if req.Slug == "" {
		response.Error(w, http.StatusBadRequest, "slug is required")
		return
	}
	if req.Name == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.AdminName == "" || req.AdminEmail == "" {
		response.Error(w, http.StatusBadRequest, "admin_name and admin_email are required")
		return
	}
	if err := auth.ValidatePassword(req.AdminPassword); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Plan == "" {
		req.Plan = "starter"
	}

	// 1. Create tenant row in public.tenants
	tenant, err := h.repo.CreateTenant(r.Context(), CreateTenantReq{
		Slug: req.Slug,
		Name: req.Name,
		Plan: req.Plan,
	})
	if err != nil {
		log.Error().Err(err).Str("slug", req.Slug).Msg("onboard: create tenant")
		response.Error(w, http.StatusInternalServerError, "failed to create tenant")
		return
	}

	// 2. Provision schema + run all tenant migrations
	if err := db.ProvisionTenant(r.Context(), h.repo.pool, tenant.Slug); err != nil {
		log.Error().Err(err).Str("slug", tenant.Slug).Msg("onboard: provision schema")
		response.Error(w, http.StatusInternalServerError, "tenant created but schema provisioning failed")
		return
	}

	// 3. Create the first org_admin user in the new tenant schema
	hash, err := auth.HashPassword(req.AdminPassword, h.pinCost)
	if err != nil {
		log.Error().Err(err).Msg("onboard: hash password")
		response.Error(w, http.StatusInternalServerError, "failed to create admin user")
		return
	}

	conn, err := db.SetSearchPath(r.Context(), h.repo.pool, tenant.Slug)
	if err != nil {
		log.Error().Err(err).Str("slug", tenant.Slug).Msg("onboard: set search path")
		response.Error(w, http.StatusInternalServerError, "failed to create admin user")
		return
	}
	defer conn.Release()

	var adminID string
	err = conn.QueryRow(r.Context(),
		`INSERT INTO users (name, email, role, password_hash)
		 VALUES ($1, $2, 'org_admin', $3)
		 RETURNING id`,
		req.AdminName, req.AdminEmail, hash,
	).Scan(&adminID)
	if err != nil {
		log.Error().Err(err).Str("slug", tenant.Slug).Msg("onboard: create org_admin")
		response.Error(w, http.StatusInternalServerError, "failed to create admin user")
		return
	}

	response.JSON(w, http.StatusCreated, OnboardResp{
		Tenant:     tenant,
		AdminID:    adminID,
		AdminName:  req.AdminName,
		AdminEmail: req.AdminEmail,
	})
}

// ─── Branch handlers ──────────────────────────────────────────────────────────

func (h *Handler) ListBranches(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	branches, err := h.repo.ListBranches(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list branches")
		response.Error(w, http.StatusInternalServerError, "failed to list branches")
		return
	}
	response.JSON(w, http.StatusOK, branches)
}

func (h *Handler) GetBranch(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "branchID")

	branch, err := h.repo.GetBranch(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Msg("get branch")
		response.Error(w, http.StatusInternalServerError, "failed to get branch")
		return
	}
	if branch == nil {
		response.Error(w, http.StatusNotFound, "branch not found")
		return
	}
	response.JSON(w, http.StatusOK, branch)
}

func (h *Handler) CreateBranch(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req CreateBranchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	branch, err := h.repo.CreateBranch(r.Context(), tenant, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create branch")
		response.Error(w, http.StatusInternalServerError, "failed to create branch")
		return
	}
	response.JSON(w, http.StatusCreated, branch)
}

func (h *Handler) UpdateBranch(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "branchID")

	var req UpdateBranchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	branch, err := h.repo.UpdateBranch(r.Context(), tenant, id, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Msg("update branch")
		response.Error(w, http.StatusInternalServerError, "failed to update branch")
		return
	}
	if branch == nil {
		response.Error(w, http.StatusNotFound, "branch not found")
		return
	}
	response.JSON(w, http.StatusOK, branch)
}

// ─── Station handlers ─────────────────────────────────────────────────────────

func (h *Handler) ListAllStations(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stations, err := h.repo.ListAllStations(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list all stations")
		response.Error(w, http.StatusInternalServerError, "failed to list stations")
		return
	}
	response.JSON(w, http.StatusOK, stations)
}

func (h *Handler) ListStations(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	branchID := chi.URLParam(r, "branchID")

	stations, err := h.repo.ListStationsByBranch(r.Context(), tenant, branchID)
	if err != nil {
		log.Error().Err(err).Msg("list stations")
		response.Error(w, http.StatusInternalServerError, "failed to list stations")
		return
	}
	response.JSON(w, http.StatusOK, stations)
}

func (h *Handler) GetStation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "stationID")

	station, err := h.repo.GetStation(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Msg("get station")
		response.Error(w, http.StatusInternalServerError, "failed to get station")
		return
	}
	if station == nil {
		response.Error(w, http.StatusNotFound, "station not found")
		return
	}
	response.JSON(w, http.StatusOK, station)
}

func (h *Handler) CreateStation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req CreateStationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.BranchID) == "" {
		response.Error(w, http.StatusBadRequest, "branch_id is required")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Currency == "" {
		req.Currency = "KES"
	}
	if req.ReceiptNumberFormat == "" {
		req.ReceiptNumberFormat = "RCP-{YYYY}-{SEQ}"
	}

	station, err := h.repo.CreateStation(r.Context(), tenant, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Msg("create station")
		response.Error(w, http.StatusInternalServerError, "failed to create station")
		return
	}
	response.JSON(w, http.StatusCreated, station)
}

func (h *Handler) UpdateStation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "stationID")

	var req UpdateStationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	station, err := h.repo.UpdateStation(r.Context(), tenant, id, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Msg("update station")
		response.Error(w, http.StatusInternalServerError, "failed to update station")
		return
	}
	if station == nil {
		response.Error(w, http.StatusNotFound, "station not found")
		return
	}
	response.JSON(w, http.StatusOK, station)
}

// ─── Pump handlers ────────────────────────────────────────────────────────────

func (h *Handler) ListPumps(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := chi.URLParam(r, "stationID")

	pumps, err := h.repo.ListPumpsByStation(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Msg("list pumps")
		response.Error(w, http.StatusInternalServerError, "failed to list pumps")
		return
	}
	response.JSON(w, http.StatusOK, pumps)
}

func (h *Handler) GetPump(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "pumpID")

	pump, err := h.repo.GetPump(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Msg("get pump")
		response.Error(w, http.StatusInternalServerError, "failed to get pump")
		return
	}
	if pump == nil {
		response.Error(w, http.StatusNotFound, "pump not found")
		return
	}
	response.JSON(w, http.StatusOK, pump)
}

func (h *Handler) CreatePump(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := chi.URLParam(r, "stationID")

	var req CreatePumpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.StationID = stationID // always take from URL, ignore body field
	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	pump, err := h.repo.CreatePump(r.Context(), tenant, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Msg("create pump")
		response.Error(w, http.StatusInternalServerError, "failed to create pump")
		return
	}
	response.JSON(w, http.StatusCreated, pump)
}

func (h *Handler) UpdatePump(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "pumpID")

	var req UpdatePumpReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pump, err := h.repo.UpdatePump(r.Context(), tenant, id, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Msg("update pump")
		response.Error(w, http.StatusInternalServerError, "failed to update pump")
		return
	}
	if pump == nil {
		response.Error(w, http.StatusNotFound, "pump not found")
		return
	}
	response.JSON(w, http.StatusOK, pump)
}

func (h *Handler) DeletePump(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "pumpID")

	err := h.repo.DeletePump(r.Context(), tenant, id, currentUserID(r), clientIP(r))
	if err != nil {
		if errors.Is(err, ErrPumpHasAssociatedData) {
			response.Error(w, http.StatusUnprocessableEntity, "pump has nozzles with sales history; deactivate it instead")
			return
		}
		log.Error().Err(err).Msg("delete pump")
		response.Error(w, http.StatusInternalServerError, "failed to delete pump")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ─── Nozzle handlers ──────────────────────────────────────────────────────────

func (h *Handler) ListNozzlesByStation(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	stationID := chi.URLParam(r, "stationID")

	nozzles, err := h.repo.ListNozzlesByStation(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list nozzles by station")
		response.Error(w, http.StatusInternalServerError, "failed to list nozzles")
		return
	}
	response.JSON(w, http.StatusOK, nozzles)
}

func (h *Handler) ListNozzles(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	pumpID := chi.URLParam(r, "pumpID")

	nozzles, err := h.repo.ListNozzlesByPump(r.Context(), tenant, pumpID)
	if err != nil {
		log.Error().Err(err).Msg("list nozzles")
		response.Error(w, http.StatusInternalServerError, "failed to list nozzles")
		return
	}
	response.JSON(w, http.StatusOK, nozzles)
}

func (h *Handler) GetNozzle(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "nozzleID")

	nozzle, err := h.repo.GetNozzle(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Msg("get nozzle")
		response.Error(w, http.StatusInternalServerError, "failed to get nozzle")
		return
	}
	if nozzle == nil {
		response.Error(w, http.StatusNotFound, "nozzle not found")
		return
	}
	response.JSON(w, http.StatusOK, nozzle)
}

func (h *Handler) CreateNozzle(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	pumpID := chi.URLParam(r, "pumpID")

	var req CreateNozzleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.PumpID = pumpID // always take from URL, ignore body field
	if strings.TrimSpace(req.Label) == "" {
		response.Error(w, http.StatusBadRequest, "label is required")
		return
	}
	if req.FuelProduct != FuelPMS && req.FuelProduct != FuelAGO && req.FuelProduct != FuelDPK {
		response.Error(w, http.StatusBadRequest, "fuel_product must be PMS, AGO, or DPK")
		return
	}

	nozzle, err := h.repo.CreateNozzle(r.Context(), tenant, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Msg("create nozzle")
		response.Error(w, http.StatusInternalServerError, "failed to create nozzle")
		return
	}
	response.JSON(w, http.StatusCreated, nozzle)
}

func (h *Handler) UpdateNozzle(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "nozzleID")

	var req UpdateNozzleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.FuelProduct != nil {
		if *req.FuelProduct != FuelPMS && *req.FuelProduct != FuelAGO && *req.FuelProduct != FuelDPK {
			response.Error(w, http.StatusBadRequest, "fuel_product must be PMS, AGO, or DPK")
			return
		}
	}

	nozzle, err := h.repo.UpdateNozzle(r.Context(), tenant, id, req, currentUserID(r), clientIP(r))
	if err != nil {
		log.Error().Err(err).Msg("update nozzle")
		response.Error(w, http.StatusInternalServerError, "failed to update nozzle")
		return
	}
	if nozzle == nil {
		response.Error(w, http.StatusNotFound, "nozzle not found")
		return
	}
	response.JSON(w, http.StatusOK, nozzle)
}
