package auth

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

// RegisterRoutes registers auth routes (used when rate limiting is NOT applied externally).
// When rate limiting is applied in main.go, this function is not called.
func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
		auth.POST("/refresh", handler.RefreshToken)
		auth.POST("/logout", handler.Logout)
	}

	// Protected routes
	protected := router.Group("/auth")
	protected.Use(middleware.AuthMiddleware(jwtManager))
	{
		protected.GET("/profile", handler.GetProfile)
		protected.PUT("/change-password", handler.ChangePassword)
	}
}
