#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Protobuf 代码生成脚本

功能：
1. 从 model.proto 生成 Go 数据库模型（添加 gorm tag）
2. 从 server.proto 生成 Go handler 请求响应结构体（添加 json tag）
3. 从 server.proto 生成前端 TypeScript 类型定义

依赖：
- protoc (Protocol Buffers compiler)
- protoc-gen-go

安装依赖：
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
"""

import argparse
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path
from typing import List, Optional

# 项目根目录
PROJECT_ROOT = Path(__file__).parent
PROTO_DIR = PROJECT_ROOT / "proto"
GO_OUT_DIR = PROJECT_ROOT / "admin_server"
TS_OUT_DIR = PROJECT_ROOT / "admin_cli" / "src" / "types"

# 添加 protoc 到 PATH
PROTOC_BIN = PROJECT_ROOT / "protoc-33.2-win64" / "bin"
if PROTOC_BIN.exists():
    os.environ["PATH"] = str(PROTOC_BIN) + os.pathsep + os.environ.get("PATH", "")


def run_command(cmd: List[str], cwd: Optional[Path] = None) -> bool:
    """执行命令并返回是否成功"""
    print(f"[EXEC] {' '.join(cmd)}")
    try:
        result = subprocess.run(
            cmd,
            cwd=cwd or PROJECT_ROOT,
            capture_output=True,
            text=True,
            check=True
        )
        if result.stdout:
            print(result.stdout)
        return True
    except subprocess.CalledProcessError as e:
        print(f"[ERROR] Command failed: {e}")
        if e.stdout:
            print(f"[STDOUT] {e.stdout}")
        if e.stderr:
            print(f"[STDERR] {e.stderr}")
        return False


def generate_go_from_proto(proto_file: Path, out_dir: Path, go_package: str) -> bool:
    """
    使用 protoc 生成 Go 代码
    
    Args:
        proto_file: proto 文件路径
        out_dir: 输出目录的根目录 (如 admin_server/)
        go_package: go_package 选项值 (如 admin_server/internal/models/model)
    """
    if not proto_file.exists():
        print(f"[ERROR] Proto file not found: {proto_file}")
        return False

    # 确保输出目录存在
    out_dir.mkdir(parents=True, exist_ok=True)

    # 构建 protoc 命令
    # 使用 --go_opt=module=xxx 来正确设置模块路径
    # 这样生成的文件会在正确的位置
    cmd = [
        "protoc",
        f"--proto_path={PROTO_DIR}",
        f"--go_out={out_dir}",
        f"--go_opt=module={go_package}",
        str(proto_file),
    ]

    return run_command(cmd)


def find_generated_file(out_dir: Path, pattern: str) -> Optional[Path]:
    """在输出目录中查找生成的文件"""
    files = list(out_dir.rglob(pattern))
    if files:
        return files[0]
    return None


def add_tags_to_file(file_path: Path, tags: List[str], case_style: str = "snake") -> bool:
    """调用 add_tags.py 为文件添加 tag"""
    if not file_path.exists():
        print(f"[SKIP] File not found: {file_path}")
        return False

    cmd = [
        sys.executable,
        str(PROJECT_ROOT / "add_tags.py"),
        "-f", str(file_path),
        "-c", case_style,
        "-w",
    ]
    
    for tag in tags:
        cmd.extend(["-t", tag])

    return run_command(cmd)


def post_process_model_file(file_path: Path) -> bool:
    """后处理 model 文件，添加数据库模型特有的 tag"""
    if not file_path.exists():
        return False

    # 读取文件内容
    with open(file_path, 'r', encoding='utf-8') as f:
        content = f.read()

    # 添加 gorm tag 和 json tag
    modified = False
    
    lines = content.split('\n')
    new_lines = []
    
    for line in lines:
        # 匹配结构体字段行（包括行尾注释）
        match = re.match(
            r'^(\s*)([A-Za-z_][A-Za-z0-9_]*)\s+([^`\s]+)\s*`([^`]*)`(?:\s*//.*)?$',
            line
        )
        
        if match:
            indent, field_name, field_type, existing_tags = match.groups()
            
            # 解析现有 tags
            tags = {}
            for m in re.finditer(r'([a-zA-Z0-9_\-]+):"([^"]*)"', existing_tags):
                tags[m.group(1)] = m.group(2)
            
            # 如果没有 protobuf tag，说明不是 protobuf 生成的字段，跳过
            if 'protobuf' not in tags:
                new_lines.append(line)
                continue
            
            # 提取 proto 中的字段名（snake_case）
            proto_name = tags.get('protobuf', '')
            snake_name = field_name
            
            # 从 protobuf tag 中提取 name
            name_match = re.search(r'name=([a-z_][a-z0-9_]*)', proto_name)
            if name_match:
                snake_name = name_match.group(1)
            else:
                snake_name = to_snake(field_name)
            
            # 添加/更新 json tag
            if 'json' not in tags:
                tags['json'] = f"{snake_name},omitempty"
            
            # 添加 db tag（sqlx 使用）
            if 'db' not in tags:
                tags['db'] = snake_name
            
            # 重建 tag 字符串
            tag_parts = []
            if 'protobuf' in tags:
                tag_parts.append(f'protobuf:"{tags["protobuf"]}"')
            if 'json' in tags:
                tag_parts.append(f'json:"{tags["json"]}"')
            if 'db' in tags:
                tag_parts.append(f'db:"{tags["db"]}"')
            
            new_tag_str = ' '.join(tag_parts)
            new_line = f"{indent}{field_name} {field_type} `{new_tag_str}`"
            new_lines.append(new_line)
            modified = True
        else:
            new_lines.append(line)
    
    if modified:
        with open(file_path, 'w', encoding='utf-8') as f:
            f.write('\n'.join(new_lines))
        print(f"[POST-PROCESS] {file_path}")
    
    return True


def to_snake(name: str) -> str:
    """将字段名转换为 snake_case"""
    s1 = re.sub('(.)([A-Z][a-z]+)', r'\1_\2', name)
    s2 = re.sub('([a-z0-9])([A-Z])', r'\1_\2', s1)
    return s2.lower()


def to_camel(name: str) -> str:
    """将 snake_case 转换为 camelCase"""
    parts = name.split('_')
    return parts[0] + ''.join(word.capitalize() for word in parts[1:])


def generate_typescript_types(proto_file: Path, out_file: Path) -> bool:
    """生成 TypeScript 类型定义文件"""
    if not proto_file.exists():
        print(f"[ERROR] Proto file not found: {proto_file}")
        return False

    # 读取 proto 文件内容
    with open(proto_file, 'r', encoding='utf-8') as f:
        content = f.read()

    # 解析 message 定义
    message_pattern = r'message\s+(\w+)\s*\{([^}]+)\}'
    enum_pattern = r'enum\s+(\w+)\s*\{([^}]+)\}'
    
    from datetime import datetime
    ts_content = ["// Auto-generated TypeScript types from protobuf", ""]
    ts_content.append("// Generated at: " + str(datetime.now()))
    ts_content.append("")
    
    # 生成枚举
    for match in re.finditer(enum_pattern, content):
        enum_name, enum_body = match.groups()
        ts_content.append(f"export enum {enum_name} {{")
        
        for line in enum_body.split('\n'):
            line = line.strip()
            if line and not line.startswith('//'):
                m = re.match(r'(\w+)\s*=\s*(\d+)', line)
                if m:
                    name, value = m.groups()
                    ts_content.append(f"  {name} = {value},")
        
        ts_content.append("}")
        ts_content.append("")
    
    # 生成接口
    for match in re.finditer(message_pattern, content):
        msg_name, msg_body = match.groups()
        ts_content.append(f"export interface {msg_name} {{")
        
        for line in msg_body.split('\n'):
            line = line.strip()
            if line and not line.startswith('//'):
                field_match = re.match(
                    r'(repeated\s+)?([\w.]+)\s+(\w+)\s*=\s*\d+',
                    line
                )
                if field_match:
                    is_repeated, proto_type, field_name = field_match.groups()
                    ts_type = proto_type_to_ts(proto_type)
                    
                    if is_repeated:
                        ts_type = f"{ts_type}[]"
                    
                    camel_name = to_camel(field_name)
                    ts_content.append(f"  {camel_name}?: {ts_type};")
        
        ts_content.append("}")
        ts_content.append("")
    
    # 确保输出目录存在
    out_file.parent.mkdir(parents=True, exist_ok=True)
    
    # 写入文件
    with open(out_file, 'w', encoding='utf-8') as f:
        f.write('\n'.join(ts_content))
    
    print(f"[GENERATED] {out_file}")
    return True


def proto_type_to_ts(proto_type: str) -> str:
    """将 protobuf 类型转换为 TypeScript 类型"""
    type_mapping = {
        'string': 'string',
        'bytes': 'string',
        'bool': 'boolean',
        'int32': 'number',
        'int64': 'number',
        'uint32': 'number',
        'uint64': 'number',
        'sint32': 'number',
        'sint64': 'number',
        'fixed32': 'number',
        'fixed64': 'number',
        'sfixed32': 'number',
        'sfixed64': 'number',
        'float': 'number',
        'double': 'number',
        'google.protobuf.Timestamp': 'string',
        'google.protobuf.Empty': 'void',
    }
    
    if proto_type.startswith('google.protobuf.'):
        return type_mapping.get(proto_type, 'any')
    
    return type_mapping.get(proto_type, proto_type)


def generate_model():
    """生成数据库模型"""
    print("\n========== Generating Model ==========")
    
    proto_file = PROTO_DIR / "model.proto"
    
    # 确保目标目录存在
    model_dir = GO_OUT_DIR / "internal" / "models" / "model"
    model_dir.mkdir(parents=True, exist_ok=True)
    
    # 生成 Go 代码
    # go_package = "admin_server/internal/models/model"
    if not generate_go_from_proto(
        proto_file,
        GO_OUT_DIR,
        "admin_server"
    ):
        return False
    
    # 查找生成的文件并后处理
    generated_file = model_dir / "model.pb.go"
    if generated_file.exists():
        post_process_model_file(generated_file)
    else:
        # 尝试查找
        files = list(model_dir.glob("*.pb.go"))
        if files:
            for f in files:
                post_process_model_file(f)
        else:
            print(f"[WARN] No .pb.go files found in {model_dir}")
    
    print("[DONE] Model generation completed")
    return True


def generate_server():
    """生成 Server 请求响应和 TypeScript 类型"""
    print("\n========== Generating Server ==========")
    
    proto_file = PROTO_DIR / "server.proto"
    pb_dir = GO_OUT_DIR / "internal" / "handler" / "pb"
    ts_file = TS_OUT_DIR / "api.ts"
    
    # 确保目标目录存在
    pb_dir.mkdir(parents=True, exist_ok=True)
    TS_OUT_DIR.mkdir(parents=True, exist_ok=True)
    
    # 生成 Go 代码
    if not generate_go_from_proto(
        proto_file,
        GO_OUT_DIR,
        "admin_server"
    ):
        return False
    
    # 查找生成的文件并添加 json tag
    generated_file = pb_dir / "server.pb.go"
    if generated_file.exists():
        add_tags_to_file(generated_file, ["json:camel"], "camel")
    else:
        files = list(pb_dir.glob("*.pb.go"))
        if files:
            for f in files:
                add_tags_to_file(f, ["json:camel"], "camel")
        else:
            print(f"[WARN] No .pb.go files found in {pb_dir}")
    
    # 生成 TypeScript 类型
    generate_typescript_types(proto_file, ts_file)
    
    print("[DONE] Server generation completed")
    return True


def clean_generated():
    """清理生成的文件"""
    print("\n========== Cleaning Generated Files ==========")
    
    # 清理 Go 生成的文件
    dirs_to_clean = [
        GO_OUT_DIR / "internal" / "models" / "model",
        GO_OUT_DIR / "internal" / "handler" / "pb",
    ]
    
    for dir_path in dirs_to_clean:
        if dir_path.exists():
            for f in dir_path.glob("*.pb.go"):
                print(f"[REMOVE] {f}")
                f.unlink()
    
    # 清理 TypeScript
    if TS_OUT_DIR.exists():
        for f in TS_OUT_DIR.glob("*.ts"):
            print(f"[REMOVE] {f}")
            f.unlink()
    
    print("[DONE] Clean completed")


def check_dependencies():
    """检查必要的依赖是否安装"""
    deps = ['protoc', 'protoc-gen-go']
    missing = []
    
    for dep in deps:
        if not shutil.which(dep):
            missing.append(dep)
    
    if missing:
        print("[ERROR] Missing dependencies:")
        for dep in missing:
            print(f"  - {dep}")
        print("\nPlease install:")
        print("  1. protoc: https://grpc.io/docs/protoc-installation/")
        print("  2. protoc-gen-go: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest")
        return False
    
    return True


def main():
    parser = argparse.ArgumentParser(
        description='Generate Go and TypeScript code from protobuf definitions',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  # 生成所有代码
  python generate_proto.py --all
  
  # 只生成模型
  python generate_proto.py --model
  
  # 只生成 server 相关代码
  python generate_proto.py --server
  
  # 清理生成的文件
  python generate_proto.py --clean
"""
    )
    parser.add_argument('--all', action='store_true', help='生成所有代码')
    parser.add_argument('--model', action='store_true', help='生成数据库模型')
    parser.add_argument('--server', action='store_true', help='生成 Server 请求响应')
    parser.add_argument('--clean', action='store_true', help='清理生成的文件')
    parser.add_argument('--check', action='store_true', help='检查依赖')
    
    args = parser.parse_args()
    
    # 如果没有参数，默认生成所有
    if not any([args.all, args.model, args.server, args.clean, args.check]):
        args.all = True
    
    if args.check:
        sys.exit(0 if check_dependencies() else 1)
    
    if not check_dependencies():
        sys.exit(1)
    
    if args.clean:
        clean_generated()
        return
    
    success = True
    
    if args.all or args.model:
        success = generate_model() and success
    
    if args.all or args.server:
        success = generate_server() and success
    
    if success:
        print("\n[OK] All done!")
    else:
        print("\n[ERROR] Some errors occurred")
        sys.exit(1)


if __name__ == '__main__':
    main()
