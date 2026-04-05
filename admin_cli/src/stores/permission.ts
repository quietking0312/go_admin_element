import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { RouteRecordRaw } from 'vue-router'
import Layout from '@/layout/index.vue'

// 动态导入视图组件
const views = import.meta.glob('@/views/**/*.vue')

// 菜单类型到图标组件的映射
const iconMapping: Record<string, string> = {
  'dashboard': 'HomeFilled',
  'user': 'UserFilled',
  'role': 'Avatar',
  'menu': 'Menu',
  'system': 'Setting',
  'log': 'Document',
  'profile': 'User',
  'settings': 'Tools',
}

export const usePermissionStore = defineStore('permission', () => {
  // State
  const dynamicRoutes = ref<RouteRecordRaw[]>([])
  const sidebarMenus = ref<any[]>([])

  // Getters
  const hasRoutes = computed(() => dynamicRoutes.value.length > 0)

  // Actions
  
  // 静态仪表盘菜单（固定显示在侧边栏首位）
  const staticDashboardMenu = {
    id: 0,
    menu_name: '仪表盘',
    menu_code: 'dashboard',
    path: '/dashboard',
    icon: 'HomeFilled',
    menu_type: 1,
    sort_order: 0,
    children: [],
  }

  // 静态 Demo 菜单
  const staticDemoMenu = {
    id: -1,
    menu_name: 'Demo 示例',
    menu_code: 'demo',
    path: '/demo',
    icon: 'Document',
    menu_type: 1,
    sort_order: 999,
    children: [],
  }

  // 静态图表 Demo 菜单
  const staticChartDemoMenu = {
    id: -2,
    menu_name: '图表 Demo',
    menu_code: 'chart-demo',
    path: '/demo/chart',
    icon: 'TrendCharts',
    menu_type: 1,
    sort_order: 999,
    children: [],
  }

  // 根据菜单生成路由配置
  const generateAndSetRoutes = (menus: any[]) => {
    // 扁平化处理菜单，生成所有路由
    const flatRoutes: RouteRecordRaw[] = []
    
    for (const menu of menus) {
      // 跳过按钮类型和外链
      if (menu.menu_type === 3 || menu.is_external === 1) continue
      
      // 递归处理菜单树，生成扁平路由
      generateFlatRoutes(menu, flatRoutes)
    }
    
    // 为每个路由创建一个 Layout 包装
    // 这样每个路由都是独立的，不会有嵌套路由的路径问题
    const layoutRoutes = flatRoutes.map(route => ({
      path: route.path,
      name: `${String(route.name)}Layout`,
      component: Layout,
      redirect: route.path,
      children: [
        {
          path: '',
          name: route.name,
          component: route.component,
          meta: route.meta,
        }
      ],
    })) as RouteRecordRaw[]
    
    dynamicRoutes.value = layoutRoutes
    
    // 过滤掉后端返回的静态菜单（避免重复）
    const filteredMenus = menus.filter((menu: any) => 
      menu.menu_code !== 'dashboard' && menu.path !== '/dashboard' &&
      menu.menu_code !== 'demo' && menu.path !== '/demo'
    )
    
    // 合并静态菜单和动态菜单
    // 顺序：仪表盘 -> 动态菜单 -> Demo -> 图表Demo
    const allMenus = [staticDashboardMenu, ...filteredMenus, staticDemoMenu, staticChartDemoMenu]
    sidebarMenus.value = flattenMenus(allMenus)
    
    return layoutRoutes
  }

  // 递归生成扁平路由列表
  const generateFlatRoutes = (menu: any, routes: RouteRecordRaw[]): void => {
    // 只有有路径且有组件的菜单才生成路由
    if (menu.path && menu.component) {
      const routeName = menu.menu_code || menu.path.replace(/\//g, '-').replace(/^-/, '')
      
      routes.push({
        path: menu.path,
        name: routeName,
        component: loadComponent(menu.component),
        meta: {
          title: menu.menu_name,
          icon: menu.icon || iconMapping[routeName] || 'Document',
          hidden: menu.is_hidden === 1,
          keepAlive: menu.keep_alive === 1,
          permission: menu.permission,
        },
      })
    }
    
    // 递归处理子菜单
    if (menu.children && menu.children.length > 0) {
      for (const child of menu.children) {
        generateFlatRoutes(child, routes)
      }
    }
  }

  // 加载组件
  const loadComponent = (componentPath?: string) => {
    if (!componentPath) {
      return () => import('@/views/error/404.vue')
    }
    
    // 处理组件路径
    // 支持格式: views/dashboard/index 或 /views/dashboard/index 或 dashboard/index
    let normalizedPath = componentPath
    if (normalizedPath.startsWith('/')) {
      normalizedPath = normalizedPath.slice(1)
    }
    
    // 构建完整路径
    const path = `/src/${normalizedPath}.vue`
    
    const component = views[path]
    
    if (!component) {
      console.warn(`Component not found: ${path}, available paths:`, Object.keys(views).slice(0, 10))
      return () => import('@/views/error/404.vue')
    }
    
    return component as () => Promise<typeof import('*.vue')>
  }

  // 扁平化菜单列表（用于侧边栏显示）
  const flattenMenus = (menus: any[], parentPath = ''): any[] => {
    const result: any[] = []
    
    for (const menu of menus) {
      // 跳过隐藏的菜单和按钮
      if (menu.is_hidden === 1 || menu.menu_type === 3) continue
      
      // 处理路径拼接
      let currentPath = menu.path || ''
      
      // 如果 path 以 / 开头，说明是绝对路径，直接使用
      // 否则是相对路径，需要拼接 parentPath
      let fullPath: string
      if (currentPath.startsWith('/')) {
        fullPath = currentPath
      } else if (currentPath === '') {
        // 空路径，使用 parentPath
        fullPath = parentPath || '/'
      } else {
        // 确保 parentPath 不以 / 结尾，currentPath 不以 / 开头
        const base = parentPath.endsWith('/') ? parentPath.slice(0, -1) : parentPath
        const p = currentPath.startsWith('/') ? currentPath : '/' + currentPath
        fullPath = base + p
      }
      
      const menuItem = { ...menu, path: fullPath }
      
      if (menu.children && menu.children.length > 0) {
        const children = flattenMenus(menu.children, fullPath)
        if (children.length > 0) {
          menuItem.children = children
        }
      }
      
      result.push(menuItem)
    }
    
    return result
  }

  // 清除路由数据
  const clearRoutes = () => {
    dynamicRoutes.value = []
    sidebarMenus.value = []
  }

  return {
    // State
    dynamicRoutes,
    sidebarMenus,
    // Getters
    hasRoutes,
    // Actions
    generateAndSetRoutes,
    clearRoutes,
    flattenMenus,
  }
})
