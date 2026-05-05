# Go Admin Element

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Vue-3-4FC08D?logo=vue.js&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/Vite-5-646CFF?logo=vite&logoColor=white" alt="Vite" />
  <img src="https://img.shields.io/badge/Element_Plus-2-409EFF?logo=element&logoColor=white" alt="Element Plus" />
  <img src="https://img.shields.io/badge/Gin-1.12-008ECF?logo=gin&logoColor=white" alt="Gin" />
  <img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT" />
</p>

<p align="center">
  <b>基于 Go + Vue3 的轻量级中后台管理模板</b>
</p>

<p align="center">
  <a href="./README.en.md">English</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#功能特性">功能特性</a> ·
  <a href="#项目结构">项目结构</a> ·
  <a href="#api文档">API 文档</a>
</p>

---

## 📸 预览

> - ![登录页](./img/img0.png)
> - ![Demo](./img/img.png)
> - ![Demo图](./img/img4.png)
> - ![角色权限配置页](./img/img2.png)
> - ![菜单管理树形页](./img/img3.png)

## ✨ 功能特性

- **🎨 现代化前端** — Vue 3 + Vite + TypeScript + Element Plus， Composition API 编写
- **🔐 RBAC 权限管理** — 基于角色的访问控制，支持菜单权限与按钮级权限（`v-permission` 指令）
- **🌐 国际化支持** — 内置 `zh-CN` / `en-US` 双语切换
- **🚀 动态路由** — 后端返回菜单树，前端动态生成路由与侧边栏
- **📝 操作日志** — 自动记录 HTTP 请求，支持请求/响应内容追踪与敏感字段脱敏
- **🛡️ JWT 认证** — 基于 `golang-jwt/jwt/v5` 的无状态认证，支持 Token 刷新
- **⚡ 性能友好** — Session 对象池复用、异步日志写入、数据库连接池管理
- **🔧 代码生成** — 基于 Protobuf 自动生成 Go 模型、Handler、TypeScript API
- **📦 多数据库支持** — SQLite（零配置开箱即用）、MySQL（生产环境）
- **📊 版本追踪** — 编译时自动注入 Git 分支 / Tag / Commit Hash

## 🛠️ 技术栈

### 后端

| 技术 | 版本 | 说明 |
|------|------|------|
| Go | 1.25+ | 核心语言 |
| Gin | 1.12 | Web 框架 |
| sqlx | 1.4 | 数据库 ORM 增强 |
| Cobra | 1.10 | CLI 命令框架 |
| Viper | 1.21 | 配置管理 |
| Zap | 1.27 | 结构化日志 |
| JWT | v5 | Token 认证 |
| bcrypt | — | 密码哈希 |

### 前端

| 技术 | 版本 | 说明 |
|------|------|------|
| Vue | 3.4+ | 前端框架 |
| Vite | 5+ | 构建工具 |
| TypeScript | 5+ | 类型安全 |
| Element Plus | 2+ | UI 组件库 |
| Pinia | 2+ | 状态管理 |
| Vue Router | 4+ | 路由管理 |
| Vue I18n | 9+ | 国际化 |
| Axios | 1.6+ | HTTP 客户端 |
| ECharts | 5+ | 图表库 |

## 🚀 快速开始

### 环境要求

- Go 1.25+
- Node.js 18+
- Git
- MySQL 8.0（可选，默认使用 SQLite）

### 1. 克隆项目

```bash
git clone https://github.com/yourname/go_admin_element.git
cd go_admin_element
```

### 2. 启动后端

```bash
cd admin_server

# 复制配置文件
cp server.toml.example server.toml

# 方式一：使用脚本构建（推荐，自动注入 Git 版本信息）
cd ..
python build_server.py
cd admin_server
./admin-server server

# 方式二：直接运行（开发调试）
go run main.go server
```

后端默认监听 `http://127.0.0.1:8080`。

### 3. 启动前端

```bash
cd admin_cli

# 安装依赖
npm install

# 开发模式
npm run dev

# 生产构建
npm run build
```

前端默认访问 `http://localhost:5173`，会自动代理到后端 `8080` 端口。

