package utils

// 本文件展示如何在 service 和 repo 层使用带 request_id 的日志

/*

========== 核心概念 ==========

通过 context.Context 传递 request_id，实现 service 和 repo 层日志自动携带 request_id。

流程：
1. RequestID Middleware 将 request_id 注入 gin.Context 和标准 context
2. Handler 将 context 传递给 Service: ctx := c.Request.Context()
3. Service 将 context 传递给 Repo，并使用带 context 的日志函数
4. Repo 使用带 context 的日志函数记录日志


========== 日志函数列表 ==========

DebugContext(ctx, "msg", fields...)   - Debug 日志
InfoContext(ctx, "msg", fields...)    - Info 日志
WarnContext(ctx, "msg", fields...)    - Warn 日志
ErrorContext(ctx, "msg", fields...)   - Error 日志
FatalContext(ctx, "msg", fields...)   - Fatal 日志
PanicContext(ctx, "msg", fields...)   - Panic 日志

格式化版本：
DebugContextf(ctx, "template", args...)
InfoContextf(ctx, "template", args...)
WarnContextf(ctx, "template", args...)
ErrorContextf(ctx, "template", args...)


========== Handler 层使用示例 ==========

import (
    "github.com/gin-gonic/gin"
)

func (h *UserHandler) Create(c *gin.Context) {
    var req CreateUserRequest
    if !utils.MustBindRequest(c, &req) {
        return
    }

    // 从 gin context 获取标准 context
    ctx := c.Request.Context()

    // 调用 service，传递 context
    user, err := h.service.Create(ctx, &req)
    if err != nil {
        c.JSON(500, gin.H{"code": 500, "message": err.Error()})
        return
    }

    c.JSON(200, gin.H{"code": 0, "data": user})
}


========== Service 层使用示例 ==========

import (
    "admin_server/internal/utils"
    "context"
    "go.uber.org/zap"
)

func (s *UserService) Create(ctx context.Context, req *CreateUserRequest) (*model.User, error) {
    // 检查用户名是否已存在
    if _, err := s.userRepo.GetByUsername(ctx, req.Username); err == nil {
        // 记录警告日志，会自动携带 request_id
        utils.WarnContext(ctx, "username already exists",
            zap.String("username", req.Username),
        )
        return nil, fmt.Errorf("username already exists")
    }

    // 创建用户
    user := &model.User{...}
    if err := s.userRepo.Create(ctx, user); err != nil {
        // 记录错误日志，会自动携带 request_id
        utils.ErrorContext(ctx, "create user failed",
            zap.Error(err),
            zap.String("username", req.Username),
        )
        return nil, err
    }

    // 记录信息日志，会自动携带 request_id
    utils.InfoContext(ctx, "user created",
        zap.Uint64("user_id", user.ID),
        zap.String("username", req.Username),
    )

    return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id uint64) (*model.User, error) {
    user, err := s.userRepo.GetByID(ctx, id)
    if err != nil {
        utils.WarnContext(ctx, "get user by id failed",
            zap.Uint64("id", id),
            zap.Error(err),
        )
        return nil, err
    }

    return user, nil
}

func (s *UserService) Update(ctx context.Context, req *UpdateUserRequest) error {
    user, err := s.userRepo.GetByID(ctx, req.ID)
    if err != nil {
        utils.WarnContext(ctx, "get user for update failed",
            zap.Uint64("id", req.ID),
            zap.Error(err),
        )
        return err
    }

    // ... 更新用户

    if err := s.userRepo.Update(ctx, user); err != nil {
        utils.ErrorContext(ctx, "update user failed",
            zap.Uint64("id", req.ID),
            zap.Error(err),
        )
        return err
    }

    utils.InfoContext(ctx, "user updated", zap.Uint64("id", req.ID))
    return nil
}

func (s *UserService) Delete(ctx context.Context, id uint64) error {
    if err := s.userRepo.Delete(ctx, id); err != nil {
        utils.ErrorContext(ctx, "delete user failed",
            zap.Uint64("id", id),
            zap.Error(err),
        )
        return err
    }

    utils.InfoContext(ctx, "user deleted", zap.Uint64("id", id))
    return nil
}

func (s *UserService) List(ctx context.Context, page, pageSize int, keyword string) ([]model.User, int64, error) {
    users, total, err := s.userRepo.List(ctx, page, pageSize, keyword)
    if err != nil {
        utils.ErrorContext(ctx, "list users failed",
            zap.Error(err),
            zap.Int("page", page),
            zap.Int("page_size", pageSize),
        )
        return nil, 0, err
    }

    utils.DebugContext(ctx, "list users success",
        zap.Int("count", len(users)),
        zap.Int64("total", total),
    )

    return users, total, nil
}


========== Repo 层使用示例 ==========

import (
    "admin_server/internal/utils"
    "context"
    "go.uber.org/zap"
)

func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
    query := `INSERT INTO user (...) VALUES (...)`

    result, err := msqlx.NamedExec(query, user)
    if err != nil {
        // 记录数据库错误，会自动携带 request_id
        utils.ErrorContext(ctx, "create user db failed",
            zap.Error(err),
            zap.String("username", user.Username),
        )
        return fmt.Errorf("create user failed: %w", err)
    }

    id, _ := result.LastInsertId()
    user.ID = uint64(id)

    // 记录调试日志
    utils.DebugContext(ctx, "user created in db",
        zap.Uint64("user_id", user.ID),
        zap.String("username", user.Username),
    )

    return nil
}

func (r *UserRepo) GetByID(ctx context.Context, id uint64) (*model.User, error) {
    query := `SELECT * FROM user WHERE id = ? AND deleted_at IS NULL`

    var user model.User
    if err := msqlx.Get(&user, query, id); err != nil {
        utils.DebugContext(ctx, "get user by id not found",
            zap.Uint64("id", id),
            zap.Error(err),
        )
        return nil, fmt.Errorf("get user by id failed: %w", err)
    }

    return &user, nil
}

func (r *UserRepo) Update(ctx context.Context, user *model.User) error {
    query := `UPDATE user SET ... WHERE id = :id`

    _, err := msqlx.NamedExec(query, user)
    if err != nil {
        utils.ErrorContext(ctx, "update user db failed",
            zap.Uint64("id", user.ID),
            zap.Error(err),
        )
        return fmt.Errorf("update user failed: %w", err)
    }

    utils.DebugContext(ctx, "user updated in db", zap.Uint64("id", user.ID))
    return nil
}

func (r *UserRepo) Delete(ctx context.Context, id uint64) error {
    query := `UPDATE user SET deleted_at = NOW() WHERE id = ?`

    _, err := msqlx.Exec(query, id)
    if err != nil {
        utils.ErrorContext(ctx, "delete user db failed",
            zap.Uint64("id", id),
            zap.Error(err),
        )
        return fmt.Errorf("delete user failed: %w", err)
    }

    utils.DebugContext(ctx, "user deleted in db", zap.Uint64("id", id))
    return nil
}


========== 日志输出示例 ==========

当客户端发起请求时，所有层的日志都会携带相同的 request_id：

2024-01-15 10:30:45.123 [INFO] request started
    request_id=abc123def456
    method=POST
    path=/users
    client_ip=192.168.1.100

2024-01-15 10:30:45.125 [DEBUG] user created in db
    request_id=abc123def456
    user_id=123
    username=zhangsan

2024-01-15 10:30:45.126 [INFO] user created
    request_id=abc123def456
    user_id=123
    username=zhangsan

2024-01-15 10:30:45.127 [INFO] request completed
    request_id=abc123def456
    method=POST
    path=/users
    status=200
    duration=4ms

这样可以通过 request_id 追踪整个请求链路：
- 请求入口 (middleware)
- 数据库操作 (repo)
- 业务逻辑 (service)
- 响应返回 (middleware)


========== 在已有代码中迁移 ==========

1. 修改 Service 接口，添加 context.Context 参数作为第一个参数
2. 修改 Repo 接口，添加 context.Context 参数作为第一个参数
3. 在 Handler 中使用 ctx := c.Request.Context() 获取 context
4. 将 ctx 传递给 Service 和 Repo
5. 使用 utils.XXXContext(ctx, ...) 替代 mlog.XXX(...) 记录日志

注意：
- context 应该作为函数的第一个参数
- 命名通常为 ctx
- 日志函数从 mlog.Info 改为 utils.InfoContext

*/
