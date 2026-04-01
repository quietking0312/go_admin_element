import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getUserInfo, getUserMenus } from '@/api/user'
import type { UserInfo, Menu } from '@/api/types'

export const useUserStore = defineStore('user', () => {
  // State
  const token = ref<string>(localStorage.getItem('token') || '')
  const userInfo = ref<UserInfo | null>(null)
  const menus = ref<Menu[]>([])
  const permissions = ref<string[]>([])
  const roles = ref<string[]>([])

  // Getters
  const isLoggedIn = computed(() => !!token.value)
  const username = computed(() => userInfo.value?.username || '')
  const nickname = computed(() => userInfo.value?.nickname || '')
  const avatar = computed(() => userInfo.value?.avatar || '')

  // Actions
  // 设置 token
  const setToken = (newToken: string) => {
    token.value = newToken
    localStorage.setItem('token', newToken)
  }

  // 清除用户信息
  const clearUserInfo = () => {
    token.value = ''
    userInfo.value = null
    menus.value = []
    permissions.value = []
    roles.value = []
    localStorage.removeItem('token')
  }

  // 获取用户信息
  const fetchUserInfo = async () => {
    try {
      const data = await getUserInfo()
      userInfo.value = data
      roles.value = data.roles || []
      permissions.value = data.permissions || []
      return data
    } catch (error) {
      clearUserInfo()
      throw error
    }
  }

  // 获取用户菜单和权限
  const fetchUserMenus = async () => {
    try {
      const data = await getUserMenus()
      menus.value = data.menus || []
      permissions.value = data.permissions || []
      return data
    } catch (error) {
      throw error
    }
  }

  // 退出登录
  const logout = () => {
    clearUserInfo()
    // 刷新页面以清除所有状态
    window.location.href = '/login'
  }

  // 检查是否有某个权限
  const hasPermission = (permission: string): boolean => {
    if (!permission) return true
    return permissions.value.includes(permission)
  }

  // 检查是否有某个角色
  const hasRole = (role: string): boolean => {
    if (!role) return true
    return roles.value.includes(role)
  }

  return {
    // State
    token,
    userInfo,
    menus,
    permissions,
    roles,
    // Getters
    isLoggedIn,
    username,
    nickname,
    avatar,
    // Actions
    setToken,
    clearUserInfo,
    fetchUserInfo,
    fetchUserMenus,
    logout,
    hasPermission,
    hasRole,
  }
})
