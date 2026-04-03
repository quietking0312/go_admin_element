#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
读取 Go 后端代码，解析 Gin 路由、Handler、Service 结构体，自动生成 Markdown API 文档。

用法:
    python gen_api_doc.py -i admin_server -o API.md
"""

import argparse
import os
import re
from collections import defaultdict
from typing import Dict, List, Optional


class StructField:
    def __init__(self, name: str, go_type: str, json_tag: str = "", binding: str = "", comment: str = ""):
        self.name = name
        self.go_type = go_type
        self.json_tag = json_tag
        self.binding = binding
        self.comment = comment

    def display_name(self) -> str:
        return self.json_tag if self.json_tag else self.name

    def display_type(self) -> str:
        t = self.go_type
        if t.startswith("*"):
            t = t[1:] + " (可选)"
        return t


class StructDef:
    def __init__(self, name: str, package: str = "", comment: str = ""):
        self.name = name
        self.package = package
        self.comment = comment
        self.fields: List[StructField] = []


class APIEndpoint:
    def __init__(self):
        self.method: str = "GET"
        self.path: str = ""
        self.summary: str = ""
        self.description: str = ""
        self.auth: bool = False
        self.request_body: Optional[StructDef] = None
        self.request_body_type: str = ""
        self.query_params: List[StructField] = []
        self.path_params: List[StructField] = []
        self.response_example: str = ""
        self.handler_file: str = ""
        self.handler_type: str = ""
        self.handler_func: str = ""


def collect_go_files(base_dir: str) -> List[str]:
    files = []
    for root, dirs, filenames in os.walk(base_dir):
        dirs[:] = [d for d in dirs if d not in ("vendor", "node_modules", ".git")]
        for f in filenames:
            if f.endswith(".go") and not f.endswith("_test.go"):
                files.append(os.path.join(root, f))
    return files


def parse_structs(content: str) -> Dict[str, StructDef]:
    structs = {}
    pattern = re.compile(
        r'(?P<comment>(?://[^\n]*\n\s*)*)?'
        r'type\s+(?P<name>[A-Za-z_][A-Za-z0-9_]*)\s+struct\s*\{'
        r'(?P<body>.*?)\n\s*\}',
        re.DOTALL,
    )

    for m in pattern.finditer(content):
        name = m.group("name")
        comment = " ".join(line.strip().lstrip("/").strip() for line in (m.group("comment") or "").split("\n") if line.strip())
        struct_def = StructDef(name, comment=comment)
        body = m.group("body")

        field_pattern = re.compile(
            r'(?P<comment>(?:\s*//[^\n]*\n)*)?'
            r'\s*(?P<name>[A-Za-z_][A-Za-z0-9_]*)\s+'
            r'(?P<type>[^`\s]+(?:\s*\[\s*\]\s*[^`\s]+)?)'
            r'(?:\s*`(?P<tags>[^`]*)`)?'
        )
        for fm in field_pattern.finditer(body):
            field_comment = " ".join(
                line.strip().lstrip("/").strip()
                for line in (fm.group("comment") or "").split("\n")
                if line.strip()
            )
            field_name = fm.group("name")
            field_type = fm.group("type")
            tags = fm.group("tags") or ""

            json_tag = ""
            binding = ""
            for part in tags.split("`"):
                for seg in part.split():
                    if seg.startswith('json:"'):
                        json_tag = seg[6:-1].split(",")[0]
                    if seg.startswith('binding:"'):
                        binding = seg[9:-1]
                    if seg.startswith('validate:"'):
                        binding = seg[10:-1]

            struct_def.fields.append(StructField(
                field_name, field_type, json_tag, binding, field_comment
            ))

        structs[name] = struct_def

    return structs


def parse_anonymous_struct(content: str, start_pos: int) -> Optional[StructDef]:
    m = re.search(r'struct\s*\{', content[start_pos:])
    if not m:
        return None

    brace_start = start_pos + m.end()
    brace_count = 1
    i = brace_start
    while i < len(content) and brace_count > 0:
        if content[i] == '{':
            brace_count += 1
        elif content[i] == '}':
            brace_count -= 1
        i += 1

    body = content[brace_start:i-1]
    struct_def = StructDef(name="(匿名结构体)")

    field_pattern = re.compile(
        r'(?P<comment>(?:\s*//[^\n]*\n)*)?'
        r'\s*(?P<name>[A-Za-z_][A-Za-z0-9_]*)\s+'
        r'(?P<type>[^`\s]+(?:\s*\[\s*\]\s*[^`\s]+)?)'
        r'(?:\s*`(?P<tags>[^`]*)`)?'
    )
    for fm in field_pattern.finditer(body):
        field_comment = " ".join(
            line.strip().lstrip("/").strip()
            for line in (fm.group("comment") or "").split("\n")
            if line.strip()
        )
        field_name = fm.group("name")
        field_type = fm.group("type")
        tags = fm.group("tags") or ""

        json_tag = ""
        binding = ""
        for seg in tags.split():
            if seg.startswith('json:"'):
                json_tag = seg[6:-1].split(",")[0]
            if seg.startswith('binding:"'):
                binding = seg[9:-1]

        struct_def.fields.append(StructField(
            field_name, field_type, json_tag, binding, field_comment
        ))

    return struct_def if struct_def.fields else None


def build_routes(router_content: str) -> List[APIEndpoint]:
    endpoints = []

    # Step 1: Parse RegisterV1Routes to build variable -> prefix/auth map
    # and find helper function calls
    func_match = re.search(
        r'func\s+RegisterV1Routes\s*\(\s*r\s*\*gin\.Engine\s*\)\s*\{',
        router_content,
    )
    if not func_match:
        return endpoints

    start_idx = func_match.end() - 1
    brace_count = 0
    i = start_idx
    while i < len(router_content):
        if router_content[i] == '{':
            brace_count += 1
            if brace_count == 1:
                start_idx = i + 1
        elif router_content[i] == '}':
            brace_count -= 1
            if brace_count == 0:
                end_idx = i
                break
        i += 1

    body = router_content[start_idx:end_idx]
    lines = body.split('\n')

    var_map = {}
    stack = []
    local_brace_count = 0
    helper_calls = []
    pending_push = None  # (prefix, auth, level)

    for line in lines:
        stripped = line.strip()
        if not stripped or stripped.startswith('//'):
            continue

        open_braces = stripped.count('{')
        close_braces = stripped.count('}')

        # 如果有待处理的 group 块开始，先推入栈
        if open_braces > 0 and pending_push:
            stack.append(pending_push)
            pending_push = None

        group_match = re.search(r'([A-Za-z0-9_]+)\s*:=\s*(\w+)\.Group\("([^"]*)"\)', stripped)
        if group_match:
            var_name = group_match.group(1)
            prefix = (stack[-1][0] if stack else "") + group_match.group(3)
            auth = stack[-1][1] if stack else False
            var_map[var_name] = (prefix, auth)
            if open_braces > 0:
                stack.append((prefix, auth, local_brace_count))
            else:
                pending_push = (prefix, auth, local_brace_count)

        use_match = re.search(r'([A-Za-z0-9_]+)\.Use\s*\(\s*middleware\.JWTAuth\s*\(\s*\)\s*\)', stripped)
        if use_match:
            var_name = use_match.group(1)
            if var_name in var_map:
                prefix = var_map[var_name][0]
                var_map[var_name] = (prefix, True)
                for idx, s in enumerate(stack):
                    if s[0] == prefix:
                        stack[idx] = (s[0], True, s[2])

        # 检测 helper 调用
        helper_m = re.search(r'([A-Za-z_][A-Za-z0-9_]*)\s*\(\s*([A-Za-z_][A-Za-z0-9_]*)\s*,', stripped)
        if helper_m:
            helper_name = helper_m.group(1)
            var_name = helper_m.group(2)
            if var_name in var_map:
                prefix, auth = var_map[var_name]
                helper_calls.append((helper_name, prefix, auth))

        for method in ["GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"]:
            route_match = re.search(
                rf'([A-Za-z0-9_]+)\.({method})\s*\(\s*"([^"]*)"\s*,\s*([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s*\)',
                stripped,
            )
            if route_match:
                var_name = route_match.group(1)
                prefix = var_map.get(var_name, ("", False))[0]
                auth = var_map.get(var_name, ("", False))[1]
                path = prefix + route_match.group(3)
                ep = APIEndpoint()
                ep.method = method
                ep.path = path
                ep.auth = auth
                handler_var = route_match.group(4)
                ep.handler_type = handler_var[0].upper() + handler_var[1:] if handler_var else ""
                ep.handler_func = route_match.group(5)
                endpoints.append(ep)
                break

        local_brace_count += open_braces
        local_brace_count -= close_braces
        while stack and local_brace_count <= stack[-1][2]:
            stack.pop()

    # Step 2: Parse helper functions in the router file
    # Find all func registerXXXRoutes(r *gin.RouterGroup, ...)
    helper_pattern = re.compile(
        r'func\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(\s*r\s+\*gin\.RouterGroup',
    )
    for hm in helper_pattern.finditer(router_content):
        helper_name = hm.group(1)
        # Find the body of this helper function
        h_start = router_content.find('{', hm.end())
        if h_start == -1:
            continue
        h_brace = 0
        j = h_start
        while j < len(router_content):
            if router_content[j] == '{':
                h_brace += 1
            elif router_content[j] == '}':
                h_brace -= 1
                if h_brace == 0:
                    break
            j += 1
        helper_body = router_content[h_start + 1:j]

        # Determine prefixes for this helper call
        applicable_prefixes = [(p, a) for name, p, a in helper_calls if name == helper_name]
        if not applicable_prefixes:
            applicable_prefixes = [("", False)]

        # Parse routes in helper body
        # Remove nested groups from helper_body for direct route matching
        def parse_helper_block(block: str, rel_prefix: str, auth: bool):
            res = []
            lines = block.split('\n')
            var_map = {}
            stack = []
            local_brace_count = 0
            pending_push = None

            for line in lines:
                stripped = line.strip()
                if not stripped or stripped.startswith('//'):
                    continue

                open_braces = stripped.count('{')
                close_braces = stripped.count('}')

                if open_braces > 0 and pending_push:
                    stack.append(pending_push)
                    pending_push = None

                group_match = re.search(r'([A-Za-z0-9_]+)\s*:=\s*r\.Group\("([^"]*)"\)', stripped)
                if group_match:
                    var_name = group_match.group(1)
                    grp_prefix = group_match.group(2)
                    full_prefix = (stack[-1][0] if stack else rel_prefix) + grp_prefix
                    grp_auth = stack[-1][1] if stack else auth
                    var_map[var_name] = (full_prefix, grp_auth)
                    if open_braces > 0:
                        stack.append((full_prefix, grp_auth, local_brace_count))
                    else:
                        pending_push = (full_prefix, grp_auth, local_brace_count)

                for method in ["GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"]:
                    route_match = re.search(
                        rf'([A-Za-z0-9_]+)\.({method})\s*\(\s*"([^"]*)"\s*,\s*([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s*\)',
                        stripped,
                    )
                    if route_match:
                        var_name = route_match.group(1)
                        p, a = var_map.get(var_name, (rel_prefix, auth))
                        path = p + route_match.group(3)
                        for base_prefix, base_auth in applicable_prefixes:
                            ep = APIEndpoint()
                            ep.method = method
                            ep.path = base_prefix + path
                            ep.auth = base_auth or a
                            ep.handler_type = route_match.group(4)
                            ep.handler_func = route_match.group(5)
                            res.append(ep)
                        break

                local_brace_count += open_braces
                local_brace_count -= close_braces
                while stack and local_brace_count <= stack[-1][2]:
                    stack.pop()

            return res

        helper_to_type = {
            "registerUserRoutes": "UserHandler",
            "registerRoleRoutes": "RoleHandler",
            "registerMenuRoutes": "MenuHandler",
        }
        inferred_type = helper_to_type.get(helper_name, "")

        # Patch handler_type for helper routes
        helper_endpoints = parse_helper_block(helper_body, "", False)
        for ep in helper_endpoints:
            ep.handler_type = inferred_type
        endpoints.extend(helper_endpoints)

    return endpoints


def parse_handler_file(filepath: str, all_structs: Dict[str, StructDef]) -> Dict[str, dict]:
    with open(filepath, "r", encoding="utf-8") as f:
        content = f.read()

    handlers = {}

    pattern = re.compile(
        r'(?P<comment>(?://[^\n]*\n\s*)*)'
        r'func\s+\(\s*h\s+\*(?P<handler_type>[A-Za-z_][A-Za-z0-9_]*)\s*\)\s+'
        r'(?P<name>[A-Za-z_][A-Za-z0-9_]*)\s*\(\s*c\s+\*gin\.Context\s*\)\s*\{',
    )

    for m in pattern.finditer(content):
        handler_type = m.group("handler_type")
        func_name = m.group("name")
        key = f"{handler_type}.{func_name}"
        comment_lines = [
            line.strip().lstrip("/").strip()
            for line in m.group("comment").split("\n")
            if line.strip()
        ]
        summary = comment_lines[0] if comment_lines else ""
        description = "\n".join(comment_lines[1:]) if len(comment_lines) > 1 else ""

        start = m.end() - 1
        brace_count = 0
        i = start
        while i < len(content):
            if content[i] == '{':
                brace_count += 1
            elif content[i] == '}':
                brace_count -= 1
                if brace_count == 0:
                    break
            i += 1

        body = content[start + 1:i]

        info = {
            "summary": summary,
            "description": description,
            "request_body": None,
            "request_body_type": "",
            "query_params": [],
            "path_params": [],
            "response_example": "",
        }

        bind_m = re.search(r'c\.ShouldBindJSON\s*\(&\s*(?:var\s+)?(\w+)\s*\)', body)
        if bind_m:
            req_name = bind_m.group(1)
            type_m = re.search(
                r'var\s+' + req_name + r'\s+([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)?)',
                body,
            )
            if type_m:
                req_type = type_m.group(1)
                info["request_body_type"] = req_type
                if "." in req_type:
                    pkg, name = req_type.rsplit(".", 1)
                    if name in all_structs:
                        info["request_body"] = all_structs[name]
                else:
                    if req_type in all_structs:
                        info["request_body"] = all_structs[req_type]
        else:
            anon_m = re.search(r'var\s+req\s+struct\s*\{', body)
            if anon_m:
                abs_pos = start + 1 + anon_m.start()
                anon_struct = parse_anonymous_struct(content, abs_pos)
                if anon_struct:
                    info["request_body"] = anon_struct
                    info["request_body_type"] = "匿名结构体"

        for qm in re.finditer(r'c\.Query\("([^"]+)"\)', body):
            info["query_params"].append(StructField(qm.group(1), "string"))
        for qm in re.finditer(r'c\.DefaultQuery\("([^"]+)"\s*,\s*"([^"]+)"\)', body):
            info["query_params"].append(StructField(qm.group(1), "string", comment=f"默认值: {qm.group(2)}"))

        for pm in re.finditer(r'c\.Param\("([^"]+)"\)', body):
            info["path_params"].append(StructField(pm.group(1), "string"))

        # 优先提取成功响应 (http.StatusOK / 200)，尝试找 code: 0 的
        success_body = None
        for m in re.finditer(
            r'c\.JSON\s*\(\s*(?:http\.StatusOK|200)\s*,\s*gin\.H\s*\{(.*?)\n\s*\}\s*\)',
            body,
            re.DOTALL,
        ):
            content = m.group(1)
            if '"code"' in content and re.search(r'"code"\s*:\s*0', content):
                success_body = content.strip()
                break
            if success_body is None:
                success_body = content.strip()

        if success_body:
            info["response_example"] = success_body
        else:
            json_m = re.search(
                r'c\.JSON\s*\(\s*[^,]+\s*,\s*gin\.H\s*\{(.*?)\n\s*\}\s*\)',
                body,
                re.DOTALL,
            )
            if json_m:
                info["response_example"] = json_m.group(1).strip()

        handlers[key] = info

    return handlers


def generate_markdown(endpoints: List[APIEndpoint], output: str):
    lines = []
    lines.append("# API 文档\n")
    lines.append("> 本文档由 `gen_api_doc.py` 自动生成\n")

    groups = defaultdict(list)
    for ep in endpoints:
        parts = [p for p in ep.path.rstrip("/").split("/") if p and not p.startswith(":")]
        # 跳过 api, v1 等版本前缀，取第一个有意义的资源名
        idx = 0
        while idx < len(parts) and parts[idx] in ("api", "v1", "v2", "v3"):
            idx += 1
        prefix = parts[idx] if idx < len(parts) else "其他"
        groups[prefix].append(ep)

    for prefix in sorted(groups.keys()):
        lines.append(f"\n## {prefix.upper()}\n")
        for ep in sorted(groups[prefix], key=lambda x: x.path):
            auth_badge = "🔒" if ep.auth else "🌐"
            lines.append(f"\n### {auth_badge} `{ep.method}` {ep.path}\n")
            if ep.summary:
                lines.append(f"**描述**: {ep.summary}\n")
            if ep.description:
                lines.append(f"{ep.description}\n")

            if ep.path_params:
                lines.append("**Path 参数**:\n")
                lines.append("| 参数名 | 类型 | 说明 |")
                lines.append("|--------|------|------|")
                for p in ep.path_params:
                    lines.append(f"| {p.display_name()} | {p.display_type()} | {p.comment or '-'} |")
                lines.append("")

            if ep.query_params:
                lines.append("**Query 参数**:\n")
                lines.append("| 参数名 | 类型 | 说明 |")
                lines.append("|--------|------|------|")
                for p in ep.query_params:
                    lines.append(f"| {p.display_name()} | {p.display_type()} | {p.comment or '-'} |")
                lines.append("")

            if ep.request_body:
                lines.append(f"**请求体** (`{ep.request_body_type}`):\n")
                lines.append("| 字段名 | 类型 | 必填 | 说明 |")
                lines.append("|--------|------|------|------|")
                for f in ep.request_body.fields:
                    required = "是" if "required" in f.binding else "否"
                    comment = f.comment
                    if f.binding and f.binding != "required":
                        comment += f" 约束: {f.binding}"
                    lines.append(f"| {f.display_name()} | {f.display_type()} | {required} | {comment or '-'} |")
                lines.append("")

            if ep.response_example:
                lines.append("**响应示例**:\n")
                lines.append("```go")
                lines.append("gin.H{")
                for l in ep.response_example.split("\n"):
                    lines.append(l)
                lines.append("}")
                lines.append("```\n")

    with open(output, "w", encoding="utf-8") as f:
        f.write("\n".join(lines))

    print(f"API 文档已生成: {output}，共 {len(endpoints)} 个接口")


def main():
    parser = argparse.ArgumentParser(description="从 Go 后端代码自动生成 API 文档")
    parser.add_argument("-i", "--input", default="admin_server", help="后端代码目录，默认 admin_server")
    parser.add_argument("-o", "--output", default="API.md", help="输出文档路径，默认 API.md")
    args = parser.parse_args()

    base_dir = args.input
    go_files = collect_go_files(base_dir)

    all_structs: Dict[str, StructDef] = {}
    for fp in go_files:
        with open(fp, "r", encoding="utf-8") as f:
            content = f.read()
        structs = parse_structs(content)
        all_structs.update(structs)

    router_path = os.path.join(base_dir, "internal", "router", "http_v1.go")
    if not os.path.exists(router_path):
        print(f"未找到路由文件: {router_path}")
        return

    with open(router_path, "r", encoding="utf-8") as f:
        router_content = f.read()
    endpoints = build_routes(router_content)

    handler_dir = os.path.join(base_dir, "internal", "handler")
    handler_infos: Dict[str, dict] = {}
    for fp in go_files:
        if fp.startswith(handler_dir):
            infos = parse_handler_file(fp, all_structs)
            handler_infos.update(infos)

    for ep in endpoints:
        key = f"{ep.handler_type}.{ep.handler_func}"
        # 尝试精确匹配，如 UserHandler.Create
        if key in handler_infos:
            info = handler_infos[key]
        elif ep.handler_func in handler_infos:
            info = handler_infos[ep.handler_func]
        else:
            continue
        ep.summary = info["summary"]
        ep.description = info["description"]
        ep.request_body = info["request_body"]
        ep.request_body_type = info["request_body_type"]
        ep.query_params = info["query_params"]
        ep.path_params = info["path_params"]
        ep.response_example = info["response_example"]

    generate_markdown(endpoints, args.output)


if __name__ == "__main__":
    main()
