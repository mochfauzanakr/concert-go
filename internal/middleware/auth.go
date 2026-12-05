package middleware

import (
	"strings"

	"concert-go/internal/domain/model"
	"concert-go/internal/util"

	"github.com/gin-gonic/gin"
)

const UserSessionContextKey = "user_session"

func extractBearerToken(authHeader string) (string, bool) {
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

// AuthMiddleware validates JWT Bearer token and injects UserSession into context
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			util.RespondUnauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		tokenStr, ok := extractBearerToken(authHeader)
		if !ok {
			util.RespondUnauthorized(c, "Invalid Authorization header format")
			c.Abort()
			return
		}
		claims, err := util.ValidateJWT(jwtSecret, tokenStr)
		if err != nil {
			util.RespondUnauthorized(c, err.Error())
			c.Abort()
			return
		}

		session := model.UserSession{
			UserID: claims.UserID,
			Email:  claims.Email,
			RoleID: claims.RoleID,
		}

		c.Set(UserSessionContextKey, session)
		c.Next()
	}
}

// OptionalAuthMiddleware injects UserSession into context when a valid JWT Bearer token
// is present, and otherwise allows the request to proceed unauthenticated.
func OptionalAuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if token, ok := extractBearerToken(authHeader); ok {
			if claims, err := util.ValidateJWT(jwtSecret, token); err == nil {
				c.Set(UserSessionContextKey, model.UserSession{
					UserID: claims.UserID,
					Email:  claims.Email,
					RoleID: claims.RoleID,
				})
			}
		}
		c.Next()
	}
}

// GetUserSession extracts UserSession from gin.Context
func GetUserSession(c *gin.Context) (*model.UserSession, bool) {
	val, exists := c.Get(UserSessionContextKey)
	if !exists {
		return nil, false
	}
	session, ok := val.(model.UserSession)
	return &session, ok
}
