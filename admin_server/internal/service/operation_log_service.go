package service

import (
	"admin_server/internal/models/model"
	"admin_server/internal/models/repo"
	"context"
	"time"
)

// OperationLogService 操作日志服务
type OperationLogService struct {
	logRepo *repo.OperationLogRepo
}

// NewOperationLogService 创建操作日志服务实例
func NewOperationLogService() *OperationLogService {
	return &OperationLogService{
		logRepo: repo.NewOperationLogRepo(),
	}
}

// CreateOperationLogRequest 创建操作日志请求
type CreateOperationLogRequest struct {
	UserId        uint64 `json:"user_id"`
	Username      string `json:"username"`
	Module        string `json:"module"`
	Action        string `json:"action"`
	Description   string `json:"description"`
	RequestMethod string `json:"request_method"`
	RequestUrl    string `json:"request_url"`
	RequestParams string `json:"request_params"`
	ResponseData  string `json:"response_data"`
	Ip            string `json:"ip"`
	IpLocation    string `json:"ip_location"`
	UserAgent     string `json:"user_agent"`
	ExecuteTime   int    `json:"execute_time"`
	Status        int8   `json:"status"`
	ErrorMsg      string `json:"error_msg"`
}

// Create 创建操作日志
func (s *OperationLogService) Create(ctx context.Context, req *CreateOperationLogRequest) (*model.OperationLog, error) {
	var userId *uint64
	if req.UserId > 0 {
		userId = &req.UserId
	}

	var executeTime *int
	if req.ExecuteTime > 0 {
		executeTime = &req.ExecuteTime
	}

	log := &model.OperationLog{
		UserId:        userId,
		Username:      &req.Username,
		Module:        &req.Module,
		Action:        &req.Action,
		Description:   &req.Description,
		RequestMethod: &req.RequestMethod,
		RequestUrl:    &req.RequestUrl,
		RequestParams: &req.RequestParams,
		ResponseData:  &req.ResponseData,
		Ip:            &req.Ip,
		IpLocation:    &req.IpLocation,
		UserAgent:     &req.UserAgent,
		ExecuteTime:   executeTime,
		Status:        req.Status,
		ErrorMsg:      &req.ErrorMsg,
	}

	if err := s.logRepo.Create(ctx, log); err != nil {
		return nil, err
	}

	return log, nil
}

// QueryOperationLogRequest 查询操作日志请求
type QueryOperationLogRequest struct {
	Page      int     `form:"page" json:"page"`
	PageSize  int     `form:"page_size" json:"page_size"`
	Username  string  `form:"username" json:"username"`
	Module    string  `form:"module" json:"module"`
	Action    string  `form:"action" json:"action"`
	Status    *int8   `form:"status" json:"status"` // 使用指针区分不传和传0
	UserId    uint64  `form:"user_id" json:"user_id"`
	StartTime string  `form:"start_time" json:"start_time"`
	EndTime   string  `form:"end_time" json:"end_time"`
}

// List 获取操作日志列表
func (s *OperationLogService) List(ctx context.Context, req *QueryOperationLogRequest) ([]model.OperationLog, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100 // 限制最大页数
	}

	filters := make(map[string]interface{})

	if req.Username != "" {
		filters["username"] = req.Username
	}
	if req.Module != "" {
		filters["module"] = req.Module
	}
	if req.Action != "" {
		filters["action"] = req.Action
	}
	if req.Status != nil { // 使用指针判断是否有传值
		filters["status"] = *req.Status
	}
	if req.UserId > 0 {
		filters["user_id"] = req.UserId
	}
	if req.StartTime != "" {
		filters["start_time"] = req.StartTime
	}
	if req.EndTime != "" {
		filters["end_time"] = req.EndTime
	}

	return s.logRepo.List(ctx, req.Page, req.PageSize, filters)
}

// GetByID 根据ID获取操作日志
func (s *OperationLogService) GetByID(ctx context.Context, id uint64) (*model.OperationLog, error) {
	return s.logRepo.GetByID(ctx, id)
}

// Delete 删除操作日志
func (s *OperationLogService) Delete(ctx context.Context, id uint64) error {
	return s.logRepo.Delete(ctx, id)
}

// DeleteByIds 批量删除操作日志
type DeleteOperationLogRequest struct {
	Ids []uint64 `json:"ids" binding:"required,min=1"`
}

func (s *OperationLogService) DeleteByIds(ctx context.Context, req *DeleteOperationLogRequest) error {
	return s.logRepo.DeleteByIds(ctx, req.Ids)
}

// Clear 清空操作日志（谨慎使用）
func (s *OperationLogService) Clear(ctx context.Context) error {
	return s.logRepo.Clear(ctx)
}

// GetFilterOptions 获取筛选选项（模块、操作类型）
func (s *OperationLogService) GetFilterOptions(ctx context.Context) (map[string]interface{}, error) {
	modules, err := s.logRepo.GetModules(ctx)
	if err != nil {
		return nil, err
	}

	actions, err := s.logRepo.GetActions(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"modules": modules,
		"actions": actions,
	}, nil
}

// AsyncCreate 异步创建操作日志（用于记录日志时不阻塞主流程）
func (s *OperationLogService) AsyncCreate(ctx context.Context, req *CreateOperationLogRequest) {
	go func() {
		// 使用新的上下文，避免主流程取消影响日志记录
		newCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		s.Create(newCtx, req)
	}()
}
