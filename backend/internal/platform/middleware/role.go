package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole 要求指定角色的中间件
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "未获取到用户角色"})
			c.Abort()
			return
		}

		roleStr, ok := role.(string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "用户角色信息无效"})
			c.Abort()
			return
		}

		for _, allowed := range roles {
			if roleStr == allowed {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "权限不足"})
		c.Abort()
	}
}

// RequireAdmin 要求管理员角色的中间件
func RequireAdmin() gin.HandlerFunc {
	return RequireRole("admin")
}
