package admin

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware(jwtManager), middleware.AdminMiddleware())
	{
		admin.GET("/dashboard", handler.GetDashboard)
		admin.GET("/users", handler.GetUsers)
		admin.GET("/auctions", handler.GetAuctions)
		admin.GET("/payments", handler.GetPayments)
		admin.GET("/audit-logs", handler.GetAuditLogs)

		// User management
		admin.POST("/users/:id/block", handler.BlockUser)
		admin.POST("/users/:id/unblock", handler.UnblockUser)
		admin.POST("/users/:id/approve-seller", handler.ApproveSeller)

		// Document management
		admin.POST("/documents/:id/approve", handler.ApproveDocument)
		admin.POST("/documents/:id/reject", handler.RejectDocument)

		// Seller applications
		admin.GET("/seller-applications", handler.GetSellerApplications)
	}
}
