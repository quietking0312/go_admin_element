# Protobuf 代码生成方案

## 目录结构

```
proto/
├── README.md          # 本文件
├── model.proto        # 数据库模型定义
└── server.proto       # API 请求响应定义
```

## 功能说明

### model.proto
用于生成后端数据库模型（Model），包含：
- User（用户）
- Role（角色）
- Menu（菜单）
- RoleMenu（角色菜单关联）
- OperationLog（操作日志）

生成的 Go 代码包含 `gorm` tag，可直接用于数据库操作。

### server.proto
用于生成前后端交互的请求/响应结构，包含：
- 用户模块 API
- 角色模块 API
- 菜单模块 API
- 认证模块 API
- 文件上传 API

同时生成：
- Go 代码（后端 handler 使用）
- TypeScript 类型（前端使用）

## 使用方法

### 1. 安装依赖

```bash
# 安装 protoc
# macOS
brew install protobuf

# Linux
apt-get install -y protobuf-compiler

# Windows
# 下载：https://github.com/protocolbuffers/protobuf/releases

# 安装 Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

# 安装 TypeScript 插件（可选）
npm install -g @protobuf-ts/plugin
```

### 2. 生成代码

```bash
# 生成所有代码（模型 + Server + TypeScript）
python generate_proto.py --all

# 只生成数据库模型
python generate_proto.py --model

# 只生成 Server 代码（包含 TypeScript）
python generate_proto.py --server

# 清理生成的文件
python generate_proto.py --clean

# 检查依赖
python generate_proto.py --check
```

### 3. 生成文件位置

#### Go 代码
- **Model**: `admin_server/internal/models/model/*.pb.go`
- **Server**: `admin_server/internal/handler/pb/*.pb.go`

#### TypeScript 类型
- **API 类型**: `admin_cli/src/types/api.ts`

## Proto 编写规范

### model.proto 规范

1. 使用 `message` 定义数据库表结构
2. 字段编号保持唯一
3. 时间字段使用 `google.protobuf.Timestamp`
4. 软删除字段统一命名为 `deleted_at`

示例：
```protobuf
message User {
  uint64 id = 1;
  string username = 2;
  string password = 3;
  google.protobuf.Timestamp created_at = 4;
  google.protobuf.Timestamp deleted_at = 5;  // 软删除
}
```

生成的 Go 代码会自动添加：
```go
type User struct {
    ID        uint64    `protobuf:"..." json:"id,omitempty" gorm:"column:id"`
    Username  string    `protobuf:"..." json:"username,omitempty" gorm:"column:username"`
    Password  string    `protobuf:"..." json:"password,omitempty" gorm:"column:password"`
    CreatedAt time.Time `protobuf:"..." json:"created_at,omitempty" gorm:"column:created_at"`
    DeletedAt time.Time `protobuf:"..." json:"deleted_at,omitempty" gorm:"column:deleted_at;index"`
}
```

### server.proto 规范

1. 请求/响应消息命名规范：
   - 请求：`XxxRequest`
   - 响应：`XxxResponse`
   - 数据：`XxxInfo` 或 `XxxData`

2. 路径参数在 proto 中注释说明：
   ```protobuf
   message GetUserRequest {
     uint64 id = 1;  // 用户ID（路径参数）
   }
   ```

3. 分页参数统一：
   ```protobuf
   int32 page = 1;       // 页码，默认1
   int32 page_size = 2;  // 每页数量，默认10
   ```

4. 时间字段返回字符串（ISO 8601 格式），便于前端处理

## 前端使用示例

生成的 TypeScript 类型：

```typescript
// admin_cli/src/types/api.ts

export interface UserInfo {
  id?: number;
  username?: string;
  nickname?: string;
  email?: string;
  // ...
}

export interface CreateUserRequest {
  username?: string;
  password?: string;
  nickname?: string;
  // ...
}

export interface CreateUserResponse {
  code?: number;
  message?: string;
  data?: UserInfo;
}
```

在 Vue/React 中使用：

```typescript
import { CreateUserRequest, CreateUserResponse, UserInfo } from '@/types/api';

// 发送请求
const req: CreateUserRequest = {
  username: 'zhangsan',
  password: '123456',
  nickname: '张三'
};

const resp = await fetch('/api/users', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(req)
}).then(r => r.json()) as CreateUserResponse;

// 使用响应
if (resp.code === 0) {
  const user: UserInfo = resp.data;
  console.log(user.username);
}
```

## 后端使用示例

### Model 层

```go
package model

// 生成的代码在 model.pb.go
// 可直接用于 GORM

func GetUserByID(id uint64) (*User, error) {
    var user User
    if err := db.First(&user, id).Error; err != nil {
        return nil, err
    }
    return &user, nil
}
```

### Handler 层

```go
package handler

import "admin_server/internal/handler/pb"

func (h *UserHandler) Create(c *gin.Context) {
    var req pb.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"code": 400, "message": err.Error()})
        return
    }
    
    // req.Username, req.Password, req.Nickname ...
    
    resp := &pb.CreateUserResponse{
        Code: 0,
        Message: "success",
        Data: &pb.UserInfo{
            Id: user.ID,
            Username: user.Username,
            // ...
        },
    }
    
    c.JSON(200, resp)
}
```

## 更新流程

当需要修改数据结构时：

1. **修改 proto 文件**：
   ```bash
   vim proto/server.proto
   ```

2. **重新生成代码**：
   ```bash
   python generate_proto.py --all
   ```

3. **提交变更**：
   ```bash
   git add proto/ admin_server/internal/models/model/*.pb.go
   git add admin_server/internal/handler/pb/*.pb.go
   git add admin_cli/src/types/api.ts
   git commit -m "update: modify user model"
   ```

## 注意事项

1. **不要手动修改生成的文件**（`.pb.go`, `api.ts`），否则下次生成会覆盖
2. **保留字段编号**：proto 中的字段编号一旦分配，不要随意更改
3. **向后兼容**：添加新字段时使用新的编号，不要复用已删除的编号
4. **敏感字段**：密码等敏感字段在 proto 中定义，但可以通过 json tag 控制是否序列化

## 扩展配置

### 自定义 Tag 生成

编辑 `generate_proto.py` 中的 `post_process_model_file` 函数，可以自定义生成的 tag：

```python
# 添加自定义 tag
if field_name == 'password':
    tags['json'] = '-'  // 不序列化到 JSON
```

### 生成 gRPC 代码

如需生成 gRPC 代码，修改 `generate_go_from_proto` 函数：

```python
cmd = [
    "protoc",
    f"--proto_path={PROTO_DIR}",
    f"--go_out={GO_OUT_DIR}",
    f"--go-grpc_out={GO_OUT_DIR}",  # 添加这行
    # ...
]
```
