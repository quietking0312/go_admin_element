package handler

import (
	"admin_server/internal/handler/pb"
	"admin_server/internal/service"
	"admin_server/internal/utils"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RoleHandler 角色处理器
type RoleHandler struct {
	service *service.RoleService
}

// NewRoleHandler 创建角色处理器
func NewRoleHandler() *RoleHandler {
	return &RoleHandler{
		service: service.NewRoleService(),
	}
}

// Create 创建角色
func (h *RoleHandler) Create(c *gin.Context) {
	var req pb.CreateRoleRequest
	if !utils.MustBindJSON(c, &req) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "参数错误",
		})
		return
	}

	role, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		// 根据错误类型返回不同的状态码
		if err.Error() == "role code already exists" {
			c.JSON(http.StatusOK, gin.H{
				"code":    pb.ResponseCode_CODE_ROLE_EXISTS,
				"message": "角色编码已存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "创建成功",
		"data":    role,
	})
}

// GetByID 根据ID获取角色
func (h *RoleHandler) GetByID(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "角色ID参数错误",
		})
		return
	}

	role, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    pb.ResponseCode_CODE_NOT_FOUND,
			"message": "角色不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data":    role,
	})
}

// Update 更新角色
func (h *RoleHandler) Update(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "角色ID参数错误",
		})
		return
	}

	var req pb.UpdateRoleRequest
	if !utils.MustBindJSON(c, &req) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "请求参数错误",
		})
		return
	}
	req.Id = id

	if err := h.service.Update(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "更新成功",
	})
}

// Delete 删除角色
func (h *RoleHandler) Delete(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "角色ID参数错误",
		})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "删除成功",
	})
}

// List 获取角色列表
func (h *RoleHandler) List(c *gin.Context) {
	// 分页参数
	page := utils.QueryInt(c, "page", 1)
	pageSize := utils.QueryInt(c, "page_size", 10)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 状态筛选
	var status *int8
	if statusStr := utils.Query(c, "status"); statusStr != "" {
		s, _ := strconv.ParseInt(statusStr, 10, 8)
		s8 := int8(s)
		status = &s8
	}

	var st *int32
	if status != nil {
		sv := int32(*status)
		st = &sv
	}
	roles, total, err := h.service.List(c.Request.Context(), page, pageSize, st)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data": gin.H{
			"list":      roles,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetAll 获取所有角色（下拉选择用）
func (h *RoleHandler) GetAll(c *gin.Context) {
	roles, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data":    roles,
	})
}

// GetMenus 获取角色的菜单权限
func (h *RoleHandler) GetMenus(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "角色ID参数错误",
		})
		return
	}

	menus, err := h.service.GetMenus(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data":    menus,
	})
}

// AssignMenus 分配菜单权限
func (h *RoleHandler) AssignMenus(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "角色ID参数错误",
		})
		return
	}

	// 使用 map 接收灵活的数据类型
	var reqMap map[string]interface{}
	if err := c.ShouldBindJSON(&reqMap); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	// 提取 menu_ids
	var menuIDs []uint64
	if menuIDsIface, ok := reqMap["menu_ids"].([]interface{}); ok {
		for _, id := range menuIDsIface {
			switch v := id.(type) {
			case float64:
				menuIDs = append(menuIDs, uint64(v))
			case int:
				menuIDs = append(menuIDs, uint64(v))
			case uint64:
				menuIDs = append(menuIDs, v)
			case string:
				// 尝试转换字符串为数字
				var id64 uint64
				fmt.Sscanf(v, "%d", &id64)
				if id64 > 0 {
					menuIDs = append(menuIDs, id64)
				}
			}
		}
	}

	if err := h.service.AssignMenus(c.Request.Context(), id, menuIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "权限分配成功",
	})
}

// GetPermissions 获取角色的权限标识
func (h *RoleHandler) GetPermissions(c *gin.Context) {
	id, ok := utils.MustParamUint64(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    pb.ResponseCode_CODE_INVALID_PARAM,
			"message": "角色ID参数错误",
		})
		return
	}

	permissions, err := h.service.GetPermissions(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    pb.ResponseCode_CODE_INTERNAL_ERROR,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    pb.ResponseCode_CODE_SUCCESS,
		"message": "获取成功",
		"data":    permissions,
	})
}
