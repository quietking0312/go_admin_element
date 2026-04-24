package define

import "github.com/golang-jwt/jwt/v5"

// CustomClaims 自定义 JWT Claims
type CustomClaims struct {
	UserID      uint64   `json:"user_id"`
	Username    string   `json:"username"`
	RoleID      uint64   `json:"role_id"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}
