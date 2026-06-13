package middleware

import (
	"github.com/gin-gonic/gin"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/internal/shared/response"
)

// SellerMiddleware allows only seller and admin roles
func SellerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRole(c)
		if role != "seller" && role != "admin" {
			response.Error(c, appErrors.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}

// BuyerMiddleware allows buyer, seller, and admin roles (any authenticated user)
func BuyerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRole(c)
		if role != "buyer" && role != "seller" && role != "admin" {
			response.Error(c, appErrors.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}

// SellerOrAdminMiddleware allows seller and admin roles
func SellerOrAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRole(c)
		if role != "seller" && role != "admin" {
			response.Error(c, appErrors.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}
