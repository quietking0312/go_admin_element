<template>
  <!-- 按钮类型菜单不显示在侧边栏 -->
  <template v-if="isButtonMenu"></template>

  <!-- 外链菜单 -->
  <template v-else-if="isExternalLink">
    <a :href="menu.path" target="_blank" class="external-link">
      <el-menu-item :index="menu.path">
        <el-icon v-if="menu.icon">
          <component :is="getIcon(menu.icon)" />
        </el-icon>
        <template #title>{{ menu.menu_name }}</template>
      </el-menu-item>
    </a>
  </template>

  <!-- 没有子菜单时，显示为单个菜单项 -->
  <template v-else-if="!hasChildren">
    <el-menu-item :index="menu.path || '/no-path'">
      <el-icon v-if="menu.icon">
        <component :is="getIcon(menu.icon)" />
      </el-icon>
      <template #title>{{ menu.menu_name }}</template>
    </el-menu-item>
  </template>

  <!-- 有子菜单时，显示为子菜单 -->
  <el-sub-menu v-else :index="menu.path || String(menu.id)">
    <template #title>
      <el-icon v-if="menu.icon">
        <component :is="getIcon(menu.icon)" />
      </el-icon>
      <span>{{ menu.menu_name }}</span>
    </template>
    
    <!-- 递归渲染子菜单 -->
    <sidebar-item
      v-for="child in visibleChildren"
      :key="child.id"
      :menu="child"
    />
  </el-sub-menu>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import { isExternal } from '@/utils/validate'

const props = defineProps<{
  menu: any
}>()

// 是否为按钮类型菜单（menu_type=3，不显示在侧边栏）
const isButtonMenu = computed(() => {
  return props.menu.menu_type === 3
})

// 是否为外链
const isExternalLink = computed(() => {
  return isExternal(props.menu.path || '')
})

// 可见的子菜单（过滤隐藏菜单和按钮类型）
const visibleChildren = computed(() => {
  if (!props.menu.children) return []
  return props.menu.children.filter((item: any) => !item.is_hidden && item.menu_type !== 3)
})

// 判断是否有子菜单
const hasChildren = computed(() => {
  return visibleChildren.value.length > 0
})

// 获取图标组件
const getIcon = (iconName: string) => {
  const icon = (ElementPlusIconsVue as Record<string, any>)[iconName]
  return icon || ElementPlusIconsVue.Document
}
</script>

<style scoped>
.external-link {
  text-decoration: none;
}
</style>
