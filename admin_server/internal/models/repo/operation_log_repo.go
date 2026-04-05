package repo

import (
	"admin_server/component/msqlx"
	"admin_server/internal/models/model"
	"context"
	"fmt"
	"strings"
)

// OperationLogRepo 操作日志数据访问层
type OperationLogRepo struct{}

// NewOperationLogRepo 创建操作日志仓库实例
func NewOperationLogRepo() *OperationLogRepo {
	return &OperationLogRepo{}
}

// Create 创建操作日志
func (r *OperationLogRepo) Create(ctx context.Context, log *model.OperationLog) error {
	query := `INSERT INTO operation_log (
		user_id, username, module, action, description,
		request_method, request_url, request_params, response_data,
		ip, ip_location, user_agent, execute_time, status, error_msg, created_at
	) VALUES (
		:user_id, :username, :module, :action, :description,
		:request_method, :request_url, :request_params, :response_data,
		:ip, :ip_location, :user_agent, :execute_time, :status, :error_msg, NOW()
	)`

	result, err := msqlx.NamedExec(query, log)
	if err != nil {
		return fmt.Errorf("create operation log failed: %w", err)
	}

	id, _ := result.LastInsertId()
	log.Id = uint64(id)
	return nil
}

// GetByID 根据ID获取操作日志
func (r *OperationLogRepo) GetByID(ctx context.Context, id uint64) (*model.OperationLog, error) {
	query := `SELECT * FROM operation_log WHERE id = ?`

	var log model.OperationLog
	if err := msqlx.Get(&log, query, id); err != nil {
		return nil, fmt.Errorf("get operation log by id failed: %w", err)
	}

	return &log, nil
}

// List 获取操作日志列表（支持分页和筛选）
func (r *OperationLogRepo) List(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]model.OperationLog, int64, error) {
	var args []interface{}
	whereClause := "WHERE 1=1"

	// 动态构建查询条件
	if username, ok := filters["username"].(string); ok && username != "" {
		whereClause += " AND username LIKE ?"
		args = append(args, "%"+username+"%")
	}

	if module, ok := filters["module"].(string); ok && module != "" {
		whereClause += " AND module = ?"
		args = append(args, module)
	}

	if action, ok := filters["action"].(string); ok && action != "" {
		whereClause += " AND action = ?"
		args = append(args, action)
	}

	if status, ok := filters["status"].(int8); ok {
		whereClause += " AND status = ?"
		args = append(args, status)
	}

	if userId, ok := filters["user_id"].(uint64); ok && userId > 0 {
		whereClause += " AND user_id = ?"
		args = append(args, userId)
	}

	// 时间范围查询
	if startTime, ok := filters["start_time"].(string); ok && startTime != "" {
		whereClause += " AND created_at >= ?"
		args = append(args, startTime)
	}

	if endTime, ok := filters["end_time"].(string); ok && endTime != "" {
		whereClause += " AND created_at <= ?"
		args = append(args, endTime)
	}

	// 获取总数
	countQuery := "SELECT COUNT(*) FROM operation_log " + whereClause
	var total int64
	if err := msqlx.Get(&total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("count operation logs failed: %w", err)
	}

	// 获取列表
	query := fmt.Sprintf(`SELECT * FROM operation_log %s ORDER BY created_at DESC LIMIT ? OFFSET ?`, whereClause)
	args = append(args, pageSize, (page-1)*pageSize)

	var logs []model.OperationLog
	if err := msqlx.Select(&logs, query, args...); err != nil {
		return nil, 0, fmt.Errorf("list operation logs failed: %w", err)
	}

	return logs, total, nil
}

// Delete 删除操作日志（软删除或直接删除，根据需求）
func (r *OperationLogRepo) Delete(ctx context.Context, id uint64) error {
	query := `DELETE FROM operation_log WHERE id = ?`

	_, err := msqlx.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete operation log failed: %w", err)
	}

	return nil
}

// DeleteByIds 批量删除操作日志
func (r *OperationLogRepo) DeleteByIds(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}

	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`DELETE FROM operation_log WHERE id IN (%s)`, strings.Join(placeholders, ","))

	_, err := msqlx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("batch delete operation logs failed: %w", err)
	}

	return nil
}

// Clear 清空所有操作日志（谨慎使用）
func (r *OperationLogRepo) Clear(ctx context.Context) error {
	query := `TRUNCATE TABLE operation_log`

	_, err := msqlx.Exec(query)
	if err != nil {
		return fmt.Errorf("clear operation logs failed: %w", err)
	}

	return nil
}

// GetModules 获取所有操作模块列表（用于筛选）
func (r *OperationLogRepo) GetModules(ctx context.Context) ([]string, error) {
	query := `SELECT DISTINCT module FROM operation_log WHERE module IS NOT NULL ORDER BY module`

	var modules []string
	if err := msqlx.Select(&modules, query); err != nil {
		return nil, fmt.Errorf("get modules failed: %w", err)
	}

	return modules, nil
}

// GetActions 获取所有操作类型列表（用于筛选）
func (r *OperationLogRepo) GetActions(ctx context.Context) ([]string, error) {
	query := `SELECT DISTINCT action FROM operation_log WHERE action IS NOT NULL ORDER BY action`

	var actions []string
	if err := msqlx.Select(&actions, query); err != nil {
		return nil, fmt.Errorf("get actions failed: %w", err)
	}

	return actions, nil
}
