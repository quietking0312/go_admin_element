#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
为 Go 结构体字段批量添加/更新 tag，支持自定义大小写转换。
特别适用于为 protobuf 生成的 Go 代码补充 json/gorm/mapstructure 等 tag。

用法示例:
    # 为当前目录下所有 .go 文件添加 json tag，使用 camelCase
    python add_tags.py -d . -t json -c camel

    # 为单个文件添加 json 和 gorm tag，使用 snake_case，并直接写入文件
    python add_tags.py -f user.pb.go -t json -t gorm -c snake -w

    # 仅处理包含指定后缀的文件，使用 PascalCase
    python add_tags.py -d . --glob "*pb.go" -t json -t bson -c pascal -w

    # 自定义 tag 映射（使用固定值或模板）
    python add_tags.py -f user.pb.go -t "gorm:column:{snake}" -t "json:{camel}" -w
"""

import argparse
import glob as glob_module
import os
import re
import sys
from typing import List, Optional


# 需要忽略的 protobuf 内部字段名/模式
PROTOBUF_INTERNAL_PATTERNS = (
    'XXX_',              # 旧版 protobuf 内部字段前缀
    'unknownFields',     # 新版 protoimpl.UnknownFields
    'sizeCache',         # 新版 protoimpl.SizeCache
)


# ============ 大小写转换工具 ============

def to_snake(name: str) -> str:
    """将字段名转换为 snake_case"""
    # 处理连续大写，如 HTTPRequest -> http_request
    s1 = re.sub('(.)([A-Z][a-z]+)', r'\1_\2', name)
    s2 = re.sub('([a-z0-9])([A-Z])', r'\1_\2', s1)
    return s2.lower()


def to_kebab(name: str) -> str:
    """将字段名转换为 kebab-case"""
    return to_snake(name).replace('_', '-')


def to_camel(name: str) -> str:
    """将字段名转换为 camelCase（首字母小写）"""
    parts = to_snake(name).split('_')
    return parts[0] + ''.join(word.capitalize() for word in parts[1:])


def to_pascal(name: str) -> str:
    """将字段名转换为 PascalCase（首字母大写）"""
    parts = to_snake(name).split('_')
    return ''.join(word.capitalize() for word in parts)


def to_upper_snake(name: str) -> str:
    """将字段名转换为 SCREAMING_SNAKE_CASE"""
    return to_snake(name).upper()


def convert_name(name: str, case_style: str) -> str:
    """根据指定风格转换字段名"""
    style = case_style.lower()
    if style in ('snake', 'snake_case'):
        return to_snake(name)
    if style in ('camel', 'camelcase', 'camel_case'):
        return to_camel(name)
    if style in ('pascal', 'pascalcase', 'pascal_case'):
        return to_pascal(name)
    if style in ('kebab', 'kebab-case', 'kebabcase'):
        return to_kebab(name)
    if style in ('upper', 'upper_snake', 'screaming_snake'):
        return to_upper_snake(name)
    if style in ('orig', 'original', 'none'):
        return name
    raise ValueError(f"未知的大小写风格: {case_style}")


# ============ Go 结构体解析与 Tag 操作 ============

# 匹配结构体字段的正则（简化版，能覆盖大多数场景）
# 示例: UserName string `protobuf:"..." json:"user_name,omitempty"`
FIELD_PATTERN = re.compile(
    r'^(\s*)'                           # 1: 缩进
    r'([A-Za-z_][A-Za-z0-9_]*)'         # 2: 字段名
    r'\s+'
    r'([^`\s]+(?:\s*\[\s*\]\s*[^`\s]+)?)'  # 3: 类型（支持 []byte 等）
    r'(?:\s*`([^`]*)`)?'                # 4: 现有 tag（可选）
    r'(\s*(?://.*)?)$'                  # 5: 行尾注释
)


def parse_tags(tag_str: Optional[str]) -> dict:
    """解析 Go 的 struct tag 字符串为字典，如: json:"name,omitempty" -> {'json': 'name,omitempty'}"""
    tags = {}
    if not tag_str:
        return tags
    # 使用正则提取 key:"value" 形式的 tag
    for m in re.finditer(r'([a-zA-Z0-9_\-]+):"([^"]*)"', tag_str):
        tags[m.group(1)] = m.group(2)
    return tags


def build_tag_string(tags: dict, order: Optional[List[str]] = None) -> str:
    """将 tag 字典重建为 `key:"value"` 字符串，保持指定顺序"""
    if not tags:
        return ''
    parts = []
    seen = set()

    # 先输出指定顺序的 tag
    if order:
        for key in order:
            if key in tags:
                parts.append(f'{key}:"{tags[key]}"')
                seen.add(key)

    # 再输出剩余的 tag
    for key, val in tags.items():
        if key not in seen:
            parts.append(f'{key}:"{val}"')

    return '`' + ' '.join(parts) + '`'


def _is_protobuf_internal_field(field_name: str, existing_tags: Optional[str]) -> bool:
    """判断是否为 protobuf 生成的内部字段"""
    if field_name.startswith(PROTOBUF_INTERNAL_PATTERNS):
        return True
    # 新版 protobuf 的 state 字段会带有 protogen tag
    if existing_tags and 'protogen:' in existing_tags:
        return True
    return False


def process_struct_lines(lines: List[str], tag_configs: List[str], default_case: str) -> List[str]:
    """
    处理结构体字段行，添加/更新 tag。

    tag_configs 格式:
        - "json"          -> 添加 json tag，使用 default_case
        - "json:camel"    -> 添加 json tag，使用 camelCase
        - "gorm:column:{snake}" -> 添加 gorm tag，值为 column:xxx（xxx 使用 snake_case）
    """
    new_lines = []
    in_struct = False
    struct_indent = ''

    for line in lines:
        stripped = line.strip()

        # 检测结构体开始
        if re.match(r'^type\s+\w+\s+struct\s*\{', stripped):
            in_struct = True
            struct_indent = ''
            new_lines.append(line)
            continue

        # 检测结构体结束
        if in_struct and stripped == '}':
            in_struct = False
            new_lines.append(line)
            continue

        if not in_struct:
            new_lines.append(line)
            continue

        # 尝试匹配字段
        m = FIELD_PATTERN.match(line)
        if not m:
            new_lines.append(line)
            continue

        indent, field_name, field_type, existing_tags, tail = m.groups()

        # 跳过 protobuf 生成的内部字段
        if _is_protobuf_internal_field(field_name, existing_tags):
            new_lines.append(line)
            continue
        tags = parse_tags(existing_tags)
        tag_order = list(tags.keys())

        for config in tag_configs:
            tag_key, tag_template, tag_case = _parse_tag_config(config, default_case)
            converted = convert_name(field_name, tag_case)

            if tag_template:
                # 模板中支持 {camel} {snake} {pascal} {kebab} {upper} {orig}
                tag_value = _apply_template(tag_template, field_name)
            else:
                tag_value = converted

            # 如果 tag 已存在且用户没强制覆盖，则跳过
            if tag_key in tags:
                continue

            tags[tag_key] = tag_value
            if tag_key not in tag_order:
                tag_order.append(tag_key)

        new_tag_str = build_tag_string(tags, tag_order)
        # 重建行，确保以换行符结尾（保留原始行的换行符）
        new_line = f"{indent}{field_name} {field_type}{' ' + new_tag_str if new_tag_str else ''}{tail}"
        if not new_line.endswith('\n'):
            new_line += '\n'
        new_lines.append(new_line)

    return new_lines


def _parse_tag_config(config: str, default_case: str):
    """
    解析单个 tag 配置。
    返回: (tag_key, template_or_none, case_style)
    """
    case = default_case
    template = None
    tag_key = config

    # 检查是否包含大小写覆盖，如 "json:camel"
    if ':' in config:
        parts = config.split(':', 1)
        tag_key = parts[0]
        rest = parts[1]
        # 如果 rest 是已知的大小写风格，则只用于转换单个 tag key 的值
        try:
            convert_name("Test", rest)
            case = rest
        except ValueError:
            # 否则认为是模板
            template = rest

    return tag_key, template, case


def _apply_template(template: str, field_name: str) -> str:
    """在模板中替换各种大小写占位符"""
    return (template
            .replace('{snake}', to_snake(field_name))
            .replace('{camel}', to_camel(field_name))
            .replace('{pascal}', to_pascal(field_name))
            .replace('{kebab}', to_kebab(field_name))
            .replace('{upper}', to_upper_snake(field_name))
            .replace('{orig}', field_name))


# ============ 文件处理 ============

def process_file(filepath: str, tag_configs: List[str], default_case: str, write: bool) -> bool:
    """处理单个文件，返回是否发生了修改"""
    with open(filepath, 'r', encoding='utf-8') as f:
        original_lines = f.readlines()

    # 保持换行符一致
    new_lines = process_struct_lines(original_lines, tag_configs, default_case)

    original_text = ''.join(original_lines)
    new_text = ''.join(new_lines)

    if original_text == new_text:
        print(f"[SKIP] {filepath} (无需修改)")
        return False

    if write:
        with open(filepath, 'w', encoding='utf-8') as f:
            f.write(new_text)
        print(f"[WRITE] {filepath}")
    else:
        print(f"[DRY-RUN] {filepath} (将发生以下变更):")
        # 简单 diff 输出
        for i, (old, new) in enumerate(zip(original_lines, new_lines), 1):
            if old != new:
                print(f"  行 {i}:")
                print(f"    - {old.rstrip()}")
                print(f"    + {new.rstrip()}")
    return True


def main():
    parser = argparse.ArgumentParser(
        description='为 Go 结构体批量添加 tag，支持自定义大小写转换。',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
大小写风格 (-c / --case):
  snake     snake_case
  camel     camelCase
  pascal    PascalCase
  kebab     kebab-case
  upper     SCREAMING_SNAKE_CASE
  orig      保持原字段名不变

tag 配置 (-t / --tag) 示例:
  json                -> 添加 json tag，使用默认大小写
  json:camel          -> 添加 json tag，强制 camelCase
  gorm:column:{snake} -> 添加 gorm tag，值为 "column:xxx"（xxx 为 snake_case）
  mapstructure:{snake}-> 添加 mapstructure tag，值为 snake_case
"""
    )
    parser.add_argument('-f', '--file', help='单个 Go 文件路径')
    parser.add_argument('-d', '--dir', help='要扫描的目录')
    parser.add_argument('--glob', default='*.go', help='文件匹配模式，默认 *.go')
    parser.add_argument('-t', '--tag', action='append', required=True,
                        help='要添加的 tag，可多次使用。格式: key 或 key:case 或 key:template')
    parser.add_argument('-c', '--case', default='snake',
                        help='默认大小写转换风格，默认 snake')
    parser.add_argument('-w', '--write', action='store_true',
                        help='直接写入文件（否则仅打印变更预览）')
    parser.add_argument('--ignore-protobuf', action='store_true', default=True,
                        help='忽略 protobuf 生成的内部字段（默认开启）')

    args = parser.parse_args()

    files = []
    if args.file:
        files.append(args.file)
    elif args.dir:
        pattern = os.path.join(args.dir, '**', args.glob)
        files = glob_module.glob(pattern, recursive=True)
        if not files:
            print(f"未在 {args.dir} 下找到匹配 {args.glob} 的文件")
            sys.exit(0)
    else:
        parser.error('必须指定 -f/--file 或 -d/--dir 之一')

    modified_count = 0
    for fp in files:
        if not fp.endswith('.go'):
            continue
        if process_file(fp, args.tag, args.case, args.write):
            modified_count += 1

    print(f"\n处理完成，共修改 {modified_count} 个文件。")


if __name__ == '__main__':
    main()
