# RichEditor 富文本编辑器

基于 Quill 的 Vue 3 富文本编辑器组件

## 安装依赖

```bash
npm install quill
```

## 使用方式

### 基础用法

```vue
<template>
  <RichEditor v-model="content" placeholder="请输入内容" />
</template>

<script setup>
import { ref } from 'vue'
import RichEditor from '@/components/RichEditor'

const content = ref('<p>初始内容</p>')
</script>
```

### Props

| 属性 | 说明 | 类型 | 默认值 |
|------|------|------|--------|
| modelValue | 绑定值 | string | '' |
| placeholder | 占位提示 | string | '请输入内容...' |
| height | 编辑器高度 | string | '300px' |
| readOnly | 是否只读 | boolean | false |

### Events

| 事件名 | 说明 | 回调参数 |
|--------|------|----------|
| update:modelValue | 内容变化 | (value: string) |
| change | 内容变化 | (value: string) |
| blur | 失去焦点 | (value: string) |
| focus | 获得焦点 | (value: string) |

### Methods

通过 ref 调用：

```vue
<template>
  <RichEditor ref="editorRef" v-model="content" />
  <el-button @click="handleClear">清空</el-button>
</template>

<script setup>
const editorRef = ref()

const handleClear = () => {
  editorRef.value?.clear()
}
</script>
```

| 方法名 | 说明 | 参数 |
|--------|------|------|
| getHtml | 获取 HTML 内容 | - |
| getText | 获取纯文本内容 | - |
| setHtml | 设置 HTML 内容 | (html: string) |
| insertText | 插入文本 | (text: string) |
| clear | 清空内容 | - |
