package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/internal/shared/response"
	jwtPkg "vehicle_auction_system/pkg/jwt"
)

const (
	AuthorizationHeader = "Authorization"
	BearerPrefix        = "Bearer "
	ContextUserID       = "user_id"
	ContextUserRole     = "user_role"
)

func AuthMiddleware(jwtManager *jwtPkg.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(AuthorizationHeader)
		if header == "" {
			response.Error(c, appErrors.ErrUnauthorized)
			c.Abort()
			return
		}

		if !strings.HasPrefix(header, BearerPrefix) {
			response.Error(c, appErrors.ErrTokenInvalid)
			c.Abort()
			return
		}

		token := strings.TrimPrefix(header, BearerPrefix)
		claims, err := jwtManager.ValidateAccessToken(token)
		if err != nil {
			if err == jwtPkg.ErrExpiredToken {
				response.Error(c, appErrors.ErrTokenExpired)
			} else {
				response.Error(c, appErrors.ErrTokenInvalid)
			}
			c.Abort()
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextUserRole, claims.Role)
		c.Next()
	}
}

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(ContextUserRole)
		if !exists || role.(string) != "admin" {
			response.Error(c, appErrors.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}

func OptionalAuthMiddleware(jwtManager *jwtPkg.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(AuthorizationHeader)
		if header == "" {
			c.Next()
			return
		}

		if !strings.HasPrefix(header, BearerPrefix) {
			c.Next()
			return
		}

		token := strings.TrimPrefix(header, BearerPrefix)
		claims, err := jwtManager.ValidateAccessToken(token)
		if err == nil {
			c.Set(ContextUserID, claims.UserID)
			c.Set(ContextUserRole, claims.Role)
		}

		c.Next()
	}
}

func GetUserID(c *gin.Context) string {
	userID, _ := c.Get(ContextUserID)
	if userID == nil {
		return ""
	}
	return userID.(string)
}

func GetUserRole(c *gin.Context) string {
	role, _ := c.Get(ContextUserRole)
	if role == nil {
		return ""
	}
	return role.(string)
}
