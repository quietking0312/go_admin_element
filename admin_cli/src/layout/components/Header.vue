<template>
  <el-header class="header">
    <div class="left">
      <!-- 折叠按钮 -->
      <el-icon class="fold-btn" @click="toggleSidebar">
        <Fold v-if="!isCollapse" />
        <Expand v-else />
      </el-icon>
      
      <!-- 面包�?-->
      <el-breadcrumb separator="/">
        <el-breadcrumb-item :to="{ path: '/' }">{{ t('menu.home') }}</el-breadcrumb-item>
        <el-breadcrumb-item v-for="(item, index) in breadcrumbs" :key="index">
          {{ item.title }}
        </el-breadcrumb-item>
      </el-breadcrumb>
    </div>

    <div class="right">
      <!-- 语言切换 -->
      <el-dropdown @command="handleLanguageChange" class="lang-dropdown">
        <span class="el-dropdown-link">
          <el-icon><Collection /></el-icon>
          {{ settings.currentLocaleLabel }}
          <el-icon class="el-icon--right"><ArrowDown /></el-icon>
        </span>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item 
              v-for="item in settings.localeOptions" 
              :key="item.value" 
              :command="item.value"
              :disabled="settings.currentLocale === item.value"
            >
              {{ item.label }}
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>

      <!-- 全屏按钮 -->
      <el-icon class="icon-btn" @click="toggleFullScreen">
        <FullScreen v-if="!isFullscreen" />
        <Aim v-else />
      </el-icon>

      <!-- 用户头像 -->
      <el-dropdown @command="handleUserCommand">
        <div class="user-info">
          <el-avatar :size="32" :src="userAvatar" />
          <span class="username">Admin</span>
          <el-icon><ArrowDown /></el-icon>
        </div>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="profile">{{ t('common.edit') }}</el-dropdown-item>
            <el-dropdown-item command="settings">{{ t('settings.title') }}</el-dropdown-item>
            <el-dropdown-item divided command="logout">{{ t('login.logout') }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </el-header>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Fold, Expand, FullScreen, Aim, ArrowDown, Collection } from '@element-plus/icons-vue'
import { useSettingsStore } from '@/stores/settings'
import { useUserStore } from '@/stores/user'
import { usePermissionStore } from '@/stores/permission'
import { resetRouteGeneration } from '@/router/guard'
import type { LocaleKey } from '@/i18n'

const props = defineProps<{
  isCollapse: boolean
}>()

const emit = defineEmits<{
  toggle: []
}>()

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const settings = useSettingsStore()
const userStore = useUserStore()
const permissionStore = usePermissionStore()

const isFullscreen = ref(false)
const userAvatar = computed(() => userStore.avatar || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png')
const username = computed(() => userStore.nickname || userStore.username || 'Admin')

const breadcrumbs = computed(() => {
  const matched = route.matched.filter(item => item.meta && item.meta.title)
  return matched.map(item => ({
    title: item.meta.title as string,
    path: item.path,
  }))
})

function toggleSidebar() {
  emit('toggle')
}

function handleLanguageChange(command: LocaleKey) {
  settings.setLocale(command)
}

function toggleFullScreen() {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen()
    isFullscreen.value = true
  } else {
    document.exitFullscreen()
    isFullscreen.value = false
  }
}

function handleUserCommand(command: string) {
  switch (command) {
    case 'profile':
      router.push('/profile')
      break
    case 'settings':
      router.push('/settings')
      break
    case 'logout':
      // 退出登录逻辑
      userStore.logout()
      permissionStore.clearRoutes()
      resetRouteGeneration()
      break
  }
}
</script>

<style scoped lang="scss">
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background-color: #fff;
  box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);
  padding: 0 20px;

  .left {
    display: flex;
    align-items: center;
    gap: 15px;

    .fold-btn {
      font-size: 20px;
      cursor: pointer;
      color: #606266;
      
      &:hover {
        color: #409EFF;
      }
    }
  }

  .right {
    display: flex;
    align-items: center;
    gap: 20px;

    .icon-btn {
      font-size: 20px;
      cursor: pointer;
      color: #606266;
      
      &:hover {
        color: #409EFF;
      }
    }

    .lang-dropdown {
      cursor: pointer;
      color: #606266;
      
      &:focus {
        outline: none;
      }
      
      .el-dropdown-link {
        display: flex;
        align-items: center;
        gap: 4px;
        outline: none;
      }
    }

    .user-info {
      display: flex;
      align-items: center;
      gap: 8px;
      cursor: pointer;
      
      .username {
        color: #606266;
        font-size: 14px;
      }
    }
  }
}
</style>
