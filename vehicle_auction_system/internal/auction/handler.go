package auction

import (
	"crypto/md5"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/internal/shared/response"
	"vehicle_auction_system/internal/shared/validator"
	cachePkg "vehicle_auction_system/pkg/cache"
)

type Handler struct {
	service Service
	cache   *cachePkg.Service
}

func NewHandler(service Service, cache ...*cachePkg.Service) *Handler {
	h := &Handler{service: service}
	if len(cache) > 0 {
		h.cache = cache[0]
	}
	return h
}

// Create godoc
// @Summary Create a new auction
// @Description Create a new auction for a plate (seller/admin only)
// @Tags auctions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateAuctionRequest true "Auction creation data"
// @Success 201 {object} response.Response{data=AuctionResponse} "Auction created successfully"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /auctions [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateAuctionRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	result, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Created(c, result)
}

// GetByID godoc
// @Summary Get auction by ID
// @Description Get detailed information about a specific auction
// @Tags auctions
// @Accept json
// @Produce json
// @Param id path string true "Auction ID"
// @Success 200 {object} response.Response{data=AuctionResponse} "Auction details"
// @Failure 404 {object} response.Response "Auction not found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /auctions/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	// Try cache first
	cacheKey := fmt.Sprintf("cache:auctions:detail:%s", id)
	var cached AuctionResponse
	if h.cache != nil && h.cache.Get(c.Request.Context(), cacheKey, &cached) {
		response.Success(c, cached)
		return
	}

	result, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	// Cache result
	if h.cache != nil {
		h.cache.Set(c.Request.Context(), cacheKey, result, 10*time.Second)
	}

	response.Success(c, result)
}

// Update godoc
// @Summary Update an auction
// @Description Update an existing auction's information
// @Tags auctions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Auction ID"
// @Param request body UpdateAuctionRequest true "Auction update data"
// @Success 200 {object} response.Response{data=AuctionResponse} "Auction updated successfully"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Auction not found"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /auctions/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")

	var req UpdateAuctionRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	result, err := h.service.Update(c.Request.Context(), id, &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, result)
}

// List godoc
// @Summary List auctions
// @Description Get a paginated list of auctions with optional filters
// @Tags auctions
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param status query string false "Filter by status (pending, active, completed, cancelled)"
// @Param region query string false "Filter by region"
// @Param min_price query number false "Minimum price filter"
// @Param max_price query number false "Maximum price filter"
// @Success 200 {object} response.Response{data=[]AuctionResponse,meta=response.Meta} "List of auctions"
// @Failure 422 {object} response.Response "Validation Error"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /auctions [get]
func (h *Handler) List(c *gin.Context) {
	var req AuctionListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	// Try cache
	cacheKey := fmt.Sprintf("cache:auctions:list:%x", md5.Sum([]byte(fmt.Sprintf("%+v", req))))
	type cachedList struct {
		Auctions []AuctionResponse `json:"auctions"`
		Total    int64             `json:"total"`
	}
	var cached cachedList
	if h.cache != nil && h.cache.Get(c.Request.Context(), cacheKey, &cached) {
		perPage := req.PerPage
		if perPage < 1 {
			perPage = 20
		}
		totalPages := (cached.Total + int64(perPage) - 1) / int64(perPage)
		response.SuccessWithMeta(c, cached.Auctions, &response.Meta{
			Page:       req.Page,
			PerPage:    perPage,
			Total:      cached.Total,
			TotalPages: totalPages,
		})
		return
	}

	auctions, total, err := h.service.List(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	// Cache result
	if h.cache != nil {
		h.cache.Set(c.Request.Context(), cacheKey, cachedList{Auctions: auctions, Total: total}, 30*time.Second)
	}

	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}
	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, auctions, &response.Meta{
		Page:       req.Page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// Start godoc
// @Summary Start an auction
// @Description Start a scheduled auction (admin only)
// @Tags auctions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Auction ID"
// @Success 200 {object} response.Response "Auction started"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Auction not found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /auctions/{id}/start [post]
func (h *Handler) Start(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.StartAuction(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Auction started", nil)
}

// Cancel godoc
// @Summary Cancel an auction
// @Description Cancel a pending or active auction
// @Tags auctions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Auction ID"
// @Success 200 {object} response.Response "Auction cancelled"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Auction not found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /auctions/{id}/cancel [post]
func (h *Handler) Cancel(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.CancelAuction(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Auction cancelled", nil)
}

// End godoc
// @Summary End an auction
// @Description End an active auction (admin only)
// @Tags auctions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Auction ID"
// @Success 200 {object} response.Response "Auction ended"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Auction not found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /auctions/{id}/end [post]
func (h *Handler) End(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.EndAuction(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Auction ended", nil)
}

// Schedule godoc
// @Summary Schedule an auction
// @Description Schedule a pending auction for its defined start time
// @Tags auctions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Auction ID"
// @Success 200 {object} response.Response "Auction scheduled"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Auction not found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /auctions/{id}/schedule [post]
func (h *Handler) Schedule(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.ScheduleAuction(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Auction scheduled", nil)
}