### 4. 登录系统

打开浏览器访问前端地址，使用默认账号登录：

- **用户名**: `admin`
- **密码**: `admin123`

> 首次启动会自动执行数据库迁移并插入默认管理员账号。

---

## 🐳 Docker 部署（可选）

> 后续将补充 `docker-compose.yml`，实现一键启动前后端 + 数据库。

---

## 📁 项目结构

```
go_admin_element/
├── admin_server/          # Go 后端
│   ├── cmd/               # CLI 命令（server / migrate / version / config）
│   ├── internal/
│   │   ├── conf/          # 配置加载
│   │   ├── db/            # 数据库封装（sqlx）
│   │   ├── define/        # 常量、Session、HTTP 状态码
│   │   ├── handler/       # HTTP 处理器
│   │   ├── middleware/    # 中间件（JWT、日志、权限、恢复）
│   │   ├── migrate/       # 数据库迁移
│   │   ├── models/        # 模型 + 数据访问层
│   │   ├── router/        # 路由注册
│   │   ├── service/       # 业务逻辑层
│   │   └── utils/         # 工具函数
│   ├── migrations/        # SQL 迁移文件
│   └── main.go            # 入口
│
├── admin_cli/             # Vue3 前端
│   ├── src/
│   │   ├── api/           # API 接口定义
│   │   ├── components/    # 公共组件
│   │   ├── composables/   # 组合式函数
│   │   ├── directives/    # 自定义指令（权限）
│   │   ├── layout/        # 布局组件
│   │   ├── router/        # 路由配置
│   │   ├── stores/        # Pinia 状态管理
│   │   ├── styles/        # 全局样式
│   │   ├── utils/         # 工具函数
│   │   └── views/         # 页面视图
│   └── scripts/           # 构建脚本
│
├── proto/                 # Protobuf 定义
├── build_server.py        # 后端构建脚本（注入 Git 版本）
├── generate_proto.py      # Proto 代码生成脚本
├── Makefile               # 常用命令
└── README.md
```

---

## ⚙️ 配置说明

后端配置文件为 `admin_server/server.toml`：

```toml
[server]
host = "0.0.0.0"
port = 8080
mode = "debug"          # debug / release / test

[database]
driver = "sqlite"       # sqlite / mysql
host = "127.0.0.1"
port = 3306
username = "root"
password = "root"
database = "admin"

[jwt]
secret = "your-secret-key"
expire = 86400          # Token 有效期（秒）
```

---

## 📚 API 文档

- **自动生成的 API 清单**: 详见 [`API.md`](./API.md)
- **Swagger 文档**: 后续将接入 `gin-swagger` 提供在线调试

---

## 🔨 构建与版本

### 后端构建（带版本注入）

```bash
python build_server.py
```

该脚本会自动获取当前 Git 分支、Tag、Commit Hash，通过 `-ldflags` 注入到二进制中：

```bash
./admin_server/admin-server version
# 输出示例：
# admin-server version main-973620d
# Git branch: main
# Git commit: 973620d
# Build time: 2026-04-24T07:30:00Z
```

### 交叉编译

```bash
python build_server.py --os linux --arch amd64
```

---

## 🧪 测试

### 后端测试

```bash
cd admin_server
go test ./...
```

### 前端类型检查

```bash
cd admin_cli
npm run type-check
```

---

## 📌 路线图

- [x] 用户 / 角色 / 菜单管理
- [x] JWT 认证与权限控制
- [x] 操作日志
- [x] 国际化
- [x] Git 版本注入
- [ ] Docker & docker-compose 一键部署
- [ ] Swagger 在线文档
- [ ] 健康检查与监控端点
- [ ] 速率限制
- [ ] 前端单元测试
- [ ] 在线演示站点

---

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

请确保：
1. 代码通过 `go fmt` / `gofmt` 格式化
2. 后端测试通过 `go test ./...`
3. 前端构建通过 `npm run build`

---

## 📄 许可证

本项目基于 [MIT License](./LICENSE) 开源。

---

<p align="center">
  如果这个项目对你有帮助，请点个 ⭐ Star 支持一下！
</p>
