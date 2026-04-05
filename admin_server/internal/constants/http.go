package constants

// ==================== HTTP Header 常量 ====================

const (
	// HeaderRequestID 请求ID在HTTP Header中的名称
	HeaderRequestID = "X-Request-ID"
	// HeaderAuthorization 认证Token在HTTP Header中的名称
	HeaderAuthorization = "Authorization"
	// HeaderContentType Content-Type Header
	HeaderContentType = "Content-Type"
	// HeaderAccept Accept Header
	HeaderAccept = "Accept"
	// HeaderOrigin Origin Header
	HeaderOrigin = "Origin"
	// HeaderPprofKey pprof访问密钥Header
	HeaderPprofKey = "X-Pprof-Key"
)

// ==================== Content-Type 常量 ====================

const (
	// ContentTypeJSON JSON内容类型
	ContentTypeJSON = "application/json"
	// ContentTypeForm 表单内容类型
	ContentTypeForm = "application/x-www-form-urlencoded"
	// ContentTypeMultipart 多部分表单内容类型
	ContentTypeMultipart = "multipart/form-data"
	// ContentTypeText 纯文本内容类型
	ContentTypeText = "text/plain"
	// ContentTypeHTML HTML内容类型
	ContentTypeHTML = "text/html"
)

// ==================== 分页默认值 ====================

const (
	// DefaultPage 默认页码
	DefaultPage = 1
	// DefaultPageSize 默认每页数量
	DefaultPageSize = 10
	// MaxPageSize 最大每页数量
	MaxPageSize = 100
)

// ==================== 状态常量 ====================

const (
	// StatusEnabled 启用状态
	StatusEnabled = 1
	// StatusDisabled 禁用状态
	StatusDisabled = 0
)

// ==================== 菜单类型常量 ====================

const (
	// MenuTypeDir 目录类型
	MenuTypeDir = 1
	// MenuTypeMenu 菜单类型
	MenuTypeMenu = 2
	// MenuTypeButton 按钮类型
	MenuTypeButton = 3
)

// ==================== 用户相关常量 ====================

const (
	// DefaultUserStatus 默认用户状态
	DefaultUserStatus = 1
	// DefaultRoleStatus 默认角色状态
	DefaultRoleStatus = 1
	// DefaultMenuStatus 默认菜单状态
	DefaultMenuStatus = 1
)

// ==================== JWT 相关常量 ====================

const (
	// TokenExpireDuration Token过期时间（小时）
	TokenExpireDuration = 24
	// TokenIssuer Token签发者
	TokenIssuer = "admin-server"
	// TokenPrefix Token前缀
	TokenPrefix = "Bearer "
)
