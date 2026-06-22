package jwt

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/golang-jwt/jwt/v5"
)

// JWTAuthMiddleware JWT认证中间件（支持Redis黑名单和用户禁用检查）
func JWTAuthMiddleware(redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取Token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未提供认证令牌"})
			c.Abort()
			return
		}

		// 解析Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "认证令牌格式错误"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 验证Token
		claims, err := ValidateToken(tokenString)
		if err != nil {
			if err == jwt.ErrSignatureInvalid {
				c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "认证令牌签名无效"})
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "认证令牌无效或已过期"})
			}
			c.Abort()
			return
		}

		// 如果Redis可用，检查Token黑名单和用户禁用状态
		if redisClient != nil {
			ctx := c.Request.Context()

			// 检查Token是否在黑名单中（用户主动退出）
			tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(tokenString)))
			blacklistKey := fmt.Sprintf("blacklist:token:%s", tokenHash)
			exists, _ := redisClient.Exists(ctx, blacklistKey).Result()
			if exists > 0 {
				c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "认证令牌已失效，请重新登录"})
				c.Abort()
				return
			}

			// 检查用户是否已被禁用（管理员禁用用户）
			disabledKey := fmt.Sprintf("user:session:disabled:%d", claims.UserID)
			exists, _ = redisClient.Exists(ctx, disabledKey).Result()
			if exists > 0 {
				c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "您的账号已被禁用，请联系管理员"})
				c.Abort()
				return
			}
		}

		// 将用户信息存储到上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}
