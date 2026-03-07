package coa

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

// ListAccounts  GET /coa?type=expense
func (h *Handler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	accountType := r.URL.Query().Get("type") // optional filter

	list, err := h.repo.List(r.Context(), tenant, accountType)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list coa")
		response.Error(w, http.StatusInternalServerError, "failed to list accounts")
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// GetAccount  GET /coa/{id}
func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "id")

	a, err := h.repo.Get(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("get coa")
		response.Error(w, http.StatusInternalServerError, "failed to get account")
		return
	}
	if a == nil {
		response.Error(w, http.StatusNotFound, "account not found")
		return
	}
	response.JSON(w, http.StatusOK, a)
}

// CreateAccount  POST /coa
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())

	var req CreateAccountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Code == "" || req.Name == "" || req.Type == "" {
		response.Error(w, http.StatusBadRequest, "code, name and type are required")
		return
	}
	validTypes := map[string]bool{"asset": true, "liability": true, "revenue": true, "expense": true, "equity": true}
	if !validTypes[req.Type] {
		response.Error(w, http.StatusBadRequest, "type must be one of: asset, liability, revenue, expense, equity")
		return
	}

	a, err := h.repo.Create(r.Context(), tenant, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create coa")
		response.Error(w, http.StatusInternalServerError, "failed to create account")
		return
	}
	response.JSON(w, http.StatusCreated, a)
}

// UpdateAccount  PATCH /coa/{id}
func (h *Handler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "id")

	var req UpdateAccountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	a, err := h.repo.Update(r.Context(), tenant, id, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("update coa")
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, a)
}

// DeleteAccount  DELETE /coa/{id}
func (h *Handler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "id")

	if err := h.repo.Delete(r.Context(), tenant, id); err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("delete coa")
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "account deactivated"})
}
