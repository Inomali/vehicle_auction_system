package bid

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

// RegisterRoutes registers bid routes (used when rate limiting is NOT applied externally).
// When rate limiting is applied in main.go, this function is not called.
func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	// Public routes
	bids := router.Group("/bids")
	{
		bids.GET("/auction/:auction_id", handler.GetBidsByAuction)
	}

	// Spec-compatible route: GET /auctions/{id}/bids
	router.GET("/auctions/:auction_id/bids", handler.GetBidsByAuction)

	// Protected routes
	protectedBids := router.Group("/bids")
	protectedBids.Use(middleware.AuthMiddleware(jwtManager))
	{
		protectedBids.POST("", handler.PlaceBid)
		protectedBids.POST("/deposit", handler.PayDeposit)
		protectedBids.GET("/my", handler.GetMyBids)
	}
}
