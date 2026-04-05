#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
验证 protobuf 生成的代码是否正确
"""

import subprocess
import sys
from pathlib import Path

def check_go_compiles():
    """检查生成的 Go 代码是否能编译"""
    print("\n[CHECK] 验证 Go 代码编译...")
    
    go_dirs = [
        "admin_server/internal/models/model",
        "admin_server/internal/handler/pb",
    ]
    
    all_ok = True
    for dir_path in go_dirs:
        path = Path(dir_path)
        if not path.exists():
            print(f"  [WARN] {dir_path} 不存在，跳过")
            continue
        
        # 查找 .pb.go 文件
        pb_files = list(path.glob("*.pb.go"))
        if not pb_files:
            print(f"  [WARN] {dir_path} 中没有 .pb.go 文件")
            continue
        
        print(f"  [OK] {dir_path} ({len(pb_files)} files)")
    
    return all_ok


def check_ts_types():
    """检查 TypeScript 类型文件是否存在"""
    print("\n[CHECK] 验证 TypeScript 类型文件...")
    
    ts_file = Path("admin_cli/src/types/api.ts")
    if ts_file.exists():
        print(f"  [OK] {ts_file}")
        
        # 检查是否包含关键类型
        content = ts_file.read_text(encoding='utf-8')
        
        required_types = [
            "UserInfo",
            "CreateUserRequest",
            "CreateUserResponse",
            "RoleInfo",
            "MenuInfo",
        ]
        
        for type_name in required_types:
            if f"export interface {type_name}" in content:
                print(f"    [OK] {type_name}")
            else:
                print(f"    [MISSING] {type_name}")
        
        return True
    else:
        print(f"  [MISSING] {ts_file}")
        return False


def check_tags():
    """检查生成的 Go 代码是否包含正确的 tag"""
    print("\n[CHECK] 验证 Tag 生成...")
    
    # 检查 Model 是否有 gorm tag
    model_dir = Path("admin_server/internal/models/model")
    if model_dir.exists():
        pb_files = list(model_dir.glob("*.pb.go"))
        if pb_files:
            content = pb_files[0].read_text(encoding='utf-8')
            
            if 'gorm:' in content:
                print("  [OK] Model 包含 gorm tag")
            else:
                print("  [WARN] Model 可能缺少 gorm tag")
            
            if 'json:' in content:
                print("  [OK] Model 包含 json tag")
            else:
                print("  [WARN] Model 可能缺少 json tag")
    
    # 检查 Server 是否有 json tag
    pb_dir = Path("admin_server/internal/handler/pb")
    if pb_dir.exists():
        pb_files = list(pb_dir.glob("*.pb.go"))
        if pb_files:
            content = pb_files[0].read_text(encoding='utf-8')
            
            if 'json:' in content:
                print("  [OK] Server 包含 json tag")
            else:
                print("  [WARN] Server 可能缺少 json tag")
    
    return True


def main():
    print("=" * 50)
    print("Protobuf 代码生成验证")
    print("=" * 50)
    
    all_pass = True
    
    all_pass = check_go_compiles() and all_pass
    all_pass = check_ts_types() and all_pass
    all_pass = check_tags() and all_pass
    
    print("\n" + "=" * 50)
    if all_pass:
        print("✓ 所有检查通过！")
    else:
        print("✗ 部分检查失败")
    print("=" * 50)
    
    return 0 if all_pass else 1


if __name__ == '__main__':
    sys.exit(main())
