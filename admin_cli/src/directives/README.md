# 权限控制使用指南

## 方式一: 使用自定义指令 (推荐用于模板)

### 1. 基本用法

```vue
<template>
  <!-- 单个权限 -->
  <el-button v-permission="'log:delete'">删除</el-button>
  
  <!-- 多个权限(任一即可) -->
  <el-button v-permission="['log:delete', 'admin']">删除</el-button>
  
  <!-- 无权限时显示(取反) -->
  <span v-permission:without="'log:delete'">您无权删除</span>
</template>
```

### 2. 指令特点

- 无权限时直接移除 DOM 元素
- 支持单个权限字符串或权限数组
- 使用 `:without` 修饰符可以反向控制

---

## 方式二: 使用组合式函数 (推荐用于 setup 逻辑)

```vue
<script setup>
import { usePermission } from '@/composables/usePermission'

const { hasPermission, hasAnyPermission, hasAllPermissions, can } = usePermission()

// 方法调用
const handleDelete = () => {
  if (!hasPermission('log:delete')) {
    ElMessage.error('无权操作')
    return
  }
  // 执行删除...
}

// 响应式权限
const canDelete = can('log:delete')
</script>

<template>
  <!-- 配合 v-if 使用 -->
  <el-button v-if="canDelete" type="danger">删除</el-button>
</template>
```

### 组合式函数 API

| 方法 | 说明 | 示例 |
|------|------|------|
| `hasPermission(perm)` | 检查单个权限 | `hasPermission('log:delete')` |
| `hasAnyPermission(perms)` | 有任一权限 | `hasAnyPermission(['log:delete', 'admin'])` |
| `hasAllPermissions(perms)` | 有所有权限 | `hasAllPermissions(['log:list', 'log:delete'])` |
| `can(perm)` | 返回响应式计算属性 | `const canDelete = can('log:delete')` |

---

## 方式对比

| 方式 | 适用场景 | 优点 | 缺点 |
|------|----------|------|------|
| `v-permission` | 纯展示控制 | 简洁、声明式 | 直接移除元素，可能影响布局 |
| `usePermission` | 复杂逻辑 | 灵活、可编程 | 需要配合 v-if |
| `v-if + store` | 简单场景 | 直观 | 代码冗余 |

---

## 推荐实践

1. **按钮级别权限**: 使用 `v-permission`
   ```vue
   <el-button v-permission="'user:create'">新建用户</el-button>
   ```

2. **区块级别权限**: 使用 `usePermission` + `v-if`
   ```vue
   <div v-if="hasPermission('log:manage')">
     <!-- 整个日志管理区块 -->
   </div>
   ```

3. **业务逻辑判断**: 使用 `usePermission`
   ```ts
   const submitForm = async () => {
     if (!hasPermission('order:edit')) {
       ElMessage.error('无权编辑订单')
       return
     }
     // ...
   }
   ```
