# Protobuf 代码生成方案 - 完整说明

## 📋 概述

本方案使用 protobuf 作为前后端数据结构的统一描述语言：

- **model.proto** → 生成 Go 数据库模型（带 gorm tag）
- **server.proto** → 生成 Go API 结构 + TypeScript 前端类型

## 📁 文件结构

```
项目根目录/
├── proto/
│   ├── model.proto          # 数据库模型定义
│   ├── server.proto         # API 请求响应定义
│   └── README.md            # proto 编写规范
├── generate_proto.py        # 代码生成脚本
├── verify_proto.py          # 验证脚本
├── add_tags.py              # Tag 添加工具
├── Makefile                 # 快捷命令
├── proto_quickstart.sh      # 快速开始脚本
└── PROTO_SETUP.md           # 本文件
```

## 🚀 快速开始

### 1. 安装依赖

**macOS:**
```bash
brew install protobuf
brew install protoc-gen-go
```

**Linux:**
```bash
apt-get install -y protobuf-compiler
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
```

**Windows:**
1. 下载 [protoc](https://github.com/protocolbuffers/protobuf/releases)
2. 添加到 PATH
3. 安装 Go 插件: `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`

### 2. 生成代码

```bash
# 使用 Makefile
make proto

# 或使用 Python 脚本
python generate_proto.py --all

# 或使用快速开始脚本
bash proto_quickstart.sh
```

### 3. 验证生成结果

```bash
make proto-verify
```

## 📝 Proto 文件说明

### model.proto

定义数据库表结构，生成带 `gorm` tag 的 Go 结构体：

```protobuf
message User {
  uint64 id = 1;
  string username = 2;
  string password = 3;
  google.protobuf.Timestamp created_at = 4;
}
```

生成的 Go 代码：
```go
type User struct {
    ID       uint64    `protobuf:"..." json:"id,omitempty" gorm:"column:id"`
    Username string    `protobuf:"..." json:"username,omitempty" gorm:"column:username"`
    Password string    `protobuf:"..." json:"password,omitempty" gorm:"column:password"`
    CreatedAt time.Time `protobuf:"..." json:"created_at,omitempty" gorm:"column:created_at"`
}
```

### server.proto

定义 API 请求响应，生成带 `json` tag 的 Go 结构体和 TypeScript 类型：

```protobuf
message CreateUserRequest {
  string username = 1;
  string password = 2;
}

message CreateUserResponse {
  int32 code = 1;
  string message = 2;
  UserInfo data = 3;
}
```

生成的 TypeScript：
```typescript
export interface CreateUserRequest {
  username?: string;
  password?: string;
}

export interface CreateUserResponse {
  code?: number;
  message?: string;
  data?: UserInfo;
}
```

## 🎯 使用示例

### 后端使用（Go）

```go
package handler

import (
    "admin_server/internal/handler/pb"
    "github.com/gin-gonic/gin"
)

func (h *UserHandler) Create(c *gin.Context) {
    var req pb.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"code": 400, "message": err.Error()})
        return
    }
    
    // req.Username, req.Password 自动绑定
    
    resp := &pb.CreateUserResponse{
        Code: 0,
        Message: "success",
        Data: &pb.UserInfo{...},
    }
    
    c.JSON(200, resp)
}
```

### 前端使用（TypeScript/Vue）

```typescript
import { CreateUserRequest, CreateUserResponse, UserInfo } from '@/types/api';

async function createUser(userData: CreateUserRequest): Promise<void> {
    const response = await fetch('/api/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(userData)
    });
    
    const result: CreateUserResponse = await response.json();
    
    if (result.code === 0) {
        const user: UserInfo = result.data;
        console.log('Created:', user.username);
    }
}
```

## 🔧 命令参考

### Makefile 命令

```bash
make proto         # 生成所有 protobuf 代码
make proto-model   # 只生成数据库模型
make proto-server  # 只生成 Server API
make proto-clean   # 清理生成的代码
make proto-verify  # 验证生成的代码
make deps          # 安装依赖
```

### Python 脚本命令

```bash
python generate_proto.py --all     # 生成所有代码
python generate_proto.py --model   # 只生成模型
python generate_proto.py --server  # 只生成 Server
python generate_proto.py --clean   # 清理生成文件
python generate_proto.py --check   # 检查依赖
```

## 🔍 验证检查项

运行 `make proto-verify` 会检查：

1. **Go 代码编译**：生成的 .pb.go 文件是否能正常编译
2. **TypeScript 类型**：api.ts 是否存在并包含必要类型
3. **Tag 生成**：是否正确添加了 json/gorm tag

## 🎨 自定义配置

### 修改 Tag 生成规则

编辑 `generate_proto.py` 中的 `post_process_model_file` 函数：

```python
# 为特定字段添加自定义 tag
if field_name == 'password':
    tags['json'] = '-'  # 不序列化到 JSON
if 'deleted_at' in snake_name:
    tags['gorm'] = 'index'  # 添加数据库索引
```

### 添加新的 API 模块

1. 在 `server.proto` 中添加消息定义：
```protobuf
message XxxRequest { ... }
message XxxResponse { ... }
```

2. 重新生成代码：
```bash
make proto
```

3. 前后端即可使用新的类型

## ⚠️ 注意事项

1. **不要手动修改生成的文件**（`.pb.go`, `api.ts`），下次生成会覆盖
2. **保留字段编号**：proto 中的字段编号一旦分配，不要随意更改
3. **向后兼容**：添加新字段时使用新的编号
4. **提交到 Git**：proto 文件和生成的代码都应该提交到版本控制

## 📚 相关文档

- [proto/README.md](proto/README.md) - Proto 编写规范
- [add_tags.py](add_tags.py) - Tag 添加工具说明
- [API.md](API.md) - API 接口文档（如果有）

## 💡 最佳实践

1. **定义先行**：先修改 proto，再生成代码，最后实现业务逻辑
2. **类型驱动**：利用 TypeScript 类型检查，减少前后端对接错误
3. **统一规范**：保持 proto 命名规范，提高可读性
4. **版本管理**：proto 变更视为接口变更，需要通知相关人员
