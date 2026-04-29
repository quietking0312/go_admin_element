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
  <b>A lightweight admin dashboard template built with Go + Vue3</b>
</p>

<p align="center">
  <a href="./README.md">中文</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="#features">Features</a> ·
  <a href="#project-structure">Project Structure</a> ·
  <a href="#api-documentation">API Docs</a>
</p>

---

## 📸 Preview

> Place screenshots here to showcase the project:
> - Login page
> - Dashboard home
> - User management list
> - Role & permission config
> - Menu management tree

## ✨ Features

- **🎨 Modern Frontend** — Vue 3 + Vite + TypeScript + Element Plus, written with Composition API
- **🔐 RBAC Permission** — Role-based access control with menu and button-level permissions (`v-permission` directive)
- **🌐 Internationalization** — Built-in `zh-CN` / `en-US` language switching
- **🚀 Dynamic Routing** — Backend returns menu tree, frontend generates routes and sidebar dynamically
- **📝 Operation Logs** — Automatic HTTP request logging with request/response tracing and sensitive field masking
- **🛡️ JWT Authentication** — Stateless auth based on `golang-jwt/jwt/v5`, supports token refresh
- **⚡ Performance Friendly** — Session object pool reuse, async logging, database connection pooling
- **🔧 Code Generation** — Auto-generate Go models, handlers, and TypeScript APIs from Protobuf
- **📦 Multi-Database** — SQLite (zero-config out of the box) / MySQL (production)
- **📊 Version Tracking** — Auto-inject Git branch / tag / commit hash at build time

## 🛠️ Tech Stack

### Backend

| Tech | Version | Description |
|------|---------|-------------|
| Go | 1.25+ | Core language |
| Gin | 1.12 | Web framework |
| sqlx | 1.4 | Database ORM enhancement |
| Cobra | 1.10 | CLI framework |
| Viper | 1.21 | Configuration management |
| Zap | 1.27 | Structured logging |
| JWT | v5 | Token authentication |
| bcrypt | — | Password hashing |

### Frontend

| Tech | Version | Description |
|------|---------|-------------|
| Vue | 3.4+ | Frontend framework |
| Vite | 5+ | Build tool |
| TypeScript | 5+ | Type safety |
| Element Plus | 2+ | UI component library |
| Pinia | 2+ | State management |
| Vue Router | 4+ | Routing |
| Vue I18n | 9+ | Internationalization |
| Axios | 1.6+ | HTTP client |
| ECharts | 5+ | Chart library |

## 🚀 Quick Start

### Prerequisites

- Go 1.25+
- Node.js 18+
- Git
- MySQL 8.0 (optional, SQLite is used by default)

### 1. Clone

```bash
git clone https://github.com/yourname/go_admin_element.git
cd go_admin_element
```

### 2. Start Backend

```bash
cd admin_server

# Copy config file
cp server.toml.example server.toml

# Option A: Build with script (recommended, auto-injects Git version)
cd ..
python build_server.py
cd admin_server
./admin-server server

# Option B: Run directly (for development)
go run main.go server
```

Backend listens on `http://127.0.0.1:8080` by default.

### 3. Start Frontend

```bash
cd admin_cli

# Install dependencies
npm install

# Development mode
npm run dev

# Production build
npm run build
```

Frontend dev server runs at `http://localhost:5173`, proxying API requests to backend `:8080`.

### 4. Login

Open your browser and visit the frontend URL, then login with the default credentials:

- **Username**: `admin`
- **Password**: `admin123`

> Database migrations and default admin account will be seeded automatically on first startup.

---

## 🐳 Docker Deployment (Optional)

> `docker-compose.yml` will be added soon for one-click deployment of frontend + backend + database.

---

## 📁 Project Structure

```
go_admin_element/
├── admin_server/          # Go backend
│   ├── cmd/               # CLI commands (server / migrate / version / config)
│   ├── internal/
│   │   ├── conf/          # Configuration loader
│   │   ├── db/            # Database wrapper (sqlx)
│   │   ├── define/        # Constants, Session, HTTP codes
│   │   ├── handler/       # HTTP handlers
│   │   ├── middleware/    # Middleware (JWT, logging, permission, recovery)
│   │   ├── migrate/       # Database migrations
│   │   ├── models/        # Models + data access layer
│   │   ├── router/        # Route registration
│   │   ├── service/       # Business logic layer
│   │   └── utils/         # Utility functions
│   ├── migrations/        # SQL migration files
│   └── main.go            # Entry point
│
├── admin_cli/             # Vue3 frontend
│   ├── src/
│   │   ├── api/           # API definitions
│   │   ├── components/    # Shared components
│   │   ├── composables/   # Composable functions
│   │   ├── directives/    # Custom directives (permission)
│   │   ├── layout/        # Layout components
│   │   ├── router/        # Router config
│   │   ├── stores/        # Pinia state management
│   │   ├── styles/        # Global styles
│   │   ├── utils/         # Utilities
│   │   └── views/         # Page views
│   └── scripts/           # Build scripts
│
├── proto/                 # Protobuf definitions
├── build_server.py        # Backend build script (injects Git version)
├── generate_proto.py      # Proto code generation script
├── Makefile               # Common commands
└── README.md
```

---

## ⚙️ Configuration

Backend config file: `admin_server/server.toml`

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
expire = 86400          # Token expiration (seconds)
```

---

## 📚 API Documentation

- **Auto-generated API list**: See [`API.md`](./API.md)
- **Swagger Docs**: `gin-swagger` integration is planned for interactive API exploration

---

## 🔨 Build & Version

### Backend Build (with version injection)

```bash
python build_server.py
```

This script automatically fetches the current Git branch, tag, and commit hash, injecting them into the binary via `-ldflags`:

```bash
./admin_server/admin-server version
# Example output:
# admin-server version main-973620d
# Git branch: main
# Git commit: 973620d
# Build time: 2026-04-24T07:30:00Z
```

### Cross Compilation

```bash
python build_server.py --os linux --arch amd64
```

---

## 🧪 Testing

### Backend Tests

```bash
cd admin_server
go test ./...
```

### Frontend Type Check

```bash
cd admin_cli
npm run type-check
```

---

## 📌 Roadmap

- [x] User / Role / Menu management
- [x] JWT authentication and permission control
- [x] Operation logs
- [x] Internationalization
- [x] Git version injection
- [ ] Docker & docker-compose one-click deployment
- [ ] Swagger online documentation
- [ ] Health check & monitoring endpoints
- [ ] Rate limiting
- [ ] Frontend unit tests
- [ ] Online demo site

---

## 🤝 Contributing

Issues and Pull Requests are welcome!

Please make sure:
1. Code is formatted with `go fmt`
2. Backend tests pass: `go test ./...`
3. Frontend builds successfully: `npm run build`

---

## 📄 License

This project is open-sourced under the [MIT License](./LICENSE).

---

<p align="center">
  If this project helps you, please give it a ⭐ Star!
</p>
