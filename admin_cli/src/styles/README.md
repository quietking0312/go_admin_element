# 公共样式使用指南

## 文件结构

```
src/styles/
├── index.scss      # 样式入口文件
├── common.scss     # 公共样式（视图页面通用）
└── README.md       # 使用说明
```

## 使用方法

在 `main.ts` 中已全局引入，所有 Vue 文件可直接使用：

```typescript
import '@/styles/index.scss'
```

## 可用样式类

### 布局类

| 类名 | 说明 | 示例 |
|------|------|------|
| `.card-header` | 卡片头部，标题和按钮左右分布 | `<div class="card-header">` |
| `.search-form` | 搜索表单，底部有 20px 间距 | `<el-form class="search-form">` |
| `.batch-operation` | 批量操作区，Flex 布局 | `<div class="batch-operation">` |
| `.pagination` | 分页器，顶部 20px 间距且右对齐 | `<div class="pagination">` |
| `.pagination-container` | 分页容器（另一种类名） | `<div class="pagination-container">` |

### 内容展示类

| 类名 | 说明 | 示例 |
|------|------|------|
| `.json-content` | JSON 内容展示，带背景色和滚动条 | `<pre class="json-content">` |
| `.code-content` | 代码内容展示 | `<pre class="code-content">` |
| `.error-content` | 错误内容展示，红色背景 | `<pre class="error-content">` |
| `.info-content` | 信息内容展示，灰色背景 | `<pre class="info-content">` |

### 工具类

| 类名 | 说明 |
|------|------|
| `.text-ellipsis` | 单行文本省略 |
| `.text-ellipsis-2` | 多行文本省略（2行） |
| `.flex` | Flex 布局 |
| `.flex-between` | Flex 两端对齐 |
| `.flex-center` | Flex 居中对齐 |
| `.gap-8/12/16/20` | 间隙 |
| `.mt-8/12/16/20` | margin-top |
| `.mb-8/12/16/20` | margin-bottom |
| `.ml-8` | margin-left |
| `.mr-8` | margin-right |

## 使用示例

### 列表页面标准结构

```vue
<template>
  <div class="page-container">
    <el-card>
      <!-- 卡片头部 -->
      <template #header>
        <div class="card-header">
          <span>页面标题</span>
          <el-button type="primary">新建</el-button>
        </div>
      </template>
      
      <!-- 搜索表单 -->
      <el-form :inline="true" class="search-form">
        <el-form-item label="关键词">
          <el-input v-model="searchForm.keyword" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary">搜索</el-button>
        </el-form-item>
      </el-form>
      
      <!-- 批量操作 -->
      <div class="batch-operation">
        <el-button type="danger">批量删除</el-button>
        <span class="selected-count">已选择 5 条</span>
      </div>
      
      <!-- 表格 -->
      <el-table :data="tableData">
        <!-- ... -->
      </el-table>
      
      <!-- 分页 -->
      <div class="pagination">
        <el-pagination :total="100" />
      </div>
    </el-card>
  </div>
</template>
```

### 详情展示

```vue
<template>
  <el-descriptions>
    <el-descriptions-item label="请求参数" :span="2">
      <pre class="json-content">{{ formatJson(data.params) }}</pre>
    </el-descriptions-item>
    <el-descriptions-item label="错误信息" :span="2" v-if="data.error">
      <pre class="error-content">{{ data.error }}</pre>
    </el-descriptions-item>
  </el-descriptions>
</template>
```

## 迁移指南

将视图文件中的通用样式迁移到公共样式：

### 1. 移除重复的样式定义

**修改前：**
```vue
<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.search-form {
  margin-bottom: 20px;
}
.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
```

**修改后：**
```vue
<!-- 无需定义这些样式，已全局引入 -->
```

### 2. 保留页面特有样式

```vue
<style scoped>
/* 只保留页面特有的样式 */
.my-custom-component {
  color: red;
}
</style>
```

## 注意事项

1. 公共样式使用普通的 CSS 类名，不带有 `scoped`，可在所有组件中使用
2. 如果页面需要覆盖公共样式，可以在组件的 `<style scoped>` 中重新定义
3. 新增通用样式时，请添加到 `common.scss` 并更新本文档
