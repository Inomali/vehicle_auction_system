package notification

import (
	"github.com/gin-gonic/gin"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/internal/shared/middleware"
	"vehicle_auction_system/internal/shared/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// GetNotifications godoc
// @Summary Get notifications
// @Description Get paginated list of notifications for the authenticated user
// @Tags notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {object} response.Response{data=[]NotificationResponse} "Notifications list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Router /notifications [get]
func (h *Handler) GetNotifications(c *gin.Context) {
	var req NotificationListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	notifications, total, err := h.service.GetNotifications(c.Request.Context(), userID, &req)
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

	response.SuccessWithMeta(c, notifications, &response.Meta{
		Page:       req.Page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// MarkAsRead godoc
// @Summary Mark notification as read
// @Description Mark a specific notification as read
// @Tags notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID"
// @Success 200 {object} response.Response "Marked as read"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Notification not found"
// @Router /notifications/{id}/read [put]
func (h *Handler) MarkAsRead(c *gin.Context) {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	if err := h.service.MarkAsRead(c.Request.Context(), id, userID); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Marked as read", nil)
}

// MarkAllAsRead godoc
// @Summary Mark all notifications as read
// @Description Mark all notifications as read for the authenticated user
// @Tags notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response "All notifications marked as read"
// @Failure 401 {object} response.Response "Unauthorized"
// @Router /notifications/read-all [put]
func (h *Handler) MarkAllAsRead(c *gin.Context) {
	userID := middleware.GetUserID(c)

	if err := h.service.MarkAllAsRead(c.Request.Context(), userID); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "All notifications marked as read", nil)
}

// GetUnreadCount godoc
// @Summary Get unread notification count
// @Description Get the count of unread notifications for the authenticated user
// @Tags notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=map[string]int64} "Unread count"
// @Failure 401 {object} response.Response "Unauthorized"
// @Router /notifications/unread-count [get]
func (h *Handler) GetUnreadCount(c *gin.Context) {
	userID := middleware.GetUserID(c)

	count, err := h.service.GetUnreadCount(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c)
		return
	}

	response.Success(c, gin.H{"unread_count": count})
}
