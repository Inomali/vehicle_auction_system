package notification

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	notifications := router.Group("/notifications")
	notifications.Use(middleware.AuthMiddleware(jwtManager))
	{
		notifications.GET("", handler.GetNotifications)
		notifications.GET("/unread-count", handler.GetUnreadCount)
		notifications.PUT("/:id/read", handler.MarkAsRead)
		notifications.PUT("/read-all", handler.MarkAllAsRead)
	}
}
