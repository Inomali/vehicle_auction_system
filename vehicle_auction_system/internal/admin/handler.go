package admin

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/response"
	"vehicle_auction_system/pkg/logger"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

// GetDashboard godoc
// @Summary Get admin dashboard
// @Description Get dashboard statistics for the admin panel
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=DashboardStats} "Dashboard statistics"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Router /admin/dashboard [get]
func (h *Handler) GetDashboard(c *gin.Context) {
	stats, err := h.repo.GetDashboardStats(c.Request.Context())
	if err != nil {
		logger.Log.Errorf("Failed to get dashboard stats: %v", err)
		response.InternalError(c)
		return
	}

	response.Success(c, stats)
}

// GetAuditLogs godoc
// @Summary Get audit logs
// @Description Get paginated list of system audit logs
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {object} response.Response{data=[]AuditLog} "Audit logs"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Router /admin/audit-logs [get]
func (h *Handler) GetAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	logs, total, err := h.repo.GetAuditLogs(c.Request.Context(), page, perPage)
	if err != nil {
		logger.Log.Errorf("Failed to get audit logs: %v", err)
		response.InternalError(c)
		return
	}

	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, logs, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetUsers godoc
// @Summary Get users list
// @Description Get paginated list of users with optional search and status filter
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param search query string false "Search by name or email"
// @Param status query string false "Filter by status"
// @Success 200 {object} response.Response "Users list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Router /admin/users [get]
func (h *Handler) GetUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	search := c.Query("search")
	status := c.Query("status")

	users, total, err := h.repo.GetUsers(c.Request.Context(), page, perPage, search, status)
	if err != nil {
		logger.Log.Errorf("Failed to get users: %v", err)
		response.InternalError(c)
		return
	}

	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, users, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetAuctions godoc
// @Summary Get auctions list
// @Description Get paginated list of auctions with optional status filter
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param status query string false "Filter by auction status"
// @Success 200 {object} response.Response "Auctions list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Router /admin/auctions [get]
func (h *Handler) GetAuctions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	status := c.Query("status")

	auctions, total, err := h.repo.GetAuctions(c.Request.Context(), page, perPage, status)
	if err != nil {
		logger.Log.Errorf("Failed to get auctions: %v", err)
		response.InternalError(c)
		return
	}

	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, auctions, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetPayments godoc
// @Summary Get payments list
// @Description Get paginated list of payments with optional status filter
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param status query string false "Filter by payment status"
// @Success 200 {object} response.Response "Payments list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Router /admin/payments [get]
func (h *Handler) GetPayments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	status := c.Query("status")

	payments, total, err := h.repo.GetPayments(c.Request.Context(), page, perPage, status)
	if err != nil {
		logger.Log.Errorf("Failed to get payments: %v", err)
		response.InternalError(c)
		return
	}

	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, payments, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// BlockUser godoc
// @Summary Block a user
// @Description Block a user account and invalidate their tokens
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response "User blocked successfully"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Failure 404 {object} response.Response "User not found"
// @Router /admin/users/{id}/block [post]
func (h *Handler) BlockUser(c *gin.Context) {
	userID := c.Param("id")

	if err := h.repo.BlockUser(c.Request.Context(), userID); err != nil {
		logger.Log.Errorf("Failed to block user: %v", err)
		response.InternalError(c)
		return
	}

	// Invalidate all refresh tokens
	_ = h.repo.DeleteUserRefreshTokens(c.Request.Context(), userID)

	response.SuccessWithMessage(c, "User blocked successfully", nil)
}

// UnblockUser godoc
// @Summary Unblock a user
// @Description Unblock a previously blocked user account
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response "User unblocked successfully"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Failure 404 {object} response.Response "User not found"
// @Router /admin/users/{id}/unblock [post]
func (h *Handler) UnblockUser(c *gin.Context) {
	userID := c.Param("id")

	if err := h.repo.UnblockUser(c.Request.Context(), userID); err != nil {
		logger.Log.Errorf("Failed to unblock user: %v", err)
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "User unblocked successfully", nil)
}

// ApproveSeller godoc
// @Summary Approve user as seller
// @Description Upgrade a buyer's role to seller
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response "User approved as seller"
// @Failure 400 {object} response.Response "User not eligible"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Failure 404 {object} response.Response "User not found"
// @Router /admin/users/{id}/approve-seller [post]
func (h *Handler) ApproveSeller(c *gin.Context) {
	userID := c.Param("id")

	// Check current role
	role, err := h.repo.GetUserRole(c.Request.Context(), userID)
	if err != nil {
		logger.Log.Errorf("Failed to get user role: %v", err)
		response.InternalError(c)
		return
	}

	if role != "buyer" {
		response.ValidationError(c, "User is not eligible for seller role change (must be buyer)")
		return
	}

	if err := h.repo.UpdateUserRole(c.Request.Context(), userID, "seller"); err != nil {
		logger.Log.Errorf("Failed to approve seller: %v", err)
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "User approved as seller", nil)
}

// ApproveDocument godoc
// @Summary Approve a document
// @Description Approve a user's uploaded document
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Document ID"
// @Success 200 {object} response.Response "Document approved"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Failure 404 {object} response.Response "Document not found"
// @Router /admin/documents/{id}/approve [post]
func (h *Handler) ApproveDocument(c *gin.Context) {
	docID := c.Param("id")

	if err := h.repo.ApproveDocument(c.Request.Context(), docID); err != nil {
		logger.Log.Errorf("Failed to approve document: %v", err)
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Document approved", nil)
}

// RejectDocument godoc
// @Summary Reject a document
// @Description Reject a user's uploaded document
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Document ID"
// @Success 200 {object} response.Response "Document rejected"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Failure 404 {object} response.Response "Document not found"
// @Router /admin/documents/{id}/reject [post]
func (h *Handler) RejectDocument(c *gin.Context) {
	docID := c.Param("id")

	if err := h.repo.RejectDocument(c.Request.Context(), docID); err != nil {
		logger.Log.Errorf("Failed to reject document: %v", err)
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Document rejected", nil)
}

// GetSellerApplications godoc
// @Summary Get seller applications
// @Description Get paginated list of seller role applications
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {object} response.Response "Seller applications list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 403 {object} response.Response "Forbidden"
// @Router /admin/seller-applications [get]
func (h *Handler) GetSellerApplications(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	apps, total, err := h.repo.GetSellerApplications(c.Request.Context(), page, perPage)
	if err != nil {
		logger.Log.Errorf("Failed to get seller applications: %v", err)
		response.InternalError(c)
		return
	}

	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, apps, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}
