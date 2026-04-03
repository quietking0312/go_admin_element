<template>
  <div class="rich-editor">
    <div ref="toolbarRef" class="editor-toolbar">
      <span class="ql-formats">
        <select class="ql-header">
          <option value="1"></option>
          <option value="2"></option>
          <option value="3"></option>
          <option selected></option>
        </select>
      </span>
      <span class="ql-formats">
        <button class="ql-bold"></button>
        <button class="ql-italic"></button>
        <button class="ql-underline"></button>
        <button class="ql-strike"></button>
      </span>
      <span class="ql-formats">
        <select class="ql-color"></select>
        <select class="ql-background"></select>
      </span>
      <span class="ql-formats">
        <button class="ql-list" value="ordered"></button>
        <button class="ql-list" value="bullet"></button>
        <button class="ql-indent" value="-1"></button>
        <button class="ql-indent" value="+1"></button>
      </span>
      <span class="ql-formats">
        <button class="ql-align" value=""></button>
        <button class="ql-align" value="center"></button>
        <button class="ql-align" value="right"></button>
        <button class="ql-align" value="justify"></button>
      </span>
      <span class="ql-formats">
        <button class="ql-link"></button>
        <button class="ql-image"></button>
        <button class="ql-code-block"></button>
        <button class="ql-clean"></button>
      </span>
    </div>
    <div ref="editorRef" class="editor-content"></div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import Quill from 'quill'
import 'quill/dist/quill.snow.css'
import './styles/rich-editor.scss'

interface Props {
  modelValue?: string
  placeholder?: string
  height?: string
  readOnly?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: '',
  placeholder: '请输入内容...',
  height: '300px',
  readOnly: false
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  change: [value: string]
  blur: [value: string]
  focus: [value: string]
}>()

const toolbarRef = ref<HTMLDivElement>()
const editorRef = ref<HTMLDivElement>()
let quill: Quill | null = null

// 初始化编辑器
onMounted(() => {
  if (!editorRef.value || !toolbarRef.value) return

  quill = new Quill(editorRef.value, {
    theme: 'snow',
    placeholder: props.placeholder,
    readOnly: props.readOnly,
    modules: {
      toolbar: {
        container: toolbarRef.value,
        handlers: {
          image: handleImageUpload
        }
      }
    }
  })

  // 设置初始内容
  if (props.modelValue) {
    quill.root.innerHTML = props.modelValue
  }

  // 监听内容变化
  quill.on('text-change', () => {
    const html = quill?.root.innerHTML || ''
    emit('update:modelValue', html)
    emit('change', html)
  })

  // 监听焦点事件
  quill.on('selection-change', (range) => {
    if (!range) {
      emit('blur', quill?.root.innerHTML || '')
    } else {
      emit('focus', quill?.root.innerHTML || '')
    }
  })
})

// 监听 modelValue 变化
watch(() => props.modelValue, (newVal) => {
  if (quill && newVal !== quill.root.innerHTML) {
    quill.root.innerHTML = newVal
  }
})

// 监听 readOnly 变化
watch(() => props.readOnly, (newVal) => {
  quill?.enable(!newVal)
})

// 图片上传处理
function handleImageUpload() {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = 'image/*'
  input.onchange = async () => {
    const file = input.files?.[0]
    if (!file) return

    // 创建 FormData
    const formData = new FormData()
    formData.append('file', file)

    try {
      // 这里可以调用你的上传 API
      // const res = await uploadImage(formData)
      // const url = res.url
      
      // 临时使用本地 URL
      const url = URL.createObjectURL(file)
      
      // 获取当前选区
      const range = quill?.getSelection(true)
      if (range && quill) {
        quill.insertEmbed(range.index, 'image', url)
        quill.setSelection(range.index + 1)
      }
    } catch (error) {
      console.error('图片上传失败:', error)
    }
  }
  input.click()
}

// 暴露方法给父组件
defineExpose({
  // 获取 HTML 内容
  getHtml: () => quill?.root.innerHTML || '',
  // 获取纯文本内容
  getText: () => quill?.getText() || '',
  // 设置内容
  setHtml: (html: string) => {
    if (quill) {
      quill.root.innerHTML = html
    }
  },
  // 插入文本
  insertText: (text: string) => {
    const range = quill?.getSelection(true)
    if (range && quill) {
      quill.insertText(range.index, text)
    }
  },
  // 清空内容
  clear: () => {
    quill?.setText('')
  }
})

onBeforeUnmount(() => {
  quill = null
})
</script>
