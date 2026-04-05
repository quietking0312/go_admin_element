package handler

import (
	"admin_server/internal/service"
	"admin_server/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// OperationLogHandler 操作日志处理器
type OperationLogHandler struct {
	logService *service.OperationLogService
}

// NewOperationLogHandler 创建操作日志处理器
func NewOperationLogHandler() *OperationLogHandler {
	return &OperationLogHandler{
		logService: service.NewOperationLogService(),
	}
}

// List 获取操作日志列表
// @Summary 获取操作日志列表
// @Description 获取操作日志列表，支持分页和筛选
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param page query int false "页码，默认1"
// @Param page_size query int false "每页数量，默认10"
// @Param username query string false "用户名"
// @Param module query string false "操作模块"
// @Param action query string false "操作类型"
// @Param status query int false "状态: 0-失败, 1-成功"
// @Param user_id query int false "用户ID"
// @Param start_time query string false "开始时间(格式: 2006-01-02 15:04:05)"
// @Param end_time query string false "结束时间(格式: 2006-01-02 15:04:05)"
// @Success 200 {object} map[string]interface{} "操作日志列表"
// @Router /api/v1/logs [get]
func (h *OperationLogHandler) List(c *gin.Context) {
	var req service.QueryOperationLogRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	logs, total, err := h.logService.List(c.Request.Context(), &req)
	if err != nil {
		utils.ErrorContext(c.Request.Context(), "get operation log list failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"list":      logs,
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// GetByID 根据ID获取操作日志详情
// @Summary 获取操作日志详情
// @Description 根据ID获取操作日志详情
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param id path int true "日志ID"
// @Success 200 {object} map[string]interface{} "操作日志详情"
// @Router /api/v1/logs/{id} [get]
func (h *OperationLogHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	log, err := h.logService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "日志不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    log,
	})
}

// Delete 删除操作日志
// @Summary 删除操作日志
// @Description 根据ID删除操作日志
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param id path int true "日志ID"
// @Success 200 {object} map[string]interface{} "删除结果"
// @Router /api/v1/logs/{id} [delete]
func (h *OperationLogHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	if err := h.logService.Delete(c.Request.Context(), id); err != nil {
		utils.ErrorContext(c.Request.Context(), "delete operation log failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}

// DeleteBatch 批量删除操作日志
// @Summary 批量删除操作日志
// @Description 批量删除操作日志
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param request body service.DeleteOperationLogRequest true "删除请求"
// @Success 200 {object} map[string]interface{} "删除结果"
// @Router /api/v1/logs/batch [delete]
func (h *OperationLogHandler) DeleteBatch(c *gin.Context) {
	var req service.DeleteOperationLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	if err := h.logService.DeleteByIds(c.Request.Context(), &req); err != nil {
		utils.ErrorContext(c.Request.Context(), "batch delete operation logs failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "批量删除成功",
	})
}

// Clear 清空操作日志
// @Summary 清空操作日志
// @Description 清空所有操作日志（谨慎使用）
// @Tags 操作日志
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "清空结果"
// @Router /api/v1/logs/clear [delete]
func (h *OperationLogHandler) Clear(c *gin.Context) {
	if err := h.logService.Clear(c.Request.Context()); err != nil {
		utils.ErrorContext(c.Request.Context(), "clear operation logs failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "清空成功",
	})
}

// GetFilterOptions 获取筛选选项
// @Summary 获取筛选选项
// @Description 获取操作日志的筛选选项（模块列表、操作类型列表）
// @Tags 操作日志
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "筛选选项"
// @Router /api/v1/logs/options [get]
func (h *OperationLogHandler) GetFilterOptions(c *gin.Context) {
	options, err := h.logService.GetFilterOptions(c.Request.Context())
	if err != nil {
		utils.ErrorContext(c.Request.Context(), "get filter options failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    options,
	})
}
