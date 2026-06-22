package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT配置
type JWTConfig struct {
	Secret     string        // 密钥
	Expiration time.Duration // 过期时间
	Issuer     string        // 签发者
}

// Claims 自定义声明
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

var config *JWTConfig

// InitJWT 初始化JWT配置
func InitJWT(secret string, expiration time.Duration, issuer string) {
	config = &JWTConfig{
		Secret:     secret,
		Expiration: expiration,
		Issuer:     issuer,
	}
}

// GenerateToken 生成JWT Token（使用全局配置的过期时间）
func GenerateToken(userID int64, username string, role string) (string, error) {
	return GenerateTokenWithExpiration(userID, username, role, config.Expiration)
}

// GenerateTokenWithExpiration 生成JWT Token（使用指定的过期时间）
func GenerateTokenWithExpiration(userID int64, username string, role string, expiration time.Duration) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:   config.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.Secret))
	if err != nil {
		return "", fmt.Errorf("生成Token失败: %v", err)
	}

	return tokenString, nil
}

// ParseToken 解析JWT Token
func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("解析Token失败: %v", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("Token无效")
	}

	return claims, nil
}

// ValidateToken 验证JWT Token
func ValidateToken(tokenString string) (*Claims, error) {
	return ParseToken(tokenString)
}
