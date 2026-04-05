package utils

// 本文件展示如何使用 bind.go 中的统一结构体绑定功能
// 所有请求参数都通过结构体定义，包括文件上传

/*

========== 核心概念 ==========

所有请求参数都通过结构体定义，使用标签指定参数来源：

- `uri:"param_name"`    - 从 URI 路径参数获取，如 /users/:id
- `query:"param_name"`  - 从 Query String 获取，如 ?page=1
- `json:"param_name"`   - 从 JSON Body 获取
- `form:"param_name"`   - 从 Form Data 获取
- `default:"value"`     - 默认值
- `binding:"required"`  - 必填验证

文件上传使用 *multipart.FileHeader 类型：
- `form:"file_name"`    - 文件上传字段


========== 示例 1: 纯 JSON 请求 ==========

// 定义请求结构体
type CreateUserRequest struct {
    Username string  `json:"username" binding:"required,min=3,max=50"`
    Password string  `json:"password" binding:"required,min=6,max100"`
    Email    *string `json:"email" binding:"omitempty,email"`
    Status   int     `json:"status" default:"1"`
}

// Handler 中使用
func (h *UserHandler) Create(c *gin.Context) {
    var req CreateUserRequest
    if !MustBindRequest(c, &req) {
        return  // 参数错误，已自动返回 400 响应
    }

    // req 已自动填充，继续处理业务逻辑
    user, err := h.service.Create(&req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "code":    0,
        "message": "创建成功",
        "data":    user,
    })
}


========== 示例 2: 纯 Query 参数请求 ==========

// 定义请求结构体
type ListUserRequest struct {
    Page     int    `query:"page" default:"1"`
    PageSize int    `query:"page_size" default:"10"`
    Keyword  string `query:"keyword"`
    Status   *int   `query:"status"`
}

// Handler 中使用
func (h *UserHandler) List(c *gin.Context) {
    var req ListUserRequest
    if !MustBindRequest(c, &req) {
        return
    }

    // 分页参数校验
    if req.Page < 1 {
        req.Page = 1
    }
    if req.PageSize < 1 || req.PageSize > 100 {
        req.PageSize = 10
    }

    users, total, err := h.service.List(req.Page, req.PageSize, req.Keyword, req.Status)
    // ... 返回结果
}


========== 示例 3: 纯 URI 参数请求 ==========

// 定义请求结构体
type GetUserRequest struct {
    ID uint64 `uri:"id" binding:"required"`
}

// Handler 中使用
func (h *UserHandler) GetByID(c *gin.Context) {
    var req GetUserRequest
    if !MustBindRequest(c, &req) {
        return
    }

    user, err := h.service.GetByID(req.ID)
    // ... 返回结果
}


========== 示例 4: 混合参数请求（URI + JSON） ==========

// 定义请求结构体
type UpdateUserRequest struct {
    ID       uint64  `uri:"id" binding:"required"`
    Nickname *string `json:"nickname"`
    Email    *string `json:"email" binding:"omitempty,email"`
    Phone    *string `json:"phone"`
    Status   int     `json:"status"`
}

// Handler 中使用
func (h *UserHandler) Update(c *gin.Context) {
    var req UpdateUserRequest
    if !MustBindRequest(c, &req) {
        return
    }

    // req.ID 从 URI 获取
    // req.Nickname/Email/Phone/Status 从 JSON 获取
    if err := h.service.Update(req.ID, &req); err != nil {
        // ... 错误处理
    }
    // ... 返回结果
}


========== 示例 5: 混合参数请求（URI + Query） ==========

// 定义请求结构体
type GetUserDetailRequest struct {
    ID     uint64 `uri:"id" binding:"required"`
    Format string `query:"format" default:"json"`
    Fields string `query:"fields"`
}

// Handler 中使用
func (h *UserHandler) GetDetail(c *gin.Context) {
    var req GetUserDetailRequest
    if !MustBindRequest(c, &req) {
        return
    }

    // req.ID 从 URI 获取
    // req.Format 和 req.Fields 从 Query 获取
    // ... 业务逻辑
}


========== 示例 6: 混合参数请求（URI + Query + JSON） ==========

// 定义请求结构体
type ComplexUpdateRequest struct {
    ID       uint64  `uri:"id" binding:"required"`
    Force    bool    `query:"force" default:"false"`
    Name     string  `json:"name" binding:"required"`
    Email    *string `json:"email"`
    Tags     []int   `query:"tags"`  // 支持数组: ?tags=1,2,3
}

// Handler 中使用
func (h *UserHandler) ComplexUpdate(c *gin.Context) {
    var req ComplexUpdateRequest
    if !MustBindRequest(c, &req) {
        return
    }

    // req.ID 从 URI 获取: /users/123
    // req.Force 和 req.Tags 从 Query 获取: ?force=true&tags=1,2,3
    // req.Name 和 req.Email 从 JSON 获取
    // ... 业务逻辑
}


========== 示例 7: 文件上传（Form + File） ==========

// 定义请求结构体
import "mime/multipart"

type UploadAvatarRequest struct {
    UserID uint64                `form:"user_id" binding:"required"`
    Avatar *multipart.FileHeader `form:"avatar" binding:"required"`
}

// Handler 中使用
func (h *UserHandler) UploadAvatar(c *gin.Context) {
    var req UploadAvatarRequest
    if !MustBindRequestWithFile(c, &req) {
        return
    }

    // 打开文件
    file, err := req.Avatar.Open()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": "文件读取失败",
        })
        return
    }
    defer file.Close()

    // 保存文件或处理文件内容
    // ... 文件处理逻辑

    c.JSON(http.StatusOK, gin.H{
        "code":    0,
        "message": "上传成功",
        "data": gin.H{
            "filename": req.Avatar.Filename,
            "size":     req.Avatar.Size,
        },
    })
}


========== 示例 8: 可选文件上传 ==========

// 定义请求结构体
type UpdateProfileRequest struct {
    UserID uint64                `form:"user_id" binding:"required"`
    Name   string                `form:"name" binding:"required"`
    Bio    string                `form:"bio"`
    Avatar *multipart.FileHeader `form:"avatar"`  // 可选，无 binding:"required"
}

// Handler 中使用
func (h *UserHandler) UpdateProfile(c *gin.Context) {
    var req UpdateProfileRequest
    if !MustBindRequestWithFile(c, &req) {
        return
    }

    // 检查是否有文件上传
    if req.Avatar != nil {
        // 处理文件上传
        file, _ := req.Avatar.Open()
        defer file.Close()
        // ... 保存文件
    }

    // 更新其他字段
    // ...
}


========== 示例 9: Form Data 请求（无文件） ==========

// 定义请求结构体
type LoginRequest struct {
    Username string `form:"username" binding:"required"`
    Password string `form:"password" binding:"required"`
    Remember bool   `form:"remember" default:"false"`
}

// Handler 中使用
func (h *UserHandler) Login(c *gin.Context) {
    var req LoginRequest
    if !MustBindRequest(c, &req) {
        return
    }

    // 处理登录逻辑
    // ...
}


========== 示例 10: Query 数组参数 ==========

// 定义请求结构体
type BatchDeleteRequest struct {
    IDs []uint64 `query:"ids" binding:"required"`  // 接收 ?ids=1,2,3,4,5
}

// Handler 中使用
func (h *UserHandler) BatchDelete(c *gin.Context) {
    var req BatchDeleteRequest
    if !MustBindRequest(c, &req) {
        return
    }

    // req.IDs = []uint64{1, 2, 3, 4, 5}
    if err := h.service.BatchDelete(req.IDs); err != nil {
        // ... 错误处理
    }
    // ... 返回结果
}


========== 完整 Handler 示例 ==========

package handler

import (
    "admin_server/internal/service"
    "admin_server/internal/utils"
    "mime/multipart"
    "net/http"

    "github.com/gin-gonic/gin"
)

// 所有请求结构体定义在 Handler 文件顶部或单独的文件中

type CreateUserRequest struct {
    Username string  `json:"username" binding:"required,min=3,max=50"`
    Password string  `json:"password" binding:"required,min=6"`
    Email    *string `json:"email" binding:"omitempty,email"`
    RoleID   *uint64 `json:"role_id"`
    Status   int     `json:"status" default:"1"`
}

type UpdateUserRequest struct {
    ID       uint64  `uri:"id" binding:"required"`
    Nickname *string `json:"nickname"`
    Email    *string `json:"email" binding:"omitempty,email"`
    Phone    *string `json:"phone"`
    RoleID   *uint64 `json:"role_id"`
    Status   int     `json:"status"`
}

type ListUserRequest struct {
    Page     int    `query:"page" default:"1"`
    PageSize int    `query:"page_size" default:"10"`
    Keyword  string `query:"keyword"`
    Status   *int   `query:"status"`
}

type UploadAvatarRequest struct {
    UserID uint64                `form:"user_id" binding:"required"`
    Avatar *multipart.FileHeader `form:"avatar" binding:"required"`
}

type UserHandler struct {
    service *service.UserService
}

func NewUserHandler() *UserHandler {
    return &UserHandler{
        service: service.NewUserService(),
    }
}

// Create 创建用户
func (h *UserHandler) Create(c *gin.Context) {
    var req CreateUserRequest
    if !utils.MustBindRequest(c, &req) {
        return
    }

    user, err := h.service.Create(req.Username, req.Password, req.Email, req.RoleID, req.Status)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "code":    0,
        "message": "创建成功",
        "data":    user,
    })
}

// GetByID 根据ID获取用户
func (h *UserHandler) GetByID(c *gin.Context) {
    type GetUserRequest struct {
        ID uint64 `uri:"id" binding:"required"`
    }

    var req GetUserRequest
    if !utils.MustBindRequest(c, &req) {
        return
    }

    user, err := h.service.GetByID(req.ID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "code":    404,
            "message": "用户不存在",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "code":    0,
        "message": "获取成功",
        "data":    user,
    })
}

// Update 更新用户
func (h *UserHandler) Update(c *gin.Context) {
    var req UpdateUserRequest
    if !utils.MustBindRequest(c, &req) {
        return
    }

    if err := h.service.Update(req.ID, req.Nickname, req.Email, req.Phone, req.RoleID, req.Status); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "code":    0,
        "message": "更新成功",
    })
}

// Delete 删除用户
func (h *UserHandler) Delete(c *gin.Context) {
    type DeleteUserRequest struct {
        ID uint64 `uri:"id" binding:"required"`
    }

    var req DeleteUserRequest
    if !utils.MustBindRequest(c, &req) {
        return
    }

    if err := h.service.Delete(req.ID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "code":    0,
        "message": "删除成功",
    })
}

// List 获取用户列表
func (h *UserHandler) List(c *gin.Context) {
    var req ListUserRequest
    if !utils.MustBindRequest(c, &req) {
        return
    }

    // 分页参数校验
    if req.Page < 1 {
        req.Page = 1
    }
    if req.PageSize < 1 || req.PageSize > 100 {
        req.PageSize = 10
    }

    users, total, err := h.service.List(req.Page, req.PageSize, req.Keyword, req.Status)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "code": 0,
        "data": gin.H{
            "list":      users,
            "total":     total,
            "page":      req.Page,
            "page_size": req.PageSize,
        },
    })
}

// UploadAvatar 上传头像
func (h *UserHandler) UploadAvatar(c *gin.Context) {
    var req UploadAvatarRequest
    if !utils.MustBindRequestWithFile(c, &req) {
        return
    }

    // 打开上传的文件
    file, err := req.Avatar.Open()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": "文件读取失败",
        })
        return
    }
    defer file.Close()

    // 保存文件
    avatarURL, err := h.service.UploadAvatar(req.UserID, req.Avatar.Filename, file)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "code":    500,
            "message": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "code":    0,
        "message": "上传成功",
        "data": gin.H{
            "avatar_url": avatarURL,
        },
    })
}


========== 与旧版本的对比 ==========

【旧版本】多种绑定方式：

1. JSON 参数：
   var req CreateUserRequest
   if err := c.ShouldBindJSON(&req); err != nil {
       c.JSON(400, gin.H{"code": 400, "message": err.Error()})
       return
   }

2. URI 参数：
   idStr := c.Param("id")
   id, err := strconv.ParseUint(idStr, 10, 64)
   if err != nil {
       c.JSON(400, gin.H{"code": 400, "message": "ID格式错误"})
       return
   }

3. Query 参数：
   page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
   keyword := c.Query("keyword")

4. 文件上传：
   file, err := c.FormFile("avatar")
   if err != nil {
       c.JSON(400, gin.H{"code": 400, "message": "文件上传失败"})
       return
   }

【新版本】统一的结构体绑定：

1. 定义结构体，使用标签指定参数来源
2. 调用 MustBindRequest 或 MustBindRequestWithFile
3. 所有参数自动填充到结构体中

优势：
- 代码更简洁，减少重复的错误处理代码
- 参数来源清晰，通过标签一目了然
- 易于维护，修改参数只需修改结构体
- 类型安全，自动类型转换
- 支持默认值和必填验证


========== 支持的标签 ==========

1. uri:"param_name"
   从 URI 路径参数获取
   示例：/users/:id -> uri:"id"

2. query:"param_name"
   从 Query String 获取
   示例：?page=1 -> query:"page"
   支持数组：?ids=1,2,3 -> []int 类型

3. json:"field_name"
   从 JSON Body 获取
   示例：{"name": "test"} -> json:"name"

4. form:"field_name"
   从 Form Data 获取（application/x-www-form-urlencoded 或 multipart/form-data）
   示例：name=test -> form:"name"

5. default:"value"
   设置默认值，当参数为空时使用
   示例：default:"1"

6. binding:"required"
   必填验证，参数为空时返回错误
   示例：binding:"required"

7. binding:"omitempty,email"
   可选验证，有值时才验证格式
   示例：binding:"omitempty,email"


========== 函数列表 ==========

// 通用绑定（根据 Content-Type 自动判断）
BindRequest(c *gin.Context, obj interface{}) error
MustBindRequest(c *gin.Context, obj interface{}) bool

// 支持文件上传的绑定
BindRequestWithFile(c *gin.Context, obj interface{}) error
MustBindRequestWithFile(c *gin.Context, obj interface{}) bool

// 便捷函数（兼容旧版本）
ParamUint64(c *gin.Context, key string) (uint64, error)
MustParamUint64(c *gin.Context, key string) (uint64, bool)
QueryInt(c *gin.Context, key string, defaultValue int) int
QueryUint64(c *gin.Context, key string, defaultValue uint64) uint64
QueryArray(c *gin.Context, key string) []string
QueryIntArray(c *gin.Context, key string) []int

*/
