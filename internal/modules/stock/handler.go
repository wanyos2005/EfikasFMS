package stock

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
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

// resolveStation returns the station_id from the request, preferring an explicit
// query param / body field (for managers) over the JWT claim (for cashiers).
func resolveStation(fromBody, fromJWT string) string {
	if fromBody != "" {
		return fromBody
	}
	return fromJWT
}

// ─── Tanks ────────────────────────────────────────────────────────────────────

func (h *Handler) ListTanks(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	orgLevel := claims.Role == "super_admin" || claims.Role == "org_admin" || claims.Role == "branch_manager"
	if stationID == "" && !orgLevel {
		response.Error(w, http.StatusBadRequest, "station_id is required (query param or cashier JWT)")
		return
	}

	tanks, err := h.repo.ListTanks(r.Context(), tenant, stationID)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list tanks")
		response.Error(w, http.StatusInternalServerError, "failed to list tanks")
		return
	}
	if tanks == nil {
		tanks = []Tank{}
	}
	response.JSON(w, http.StatusOK, tanks)
}

func (h *Handler) CreateTank(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateTankReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	stationID := resolveStation(req.StationID, claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required (body field or cashier JWT)")
		return
	}
	if req.Name == "" || req.FuelProduct == "" {
		response.Error(w, http.StatusBadRequest, "name and fuel_product are required")
		return
	}
	if req.CapacityLitres <= 0 {
		response.Error(w, http.StatusBadRequest, "capacity_litres must be positive")
		return
	}

	tank, err := h.repo.CreateTank(r.Context(), tenant, stationID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create tank")
		response.Error(w, http.StatusInternalServerError, "failed to create tank")
		return
	}
	response.JSON(w, http.StatusCreated, tank)
}

// ─── Dips ─────────────────────────────────────────────────────────────────────

func (h *Handler) ListDips(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	tankID := chi.URLParam(r, "tankID")

	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}

	dips, err := h.repo.ListDips(r.Context(), tenant, tankID, limit)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Str("tank_id", tankID).Msg("list dips")
		response.Error(w, http.StatusInternalServerError, "failed to list dips")
		return
	}
	if dips == nil {
		dips = []TankDip{}
	}
	response.JSON(w, http.StatusOK, dips)
}

func (h *Handler) CreateDip(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	tankID := chi.URLParam(r, "tankID")
	if tankID == "" {
		response.Error(w, http.StatusBadRequest, "tank_id is required")
		return
	}

	var req CreateDipReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.TankID = tankID
	if req.DipCm < 0 || req.VolumeLitres < 0 {
		response.Error(w, http.StatusBadRequest, "dip_cm and volume_litres must be non-negative")
		return
	}

	dip, err := h.repo.CreateDip(r.Context(), tenant, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create dip")
		response.Error(w, http.StatusInternalServerError, "failed to record dip")
		return
	}
	response.JSON(w, http.StatusCreated, dip)
}

// ─── Deliveries ───────────────────────────────────────────────────────────────

func (h *Handler) ListDeliveries(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	stationID := resolveStation(r.URL.Query().Get("station_id"), claims.StationID)
	orgLevel := claims.Role == "super_admin" || claims.Role == "org_admin" || claims.Role == "branch_manager"
	if stationID == "" && !orgLevel {
		response.Error(w, http.StatusBadRequest, "station_id is required (query param or cashier JWT)")
		return
	}

	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}

	deliveries, err := h.repo.ListDeliveries(r.Context(), tenant, stationID, limit)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("list deliveries")
		response.Error(w, http.StatusInternalServerError, "failed to list deliveries")
		return
	}
	if deliveries == nil {
		deliveries = []Delivery{}
	}
	response.JSON(w, http.StatusOK, deliveries)
}

func (h *Handler) CreateDelivery(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateDeliveryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	stationID := resolveStation(req.StationID, claims.StationID)
	if stationID == "" {
		response.Error(w, http.StatusBadRequest, "station_id is required (body field or cashier JWT)")
		return
	}
	if req.TankID == "" || req.FuelProduct == "" || req.Supplier == "" {
		response.Error(w, http.StatusBadRequest, "tank_id, fuel_product, and supplier are required")
		return
	}
	if req.QuantityLitres <= 0 {
		response.Error(w, http.StatusBadRequest, "quantity_litres must be positive")
		return
	}

	delivery, err := h.repo.CreateDelivery(r.Context(), tenant, stationID, claims.UserID, req)
	if err != nil {
		log.Error().Err(err).Str("tenant", tenant).Msg("create delivery")
		response.Error(w, http.StatusInternalServerError, "failed to record delivery")
		return
	}
	response.JSON(w, http.StatusCreated, delivery)
}

func (h *Handler) UpdateDeliveryCostPrice(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromCtx(r.Context())
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	deliveryID := chi.URLParam(r, "delivID")

	var req UpdateDeliveryCostReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.CostPricePerLitre < 0 {
		response.Error(w, http.StatusBadRequest, "cost_price_per_litre must be non-negative")
		return
	}

	delivery, err := h.repo.UpdateDeliveryCostPrice(r.Context(), tenant, deliveryID, req, claims.UserID, r.RemoteAddr)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "delivery not found")
			return
		}
		log.Error().Err(err).Str("tenant", tenant).Msg("update delivery cost price")
		response.Error(w, http.StatusInternalServerError, "failed to update delivery cost price")
		return
	}
	response.JSON(w, http.StatusOK, delivery)
}
