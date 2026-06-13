package auction

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	// Public routes
	auctions := router.Group("/auctions")
	{
		auctions.GET("", handler.List)
		auctions.GET("/:id", handler.GetByID)
	}

	// Seller routes (seller or admin can create/manage auctions)
	sellerAuctions := router.Group("/auctions")
	sellerAuctions.Use(middleware.AuthMiddleware(jwtManager), middleware.SellerOrAdminMiddleware())
	{
		sellerAuctions.POST("", handler.Create)
		sellerAuctions.PUT("/:id", handler.Update)
		sellerAuctions.POST("/:id/schedule", handler.Schedule)
		sellerAuctions.POST("/:id/cancel", handler.Cancel)
	}

	// Admin-only routes
	adminAuctions := router.Group("/auctions")
	adminAuctions.Use(middleware.AuthMiddleware(jwtManager), middleware.AdminMiddleware())
	{
		adminAuctions.POST("/:id/start", handler.Start)
		adminAuctions.POST("/:id/end", handler.End)
		adminAuctions.POST("/:id/finish", handler.End)
	}
}
