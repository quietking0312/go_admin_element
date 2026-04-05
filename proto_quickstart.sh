#!/bin/bash
# Proto 代码生成快速开始脚本

echo "=========================================="
echo "  Protobuf 代码生成工具"
echo "=========================================="
echo ""

# 检查 Python
if ! command -v python3 &> /dev/null; then
    echo "[ERROR] Python3 is not installed"
    exit 1
fi

# 检查依赖
echo "[1/4] 检查依赖..."
python3 generate_proto.py --check
if [ $? -ne 0 ]; then
    echo ""
    echo "请安装缺失的依赖："
    echo "  1. protoc: https://grpc.io/docs/protoc-installation/"
    echo "  2. protoc-gen-go: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest"
    exit 1
fi

echo ""
echo "[2/4] 清理旧的生成文件..."
python3 generate_proto.py --clean

echo ""
echo "[3/4] 生成 Go 模型代码..."
python3 generate_proto.py --model
if [ $? -ne 0 ]; then
    echo "[ERROR] 模型生成失败"
    exit 1
fi

echo ""
echo "[4/4] 生成 Server 和 TypeScript 代码..."
python3 generate_proto.py --server
if [ $? -ne 0 ]; then
    echo "[ERROR] Server 生成失败"
    exit 1
fi

echo ""
echo "=========================================="
echo "  ✓ 代码生成完成！"
echo "=========================================="
echo ""
echo "生成的文件："
echo "  - Go Model: admin_server/internal/models/model/"
echo "  - Go Handler: admin_server/internal/handler/pb/"
echo "  - TypeScript: admin_cli/src/types/api.ts"
echo ""
