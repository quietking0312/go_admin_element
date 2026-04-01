<template>
  <svg
    aria-hidden="true"
    class="svg-icon"
    :class="svgClass"
    :style="iconStyle"
  >
    <use :xlink:href="symbolId" />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  // 图标名称（对应 src/assets/icons 下的文件名）
  name: string
  // 图标类名
  className?: string
  // 图标大小（默认 1em）
  size?: string | number
  // 图标颜色
  color?: string
}

const props = withDefaults(defineProps<Props>(), {
  className: '',
  size: '1em',
  color: 'currentColor',
})

// 生成 symbolId
const symbolId = computed(() => `#icon-${props.name}`)

// 图标类名
const svgClass = computed(() => {
  if (props.className) {
    return `svg-icon ${props.className}`
  }
  return 'svg-icon'
})

// 图标样式
const iconStyle = computed(() => {
  const size = typeof props.size === 'number' ? `${props.size}px` : props.size
  return {
    width: size,
    height: size,
    color: props.color,
  }
})
</script>

<style scoped>
.svg-icon {
  fill: currentColor;
  vertical-align: middle;
  overflow: hidden;
}
</style>
