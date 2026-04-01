import type { Router } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { usePermissionStore } from '@/stores/permission'
import { ElMessage } from 'element-plus'

// 白名单路由（不需要登录）
const whiteList = ['/login', '/404', '/403']

// 是否正在生成路由（防止重复执行）
let isRouteGenerated = false

export function setupRouterGuard(router: Router) {
  // 全局前置守卫
  router.beforeEach(async (to, from, next) => {
    // 设置页面标题
    const title = to.meta.title as string
    if (title) {
      document.title = title + ' - Admin System'
    }

    const userStore = useUserStore()
    const permissionStore = usePermissionStore()

    // 1. 检查是否有 token
    const hasToken = userStore.token

    if (!hasToken) {
      // 未登录
      if (whiteList.includes(to.path)) {
        next()
      } else {
        next(`/login?redirect=${to.path}`)
      }
      return
    }

    // 已登录
    if (to.path === '/login') {
      next({ path: '/' })
      return
    }

    // 2. 检查是否已生成动态路由
    if (isRouteGenerated || permissionStore.hasRoutes) {
      // 动态路由已生成，直接放行
      next()
      return
    }

    // 3. 生成动态路由（刷新页面场景）
    try {
      console.log('Generating dynamic routes...')
      
      // 获取用户信息和权限
      await userStore.fetchUserInfo()
      
      // 获取用户菜单
      const menuData = await userStore.fetchUserMenus()
      
      // 生成动态路由
      const routes = permissionStore.generateAndSetRoutes(menuData.menus)
      
      console.log('Generated routes count:', routes.length)
      console.log('Routes:', routes.map(r => ({ name: r.name, path: r.path })))
      
      // 动态添加路由到 router（在 404 之前）
      routes.forEach((route) => {
        if (!router.hasRoute(route.name as string)) {
          router.addRoute(route)
          console.log('Added route:', route.name, route.path)
        }
      })
      
      isRouteGenerated = true
      
      // 关键：添加一个重定向路由，确保优先级高于 404
      // 使用 replace: true 避免历史记录问题
      console.log('Redirecting to:', to.fullPath)
      next({ path: to.path, query: to.query, hash: to.hash, replace: true })
    } catch (error) {
      console.error('Failed to generate routes:', error)
      userStore.clearUserInfo()
      permissionStore.clearRoutes()
      isRouteGenerated = false
      ElMessage.error('登录已过期，请重新登录')
      next(`/login?redirect=${to.path}`)
    }
  })

  // 全局后置守卫
  router.afterEach((to) => {
    console.log('Route changed to:', to.path, 'name:', to.name)
  })

  // 错误处理
  router.onError((error) => {
    console.error('Router error:', error)
    ElMessage.error('页面加载失败，请重试')
  })
}

// 重置路由生成标志（用于退出登录后）
export function resetRouteGeneration() {
  isRouteGenerated = false
}
