# Makefile for Go Admin Element

.PHONY: help proto proto-model proto-server proto-clean proto-verify deps build-server permissions

# 默认目标
help:
	@echo "Available targets:"
	@echo "  make proto         - 生成所有 protobuf 代码"
	@echo "  make proto-model   - 只生成数据库模型"
	@echo "  make proto-server  - 只生成 Server API 代码"
	@echo "  make proto-clean   - 清理生成的代码"
	@echo "  make proto-verify  - 验证生成的代码"
	@echo "  make permissions   - 生成前后端权限常量代码"
	@echo "  make build-server  - 编译后端（自动注入 git 版本信息）"
	@echo "  make deps          - 安装依赖"

# 生成所有 protobuf 代码
proto:
	@echo "[Proto] 生成所有代码..."
	python3 generate_proto.py --all

# 只生成数据库模型
proto-model:
	@echo "[Proto] 生成数据库模型..."
	python3 generate_proto.py --model

# 只生成 Server API 代码
proto-server:
	@echo "[Proto] 生成 Server API..."
	python3 generate_proto.py --server

# 清理生成的代码
proto-clean:
	@echo "[Proto] 清理生成的代码..."
	python3 generate_proto.py --clean

# 验证生成的代码
proto-verify:
	@echo "[Proto] 验证生成的代码..."
	python3 verify_proto.py

# 编译后端（自动注入 git 版本信息）
build-server:
	@echo "[Build] 编译后端服务..."
	python3 build_server.py

# 生成前后端权限常量代码
permissions:
	@echo "[Permissions] 生成权限常量代码..."
	python3 generate_permissions.py

# 安装依赖
deps:
	@echo "[Deps] 安装 Go 依赖..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@echo "[Deps] 请确保已安装 protoc:"
	@echo "  macOS: brew install protobuf"
	@echo "  Linux: apt-get install -y protobuf-compiler"
