package middleware

import (
	"strings"

	"mall-admin-server/pkg/jwt"
	"mall-admin-server/pkg/response"

	"github.com/gin-gonic/gin"
)

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			response.Error(c, 401, "请先登录")
			c.Abort()
			return
		}
		claims, err := jwt.ParseToken(strings.TrimPrefix(authHeader, "Bearer "), secret)
		if err != nil {
			response.Error(c, 401, "Token已过期，请重新登录")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role_id", claims.RoleID)
		c.Next()
	}
}
