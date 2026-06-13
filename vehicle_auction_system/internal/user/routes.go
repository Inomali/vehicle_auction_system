package user

import (
	"github.com/gin-gonic/gin"
	"vehicle_auction_system/internal/shared/middleware"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtManager *jwtPkg.JWTManager) {
	users := router.Group("/users")
	users.Use(middleware.AuthMiddleware(jwtManager))
	{
		users.GET("/me", handler.GetProfile)
		users.PUT("/me", handler.UpdateProfile)
		users.POST("/documents", handler.SubmitDocument)
		users.GET("/documents", handler.GetDocument)
		users.POST("/apply-seller", handler.ApplySeller)
	}

	// Favorites - spec bo'yicha /api/v1/favorites
	favorites := router.Group("/favorites")
	favorites.Use(middleware.AuthMiddleware(jwtManager))
	{
		favorites.POST("", handler.AddFavorite)
		favorites.DELETE("/:auction_id", handler.RemoveFavorite)
		favorites.GET("", handler.GetFavorites)
	}
}
