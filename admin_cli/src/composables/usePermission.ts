import { computed } from 'vue'
import { useUserStore } from '@/stores/user'

/**
 * 权限组合式函数
 * 
 * 使用方式:
 * const { hasPermission, hasAnyPermission, hasAllPermissions } = usePermission()
 * 
 * // 检查单个权限
 * hasPermission('log:delete')
 * 
 * // 检查多个权限(任一)
 * hasAnyPermission(['log:delete', 'admin'])
 * 
 * // 检查多个权限(全部)
 * hasAllPermissions(['log:delete', 'log:list'])
 */
export function usePermission() {
  const userStore = useUserStore()

  /**
   * 检查是否有指定权限
   */
  const hasPermission = (permission: string): boolean => {
    if (!permission) return true
    return userStore.hasPermission(permission)
  }

  /**
   * 检查是否有任意一个权限
   */
  const hasAnyPermission = (permissions: string[]): boolean => {
    if (!permissions || permissions.length === 0) return true
    return permissions.some(perm => userStore.hasPermission(perm))
  }

  /**
   * 检查是否拥有所有权限
   */
  const hasAllPermissions = (permissions: string[]): boolean => {
    if (!permissions || permissions.length === 0) return true
    return permissions.every(perm => userStore.hasPermission(perm))
  }

  /**
   * 响应式权限检查
   */
  const can = (permission: string) => computed(() => hasPermission(permission))

  return {
    hasPermission,
    hasAnyPermission,
    hasAllPermissions,
    can,
  }
}

export default usePermission
