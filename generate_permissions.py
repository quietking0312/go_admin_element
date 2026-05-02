#!/usr/bin/env python3
"""
权限常量生成脚本

根据 permissions.json 生成前后端权限常量代码：
  - admin_server/internal/define/permissions.go
  - admin_cli/src/constants/permissions.ts

用法:
  python generate_permissions.py
  # 或
  make permissions
"""

import json
import os
import sys
from pathlib import Path

# 项目根目录
ROOT = Path(__file__).parent.resolve()

# 输出路径
GO_OUTPUT = ROOT / "admin_server" / "internal" / "define" / "permissions.go"
TS_OUTPUT = ROOT / "admin_cli" / "src" / "constants" / "permissions.ts"
JSON_SOURCE = ROOT / "permissions.json"


def load_permissions():
    """读取 JSON 源文件"""
    if not JSON_SOURCE.exists():
        print(f"[Error] 源文件不存在: {JSON_SOURCE}")
        sys.exit(1)

    with open(JSON_SOURCE, "r", encoding="utf-8") as f:
        data = json.load(f)

    return data.get("groups", []), data.get("special", [])


def generate_go(groups, specials):
    """生成 Go 常量文件"""
    lines = [
        "package define",
        "",
        "// ==================== 权限标识常量 ====================",
        "// 权限格式: 模块:操作",
        "// 示例: user:list, user:create, role:delete",
        "//",
        "// ⚠️ 本文件由 generate_permissions.py 自动生成，请勿手动修改！",
        "//    如需修改权限定义，请编辑 permissions.json 后运行 `make permissions`",
        "// ============================================================",
        "",
    ]

    all_perms = []
    group_vars = []
    protected = []

    for group in groups:
        label = group.get("label", group["name"])
        lines.append(f"// {label}权限")
        lines.append("const (")

        group_perm_names = []
        for perm in group.get("permission", []):
            key = perm["key"]
            value = perm["value"]
            comment = perm.get("comment", "")
            lines.append(f"\t// {key} {comment}")
            lines.append(f"\t{key} = \"{value}\"")
            all_perms.append(key)
            group_perm_names.append(key)
            if perm.get("protected"):
                protected.append(key)

        lines.append(")")
        lines.append("")

        var_name = f"{group['name'].capitalize()}Permissions"
        group_vars.append((var_name, label, group_perm_names))

    # 特殊权限
    if specials:
        lines.append("// 系统管理权限（超级管理员）")
        lines.append("const (")
        for perm in specials:
            key = perm["key"]
            value = perm["value"]
            comment = perm.get("comment", "")
            lines.append(f"\t// {key} {comment}")
            lines.append(f"\t{key} = \"{value}\"")
            all_perms.append(key)
            if perm.get("protected"):
                protected.append(key)
        lines.append(")")
        lines.append("")

    # 受保护权限列表
    lines.append("// ==================== 受保护的权限 ====================")
    lines.append("// 这些权限不能通过前端分配，只能通过数据库直接配置")
    lines.append("")
    lines.append("// ProtectedPermissions 受保护权限列表")
    lines.append("var ProtectedPermissions = []string{")
    for p in protected:
        lines.append(f"\t{p},")
    lines.append("}")
    lines.append("")

    # IsProtectedPermission
    lines.append("// IsProtectedPermission 检查权限是否受保护")
    lines.append("func IsProtectedPermission(permission string) bool {")
    lines.append("\tfor _, p := range ProtectedPermissions {")
    lines.append("\t\tif p == permission {")
    lines.append("\t\t\treturn true")
    lines.append("\t\t}")
    lines.append("\t}")
    lines.append("\treturn false")
    lines.append("}")
    lines.append("")

    # 权限分组变量
    lines.append("// ==================== 权限分组 ====================")
    lines.append("")
    for var_name, label, perm_names in group_vars:
        lines.append(f"// {var_name} {label}相关权限")
        lines.append(f"var {var_name} = []string{{")
        for p in perm_names:
            lines.append(f"\t{p},")
        lines.append("}")
        lines.append("")

    # AllPermissions
    lines.append("// AllPermissions 所有权限列表")
    lines.append("var AllPermissions = []string{")
    for p in all_perms:
        lines.append(f"\t{p},")
    lines.append("}")
    lines.append("")

    return "\n".join(lines)


def generate_ts(groups, specials):
    """生成 TypeScript 常量文件"""
    lines = [
        "// ==================== 权限标识常量 ====================",
        "// 权限格式: 模块:操作",
        "// 示例: user:list, user:create, role:delete",
        "//",
        "// ⚠️ 本文件由 generate_permissions.py 自动生成，请勿手动修改！",
        "//    如需修改权限定义，请编辑 permissions.json 后运行 `make permissions`",
        "// ============================================================",
        "",
    ]

    all_perms = []
    protected = []

    for group in groups:
        label = group.get("label", group["name"])
        lines.append(f"// {label}权限")
        for perm in group.get("permission", []):
            key = perm["key"]
            value = perm["value"]
            comment = perm.get("comment", "")
            lines.append(f"export const {key} = '{value}'  // {comment}")
            all_perms.append(key)
            if perm.get("protected"):
                protected.append(key)
        lines.append("")

    if specials:
        lines.append("// 系统管理权限（超级管理员）")
        for perm in specials:
            key = perm["key"]
            value = perm["value"]
            comment = perm.get("comment", "")
            lines.append(f"export const {key} = '{value}'  // {comment}")
            all_perms.append(key)
            if perm.get("protected"):
                protected.append(key)
        lines.append("")

    # 受保护权限列表
    lines.append("// 受保护权限列表（前端分配角色时禁止取消勾选）")
    lines.append("export const ProtectedPermissions = [")
    for p in protected:
        lines.append(f"  {p},")
    lines.append("]")
    lines.append("")

    # 辅助函数
    lines.append("// 检查权限是否受保护")
    lines.append("export function isProtectedPermission(permission: string): boolean {")
    lines.append("  return ProtectedPermissions.includes(permission)")
    lines.append("}")
    lines.append("")

    # 所有权限列表
    lines.append("// 所有权限列表")
    lines.append("export const AllPermissions = [")
    for p in all_perms:
        lines.append(f"  {p},")
    lines.append("]")
    lines.append("")

    return "\n".join(lines)


def main():
    print("[Permissions] 读取权限定义...")
    groups, specials = load_permissions()

    print(f"[Permissions] 发现 {len(groups)} 个权限组, {len(specials)} 个特殊权限")

    # 生成 Go 文件
    go_content = generate_go(groups, specials)
    GO_OUTPUT.write_text(go_content, encoding="utf-8")
    print(f"[Permissions] 已生成: {GO_OUTPUT}")

    # 生成 TS 文件
    ts_content = generate_ts(groups, specials)
    TS_OUTPUT.write_text(ts_content, encoding="utf-8")
    print(f"[Permissions] 已生成: {TS_OUTPUT}")

    print("[Permissions] 生成完成!")


if __name__ == "__main__":
    main()
