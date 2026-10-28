package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var JwtSecret = []byte("my_secret_key_123") //后续应该移植到配置文件中

type Claims struct {
	UserId   string `json:"user_id"`
	UserName string `json:"user_name"`
	UserType string `json:"user_type"`
	jwt.RegisteredClaims
}

// GenerateToken 生成一个 Token，有效期 24 小时
func GenerateToken(userId, userName, userType string) (string, error) {
	nowTime := time.Now()
	expireTime := nowTime.Add(24 * time.Hour)

	claims := Claims{
		userId,
		userName,
		userType,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			Issuer:    "novel_platform",
		},
	}
	tokenClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenClaims.SignedString(JwtSecret)
	return token, err
}

// ParseToken 解析 Token
func ParseToken(token string) (*Claims, error) {
	// 解析 token
	tokenClaims, err := jwt.ParseWithClaims(token, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return JwtSecret, nil
	})

	if tokenClaims != nil {
		if claims, ok := tokenClaims.Claims.(*Claims); ok && tokenClaims.Valid {
			return claims, nil
		}
	}
	return nil, err
}
