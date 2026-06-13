package bid

import (
	"strconv"

	"github.com/gin-gonic/gin"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/internal/shared/middleware"
	"vehicle_auction_system/internal/shared/response"
	"vehicle_auction_system/internal/shared/validator"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// PlaceBid godoc
// @Summary Place a bid on an auction
// @Description Place a new bid on an active auction
// @Tags bids
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body PlaceBidRequest true "Bid data"
// @Success 201 {object} response.Response{data=BidResponse} "Bid placed successfully"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /bids [post]
func (h *Handler) PlaceBid(c *gin.Context) {
	var req PlaceBidRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.service.PlaceBid(c.Request.Context(), userID, &req)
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

// GetBidsByAuction godoc
// @Summary Get bids for an auction
// @Description Get paginated list of bids for a specific auction
// @Tags bids
// @Accept json
// @Produce json
// @Param id path string true "Auction ID"
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {object} response.Response{data=[]BidResponse} "Bids list"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 404 {object} response.Response "Auction not found"
// @Router /auctions/{id}/bids [get]
func (h *Handler) GetBidsByAuction(c *gin.Context) {
	var req BidListRequest
	// Support both :auction_id and :id params
	req.AuctionID = c.Param("auction_id")
	if req.AuctionID == "" {
		req.AuctionID = c.Param("id")
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	bids, total, err := h.service.GetBidsByAuction(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}
	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, bids, &response.Meta{
		Page:       req.Page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// PayDeposit godoc
// @Summary Pay deposit for an auction
// @Description Pay the required deposit to participate in an auction
// @Tags bids
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body PayDepositRequest true "Deposit payment data"
// @Success 200 {object} response.Response "Deposit paid successfully"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /bids/deposit [post]
func (h *Handler) PayDeposit(c *gin.Context) {
	var req PayDepositRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	if err := h.service.PayDeposit(c.Request.Context(), userID, &req); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Deposit paid successfully", nil)
}

// GetMyBids godoc
// @Summary Get my bids
// @Description Get paginated list of bids placed by the authenticated user
// @Tags bids
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {object} response.Response{data=[]BidResponse} "My bids list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Router /bids/my [get]
func (h *Handler) GetMyBids(c *gin.Context) {
	page := 1
	perPage := 20

	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			page = v
		}
	}
	if pp := c.Query("per_page"); pp != "" {
		if v, err := strconv.Atoi(pp); err == nil {
			perPage = v
		}
	}

	userID := middleware.GetUserID(c)
	bids, total, err := h.service.GetMyBids(c.Request.Context(), userID, page, perPage)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, bids, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}
