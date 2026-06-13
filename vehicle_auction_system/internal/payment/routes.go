package payment

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	payments := router.Group("/payments")
	{
		// Protected routes
		protected := payments.Group("")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			protected.POST("", handler.CreatePayment)
			protected.GET("/history", handler.ListPayments)
			protected.GET("/:id", handler.GetPayment)
		}

		// Payment provider callbacks (public - called by payment providers)
		payments.POST("/payme/callback", handler.PaymeCallback)
		payments.POST("/click/callback", handler.ClickCallback)
	}
}
