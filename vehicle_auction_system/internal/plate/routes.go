package plate

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	// Public routes
	plates := router.Group("/plates")
	{
		plates.GET("", handler.List)
		plates.GET("/:id", handler.GetByID)
	}

	// Regions (public)
	router.GET("/regions", handler.GetRegions)

	// Seller/Admin routes
	adminPlates := router.Group("/plates")
	adminPlates.Use(middleware.AuthMiddleware(jwtManager), middleware.SellerOrAdminMiddleware())
	{
		adminPlates.POST("", handler.Create)
		adminPlates.PUT("/:id", handler.Update)
		adminPlates.DELETE("/:id", handler.Delete)
		adminPlates.POST("/:id/images", handler.UploadImages)
	}
}
