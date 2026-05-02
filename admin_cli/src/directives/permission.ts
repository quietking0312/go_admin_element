import type { Directive, DirectiveBinding } from 'vue'
import { useUserStore } from '@/stores/user'

/**
 * 权限指令 v-permission
 *
 * 使用方式:
 * 1. 单个权限: v-permission="PermLogDelete"
 * 2. 多个权限(任一): v-permission="[PermLogDelete, PermLogClear]"
 * 3. 取反(无权限时显示): v-permission:without="PermLogDelete"
 *
 * 示例:
 * import { PermLogDelete, PermLogClear } from '@/constants/permissions'
 *
 * <el-button v-permission="PermLogDelete" type="danger">删除</el-button>
 * <el-button v-permission="[PermLogDelete, PermAdmin]" type="danger">删除</el-button>
 * <el-button v-permission:without="PermLogDelete">无权限显示</el-button>
 */

const checkPermission = (value: string | string[]): boolean => {
  const userStore = useUserStore()
  
  if (!value || value.length === 0) {
    return true
  }
  
  if (typeof value === 'string') {
    return userStore.hasPermission(value)
  }
  
  // 数组表示有任一权限即可
  return value.some(perm => userStore.hasPermission(perm))
}

const permissionDirective: Directive = {
  mounted(el: HTMLElement, binding: DirectiveBinding) {
    const { value, arg } = binding
    const hasPermission = checkPermission(value)
    
    // arg 为 'without' 时表示无权限时才显示
    const shouldShow = arg === 'without' ? !hasPermission : hasPermission
    
    if (!shouldShow) {
      // 移除元素
      el.parentNode?.removeChild(el)
    }
  },
}

export default permissionDirective
