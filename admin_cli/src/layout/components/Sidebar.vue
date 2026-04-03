<template>
  <el-aside :width="isCollapse ? '64px' : '200px'" class="sidebar">
    <div class="logo" v-if="settings.showLogo">
      <img src="/logo.svg" alt="logo" v-if="!isCollapse" />
      <span v-else>Admin</span>
    </div>
    <el-scrollbar>
      <el-menu
        :default-active="activeMenu"
        :collapse="isCollapse"
        :collapse-transition="false"
        router
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
        :style="{ height: settings.showLogo ? 'calc(100vh - 60px)' : '100vh' }"
      >
        <!-- 仪表盘 - 固定菜单 -->
        <el-menu-item index="/dashboard">
          <el-icon><HomeFilled /></el-icon>
          <template #title>仪表盘</template>
        </el-menu-item>

        <!-- Demo 页面 - 静态路由 -->
        <el-menu-item index="/demo">
          <el-icon><Document /></el-icon>
          <template #title>Demo 示例</template>
        </el-menu-item>

        <!-- 动态菜单 -->
        <sidebar-item
          v-for="menu in sidebarMenus"
          :key="menu.id"
          :menu="menu"
        />
      </el-menu>
    </el-scrollbar>
  </el-aside>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { HomeFilled, Document, User, Setting } from '@element-plus/icons-vue'
import { useSettingsStore } from '@/stores/settings'
import { usePermissionStore } from '@/stores/permission'
import SidebarItem from './SidebarItem.vue'

const props = defineProps<{
  isCollapse: boolean
}>()

const route = useRoute()
const settings = useSettingsStore()
const permissionStore = usePermissionStore()

const sidebarMenus = computed(() => permissionStore.sidebarMenus)

const activeMenu = computed(() => {
  const { path } = route
  return path
})
</script>

<style scoped lang="scss">
.sidebar {
  background-color: #304156;
  transition: width 0.3s;
  display: flex;
  flex-direction: column;

  .logo {
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    font-size: 18px;
    font-weight: bold;
    border-bottom: 1px solid #1f2d3d;

    img {
      width: 120px;
      height: auto;
    }
  }

  :deep(.el-menu) {
    border-right: none;
  }
}
</style>
