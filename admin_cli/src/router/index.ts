import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import Layout from '@/layout/index.vue'
import { setupRouterGuard } from './guard'

// 静态路由（不需要动态权限，但部分需要登录）
export const constantRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', hidden: true, public: true },
  },
  // 仪表盘
  {
    path: "/",
    component: Layout,
    redirect: '/dashboard',
    children:[
      {
        path: 'dashboard',
        name: "Dashboard",
        component: () => import("@/views/dashboard/index.vue"),
        meta: { title: "仪表盘", icon: 'HomeFilled'}
      }
    ]

  },
  // 个人中心
  {
    path: '/profile',
    component: Layout,
    children: [
      {
        path: '',
        name: 'Profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人中心' },
      },
    ],
  },
  // 系统设置
  {
    path: '/settings',
    component: Layout,
    children: [
      {
        path: '',
        name: 'Settings',
        component: () => import('@/views/settings/index.vue'),
        meta: { title: '系统设置' },
      },
    ],
  },
  // Demo 页面（静态路由）
  {
    path: '/demo',
    component: Layout,
    children: [
      {
        path: '',
        name: 'Demo',
        component: () => import('@/views/demo/index.vue'),
        meta: { title: 'Demo 示例' },
      },
    ],
  },
  // 图表 Demo 页面
  {
    path: '/demo/chart',
    component: Layout,
    children: [
      {
        path: '',
        name: 'ChartDemo',
        component: () => import('@/views/demo/chart.vue'),
        meta: { title: '图表 Demo', icon: 'TrendCharts' },
      },
    ],
  },
  // 404 页面
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '404', hidden: true },
  },
]

// 创建路由实例
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: constantRoutes,
  scrollBehavior: () => ({ left: 0, top: 0 }),
})

// 设置路由守卫
setupRouterGuard(router)

// 重置路由（用于退出登录时）
export function resetRouter() {
  // 移除所有动态添加的路由（只移除不在 constantRoutes 中的）
  router.getRoutes().forEach((route) => {
    if (route.name && !constantRoutes.find(r => r.name === route.name)) {
      router.removeRoute(route.name)
    }
  })
}

export default router
