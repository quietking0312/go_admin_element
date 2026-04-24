package define

import (
	"context"

	"github.com/gin-gonic/gin"
)

// Session 统一会话，集中管理请求链路中的所有上下文数据
type Session struct {
	RequestID   string
	UserID      uint64
	Username    string
	RoleID      uint64
	Roles       []string
	Permissions []string
	Claims      *CustomClaims
	Params      any // 请求参数（用于日志等）
}

type sessionKey struct{}

// NewSessionContext 将 Session 存入 context
func NewSessionContext(ctx context.Context, s *Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, s)
}

// SessionFromContext 从 context 取出 Session
func SessionFromContext(ctx context.Context) (*Session, bool) {
	if ctx == nil {
		return nil, false
	}
	s, ok := ctx.Value(sessionKey{}).(*Session)
	return s, ok
}

// MustSessionFromContext 从 context 取出 Session（不存在时返回空 Session）
func MustSessionFromContext(ctx context.Context) *Session {
	if s, ok := SessionFromContext(ctx); ok {
		return s
	}
	return &Session{}
}

// SessionFromGin 从 gin.Context 取出 Session
func SessionFromGin(c *gin.Context) (*Session, bool) {
	if c == nil {
		return nil, false
	}
	return SessionFromContext(c.Request.Context())
}

// MustSessionFromGin 从 gin.Context 取出 Session（不存在时返回空 Session）
func MustSessionFromGin(c *gin.Context) *Session {
	if s, ok := SessionFromGin(c); ok {
		return s
	}
	return &Session{}
}

// HasRole 检查用户是否有指定角色
func (s *Session) HasRole(role string) bool {
	for _, r := range s.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole 检查用户是否有任意一个指定角色
func (s *Session) HasAnyRole(roles ...string) bool {
	for _, role := range roles {
		for _, userRole := range s.Roles {
			if role == userRole {
				return true
			}
		}
	}
	return false
}

// HasPermission 检查用户是否有指定权限
func (s *Session) HasPermission(permission string) bool {
	for _, p := range s.Permissions {
		if p == permission || p == "*" || p == "admin" {
			return true
		}
	}
	return false
}
