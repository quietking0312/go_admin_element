package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// TokenExpireDuration token 过期时间
	TokenExpireDuration = 24 * time.Hour
	// TokenIssuer token 签发者
	TokenIssuer = "admin-server"
)

var (
	// jwtSecret 密钥，应该从配置文件读取
	jwtSecret = []byte("your-secret-key-change-in-production")

	// ErrInvalidToken token 无效
	ErrInvalidToken = errors.New("invalid token")
	// ErrTokenExpired token 已过期
	ErrTokenExpired = errors.New("token expired")
)

// CustomClaims 自定义 JWT Claims
type CustomClaims struct {
	UserID      uint64   `json:"user_id"`
	Username    string   `json:"username"`
	RoleID      uint64   `json:"role_id"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}

// JWTUtil JWT 工具结构体
type JWTUtil struct {
	secret []byte
	issuer string
}

// NewJWTUtil 创建 JWT 工具实例
func NewJWTUtil(secret string) *JWTUtil {
	return &JWTUtil{
		secret: []byte(secret),
		issuer: TokenIssuer,
	}
}

// SetSecret 设置密钥（用于从配置文件加载）
func (j *JWTUtil) SetSecret(secret string) {
	j.secret = []byte(secret)
}

// GenerateToken 生成 JWT Token
func (j *JWTUtil) GenerateToken(userID uint64, username string, roleID uint64, roles []string, permissions []string) (string, time.Time, error) {
	// 设置过期时间
	expiresAt := time.Now().Add(TokenExpireDuration)

	// 创建 Claims
	claims := CustomClaims{
		UserID:      userID,
		Username:    username,
		RoleID:      roleID,
		Roles:       roles,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    j.issuer,
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	// 创建 Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名 Token
	tokenString, err := token.SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, expiresAt, nil
}

// ParseToken 解析 JWT Token
func (j *JWTUtil) ParseToken(tokenString string) (*CustomClaims, error) {
	// 解析 Token
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secret, nil
	})

	if err != nil {
		// 处理特定错误
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}

	// 验证 Token 是否有效
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

// RefreshToken 刷新 Token
func (j *JWTUtil) RefreshToken(tokenString string) (string, time.Time, error) {
	// 解析旧 Token（不验证过期时间）
	claims := &CustomClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return j.secret, nil
	}, jwt.WithoutClaimsValidation())

	if err != nil {
		return "", time.Time{}, ErrInvalidToken
	}

	if !token.Valid {
		return "", time.Time{}, ErrInvalidToken
	}

	// 生成新 Token
	return j.GenerateToken(claims.UserID, claims.Username, claims.RoleID, claims.Roles, claims.Permissions)
}

// ValidateToken 验证 Token 是否有效
func (j *JWTUtil) ValidateToken(tokenString string) bool {
	_, err := j.ParseToken(tokenString)
	return err == nil
}

// GetUserIDFromToken 从 Token 中提取用户ID
func (j *JWTUtil) GetUserIDFromToken(tokenString string) (uint64, error) {
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		return 0, err
	}
	return claims.UserID, nil
}

// GetRoleIDFromToken 从 Token 中提取角色ID
func (j *JWTUtil) GetRoleIDFromToken(tokenString string) (uint64, error) {
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		return 0, err
	}
	return claims.RoleID, nil
}

// DefaultJWTUtil 默认 JWT 工具实例
var DefaultJWTUtil = NewJWTUtil(string(jwtSecret))

// GenerateToken 使用默认实例生成 Token
func GenerateToken(userID uint64, username string, roleID uint64, roles []string, permissions []string) (string, time.Time, error) {
	return DefaultJWTUtil.GenerateToken(userID, username, roleID, roles, permissions)
}

// ParseToken 使用默认实例解析 Token
func ParseToken(tokenString string) (*CustomClaims, error) {
	return DefaultJWTUtil.ParseToken(tokenString)
}

// RefreshToken 使用默认实例刷新 Token
func RefreshToken(tokenString string) (string, time.Time, error) {
	return DefaultJWTUtil.RefreshToken(tokenString)
}

// ValidateToken 使用默认实例验证 Token
func ValidateToken(tokenString string) bool {
	return DefaultJWTUtil.ValidateToken(tokenString)
}

// GetUserIDFromToken 使用默认实例从 Token 提取用户ID
func GetUserIDFromToken(tokenString string) (uint64, error) {
	return DefaultJWTUtil.GetUserIDFromToken(tokenString)
}

// GetRoleIDFromToken 使用默认实例从 Token 提取角色ID
func GetRoleIDFromToken(tokenString string) (uint64, error) {
	return DefaultJWTUtil.GetRoleIDFromToken(tokenString)
}

// SetSecret 设置默认实例的密钥
func SetSecret(secret string) {
	DefaultJWTUtil.SetSecret(secret)
}
