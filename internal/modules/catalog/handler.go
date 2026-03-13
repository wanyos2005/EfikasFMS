package catalog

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

// ─── Categories ────────────────────────────────────────────────────────────────

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	cats, err := h.repo.ListCategories(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list categories")
		response.Error(w, http.StatusInternalServerError, "failed to list categories")
		return
	}
	if cats == nil {
		cats = []ProductCategory{}
	}
	response.JSON(w, http.StatusOK, cats)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	var req CreateCategoryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	cat, err := h.repo.CreateCategory(r.Context(), tenant, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create category")
		response.Error(w, http.StatusInternalServerError, "failed to create category")
		return
	}
	response.JSON(w, http.StatusCreated, cat)
}

// ─── Products ─────────────────────────────────────────────────────────────────

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	tenant     := middleware.TenantFromCtx(r.Context())
	stationID  := r.URL.Query().Get("station_id")
	categoryID := r.URL.Query().Get("category_id")
	activeOnly := r.URL.Query().Get("active") != "false"

	products, err := h.repo.ListProducts(r.Context(), tenant, stationID, categoryID, activeOnly)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list products")
		response.Error(w, http.StatusInternalServerError, "failed to list products")
		return
	}
	if products == nil {
		products = []Product{}
	}
	response.JSON(w, http.StatusOK, products)
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "productID")

	p, err := h.repo.GetProduct(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("get product")
		response.Error(w, http.StatusInternalServerError, "failed to get product")
		return
	}
	if p == nil {
		response.Error(w, http.StatusNotFound, "product not found")
		return
	}
	response.JSON(w, http.StatusOK, p)
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req CreateProductReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.StationID == "" || req.CategoryID == "" {
		response.Error(w, http.StatusBadRequest, "name, station_id and category_id are required")
		return
	}
	p, err := h.repo.CreateProduct(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create product")
		response.Error(w, http.StatusInternalServerError, "failed to create product")
		return
	}
	response.JSON(w, http.StatusCreated, p)
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "productID")

	var req UpdateProductReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	p, err := h.repo.UpdateProduct(r.Context(), tenant, id, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("id", id).Msg("update product")
		response.Error(w, http.StatusInternalServerError, "failed to update product")
		return
	}
	if p == nil {
		response.Error(w, http.StatusNotFound, "product not found")
		return
	}
	response.JSON(w, http.StatusOK, p)
}
