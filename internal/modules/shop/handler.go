package shop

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

// ─── Categories ───────────────────────────────────────────────────────────────

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	cats, err := h.repo.ListCategories(r.Context(), tenant)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list product categories")
		response.Error(w, http.StatusInternalServerError, "failed to list categories")
		return
	}
	if cats == nil {
		cats = []ProductCategory{}
	}
	response.JSON(w, http.StatusOK, cats)
}

// ─── Products ─────────────────────────────────────────────────────────────────

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	q := r.URL.Query()
	stationID  := q.Get("station_id")
	categoryID := q.Get("category_id")
	activeOnly := q.Get("active") != "false"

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
		log.Error().Err(err).Msg("get product")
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
	if req.Name == "" || req.CategoryID == "" || req.StationID == "" {
		response.Error(w, http.StatusUnprocessableEntity, "name, category_id and station_id are required")
		return
	}
	if req.SellingPrice < 0 {
		response.Error(w, http.StatusUnprocessableEntity, "selling_price must be >= 0")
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
		log.Error().Err(err).Str("tenant", tenant).Msg("update product")
		response.Error(w, http.StatusInternalServerError, "failed to update product")
		return
	}
	if p == nil {
		response.Error(w, http.StatusNotFound, "product not found")
		return
	}
	response.JSON(w, http.StatusOK, p)
}

// ─── Shop Sales ───────────────────────────────────────────────────────────────

func (h *Handler) ListShopSales(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	shiftID := r.URL.Query().Get("shift_id")
	if shiftID == "" {
		response.Error(w, http.StatusUnprocessableEntity, "shift_id query param required")
		return
	}

	sales, err := h.repo.ListShopSales(r.Context(), tenant, shiftID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list shop sales")
		response.Error(w, http.StatusInternalServerError, "failed to list shop sales")
		return
	}
	if sales == nil {
		sales = []ShopSale{}
	}
	response.JSON(w, http.StatusOK, sales)
}

func (h *Handler) CreateShopSale(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateShopSaleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ShiftID == "" {
		response.Error(w, http.StatusUnprocessableEntity, "shift_id is required")
		return
	}
	if len(req.Items) == 0 {
		response.Error(w, http.StatusUnprocessableEntity, "at least one item is required")
		return
	}

	sale, err := h.repo.CreateShopSale(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create shop sale")
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, sale)
}

func (h *Handler) GetShopSale(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	id := chi.URLParam(r, "saleID")

	sale, err := h.repo.GetShopSale(r.Context(), tenant, id)
	if err != nil {
		log.Error().Err(err).Msg("get shop sale")
		response.Error(w, http.StatusInternalServerError, "failed to get shop sale")
		return
	}
	if sale == nil {
		response.Error(w, http.StatusNotFound, "shop sale not found")
		return
	}
	response.JSON(w, http.StatusOK, sale)
}

func (h *Handler) VoidShopSale(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := chi.URLParam(r, "saleID")

	var req VoidShopSaleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sale, err := h.repo.VoidShopSale(r.Context(), tenant, id, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("void shop sale")
		response.Error(w, http.StatusInternalServerError, "failed to void shop sale")
		return
	}
	if sale == nil {
		response.Error(w, http.StatusNotFound, "shop sale not found or already voided")
		return
	}
	response.JSON(w, http.StatusOK, sale)
}
