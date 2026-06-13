package payment

import (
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

// CreatePayment godoc
// @Summary Create a payment
// @Description Create a new payment for an auction
// @Tags payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePaymentRequest true "Payment data"
// @Success 201 {object} response.Response{data=PaymentResponse} "Payment created"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /payments [post]
func (h *Handler) CreatePayment(c *gin.Context) {
	var req CreatePaymentRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.service.CreatePayment(c.Request.Context(), userID, &req)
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

// GetPayment godoc
// @Summary Get payment by ID
// @Description Get a specific payment details by its ID
// @Tags payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Payment ID"
// @Success 200 {object} response.Response{data=PaymentResponse} "Payment details"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Payment not found"
// @Router /payments/{id} [get]
func (h *Handler) GetPayment(c *gin.Context) {
	id := c.Param("id")

	result, err := h.service.GetPayment(c.Request.Context(), id)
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

// ListPayments godoc
// @Summary List payment history
// @Description Get paginated list of payments for the authenticated user
// @Tags payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param status query string false "Filter by payment status"
// @Success 200 {object} response.Response{data=[]PaymentResponse} "Payments list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Router /payments/history [get]
func (h *Handler) ListPayments(c *gin.Context) {
	var req PaymentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	payments, total, err := h.service.ListPayments(c.Request.Context(), userID, &req)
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

	response.SuccessWithMeta(c, payments, &response.Meta{
		Page:       req.Page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// PaymeCallback godoc
// @Summary Handle Payme payment callback
// @Description Process webhook callback from Payme payment provider
// @Tags payments
// @Accept json
// @Produce json
// @Param request body PaymeCallbackRequest true "Payme callback data"
// @Success 200 {object} map[string]interface{} "Callback processed"
// @Failure 400 {object} response.Response "Bad Request"
// @Router /payments/payme/callback [post]
func (h *Handler) PaymeCallback(c *gin.Context) {
	var req PaymeCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	result, err := h.service.HandlePaymeCallback(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	c.JSON(200, result)
}

// ClickCallback godoc
// @Summary Handle Click payment callback
// @Description Process webhook callback from Click payment provider
// @Tags payments
// @Accept json
// @Produce json
// @Param request body ClickCallbackRequest true "Click callback data"
// @Success 200 {object} map[string]interface{} "Callback processed"
// @Failure 400 {object} response.Response "Bad Request"
// @Router /payments/click/callback [post]
func (h *Handler) ClickCallback(c *gin.Context) {
	var req ClickCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	result, err := h.service.HandleClickCallback(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	c.JSON(200, result)
}
