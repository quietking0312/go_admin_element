<template>
  <div class="role-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.role') }}</span>
          <el-button type="primary" @click="handleAdd">{{ t('common.add') }}</el-button>
        </div>
      </template>

      <!-- 表格 -->
      <el-table :data="tableData" v-loading="loading" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="role_name" label="角色名称" />
        <el-table-column prop="role_code" label="角色编码" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="sort_order" label="排序" width="80" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleEdit(row)">{{ t('common.edit') }}</el-button>
            <el-button type="warning" link @click="handlePermission(row)">权限</el-button>
            <el-button type="danger" link @click="handleDelete(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.page_size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog :title="dialogTitle" v-model="dialogVisible" width="500px">
      <el-form :model="form" :rules="formRules" ref="formRef" label-width="80px">
        <el-form-item label="角色名称" prop="role_name">
          <el-input v-model="form.role_name" />
        </el-form-item>
        <el-form-item label="角色编码" prop="role_code">
          <el-input v-model="form.role_code" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort_order" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitLoading">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>

    <!-- 权限分配对话框 -->
    <el-dialog title="分配权限" v-model="permissionDialogVisible" width="600px">
      <div class="permission-tips">
        <el-alert
          :title="`提示：父子权限独立选择，选择父项不会自动选择子项。如需只读权限，仅选择菜单即可。`"
          type="info"
          :closable="false"
          show-icon
        />
      </div>
      <el-tree
        ref="treeRef"
        :data="menuTree"
        show-checkbox
        node-key="id"
        :props="{ label: 'menu_name', children: 'children' }"
        default-expand-all
        :check-strictly="true"
      >
        <template #default="{ node, data }">
          <span class="tree-node">
            <span>{{ node.label }}</span>
            <el-tag v-if="isProtectedMenu(data)" type="info" size="small" class="protect-tag">
              系统保留
            </el-tag>
            <el-tag v-else-if="data.menu_type === 3" type="warning" size="small" class="type-tag">
              按钮
            </el-tag>
          </span>
        </template>
      </el-tree>
      <template #footer>
        <el-button @click="permissionDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="handlePermissionSubmit" :loading="permissionLoading">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { getRoleList, createRole, updateRole, deleteRole, assignRoleMenus, getRoleMenus } from '@/api/role'
import { getMenuTree } from '@/api/menu'
import type { Role, Menu } from '@/api'
import { ProtectedPermissions, isProtectedPermission } from '@/constants/permissions'

const { t } = useI18n()

// 表格数据
const loading = ref(false)
const tableData = ref<Role[]>([])
const pagination = reactive({
  page: 1,
  page_size: 10,
  total: 0,
})

// 对话框
const dialogVisible = ref(false)
const dialogTitle = ref('')
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()

const form = reactive({
  id: 0,
  role_name: '',
  role_code: '',
  description: '',
  sort_order: 0,
  status: 1,
})

const formRules: FormRules = {
  role_name: [{ required: true, message: '请输入角色名称', trigger: 'blur' }],
  role_code: [{ required: true, message: '请输入角色编码', trigger: 'blur' }],
}

// 权限对话框
const permissionDialogVisible = ref(false)
const permissionLoading = ref(false)
const treeRef = ref<any>()
const menuTree = ref<Menu[]>([])
const currentRoleId = ref(0)

// 获取角色列表
const fetchRoleList = async () => {
  loading.value = true
  try {
    const data = await getRoleList({
      page: pagination.page,
      page_size: pagination.page_size,
    })
    tableData.value = data.list
    pagination.total = data.total
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '获取角色列表失败')
  } finally {
    loading.value = false
  }
}

const PROTECTED_MENU_CODES = ["log:operation:delete"] // 删除日志按钮的 menu_code (与数据库一致)

// 检查是否为受保护的菜单
const isProtectedMenu = (data: Menu): boolean => {
  return PROTECTED_MENU_CODES.includes(data.menu_code || '') ||
         (data.permission ? isProtectedPermission(data.permission) : false)
}

// 从菜单树中提取受保护的菜单ID
const getProtectedMenuIds = (menus: Menu[]): number[] => {
  const ids: number[] = []
  menus.forEach(menu => {
    if (isProtectedMenu(menu)) {
      ids.push(menu.id)
    }
    if (menu.children && menu.children.length > 0) {
      ids.push(...getProtectedMenuIds(menu.children))
    }
  })
  return ids
}

// 递归处理菜单树，禁用受保护的菜单
const processMenuTree = (menus: Menu[]): Menu[] => {
  return menus.map(menu => {
    const newMenu = { ...menu }
    // 如果是受保护的菜单，标记为禁用
    if (isProtectedMenu(newMenu)) {
      newMenu.disabled = true
    }
    // 递归处理子菜单
    if (newMenu.children && newMenu.children.length > 0) {
      newMenu.children = processMenuTree(newMenu.children)
    }
    return newMenu
  })
}

// 获取菜单树
const fetchMenuTree = async () => {
  try {
    const data = await getMenuTree()
    // 处理菜单树，禁用受保护的权限
    menuTree.value = processMenuTree(data)
  } catch (error) {
    console.error('获取菜单树失败', error)
  }
}

// 分页
const handlePageChange = (page: number) => {
  pagination.page = page
  fetchRoleList()
}

const handleSizeChange = (size: number) => {
  pagination.page_size = size
  pagination.page = 1
  fetchRoleList()
}

// 新增
const handleAdd = () => {
  isEdit.value = false
  dialogTitle.value = '新增角色'
  form.id = 0
  form.role_name = ''
  form.role_code = ''
  form.description = ''
  form.sort_order = 0
  form.status = 1
  dialogVisible.value = true
}

// 编辑
const handleEdit = (row: Role) => {
  isEdit.value = true
  dialogTitle.value = '编辑角色'
  form.id = row.id
  form.role_name = row.role_name
  form.role_code = row.role_code
  form.description = row.description || ''
  form.sort_order = row.sort_order
  form.status = row.status
  dialogVisible.value = true
}

// 删除
const handleDelete = async (row: Role) => {
  try {
    await ElMessageBox.confirm('确定要删除该角色吗？', '提示', {
      type: 'warning',
    })
    await deleteRole(row.id)
    ElMessage.success('删除成功')
    fetchRoleList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '删除失败')
    }
  }
}

// 分配权限
const handlePermission = async (row: Role) => {
  currentRoleId.value = row.id
  permissionDialogVisible.value = true

  // 先加载菜单树（必须成功）
  try {
    await fetchMenuTree()
  } catch (error: any) {
    ElMessage.error('获取菜单列表失败')
    return
  }

  // 再获取角色权限（可能为空）
  let menuIds: number[] = []
  try {
    const menus = await getRoleMenus(row.id)
    menuIds = menus.map((m: Menu) => m.id)
    // 过滤掉受保护的权限（确保前端不显示选中）
    const protectedIds = getProtectedMenuIds(menuTree.value)
    menuIds = menuIds.filter(id => !protectedIds.includes(id))
  } catch (error: any) {
    // 角色没有权限时返回空数组，不报错
    menuIds = []
  }

  // 等待 DOM 更新后设置选中
  setTimeout(() => {
    treeRef.value?.setCheckedKeys(menuIds)
  }, 100)
}

// 提交
const handleSubmit = async () => {
  await formRef.value?.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        if (isEdit.value) {
          await updateRole(form.id, {
            role_name: form.role_name,
            role_code: form.role_code,
            description: form.description || undefined,
            sort_order: form.sort_order,
            status: form.status,
          })
          ElMessage.success('更新成功')
        } else {
          await createRole({
            role_name: form.role_name,
            role_code: form.role_code,
            description: form.description || undefined,
            sort_order: form.sort_order,
            status: form.status,
          })
          ElMessage.success('创建成功')
        }
        dialogVisible.value = false
        fetchRoleList()
      } catch (error: any) {
        ElMessage.error(error.response?.data?.message || (isEdit.value ? '更新失败' : '创建失败'))
      } finally {
        submitLoading.value = false
      }
    }
  })
}

// 从菜单树中收集所有父节点ID
// 当选择子节点时，自动包含其父节点以确保侧边栏能正确显示
const collectParentIds = (menus: Menu[], targetIds: number[]): number[] => {
  const parentIds = new Set<number>()

  const findInTree = (items: Menu[], parentChain: number[] = []): void => {
    for (const item of items) {
      const currentChain = [...parentChain, item.id]

      // 如果当前节点被选中，将其所有父节点加入集合
      if (targetIds.includes(item.id) && parentChain.length > 0) {
        parentChain.forEach(pid => parentIds.add(pid))
      }

      // 递归处理子节点
      if (item.children && item.children.length > 0) {
        findInTree(item.children, currentChain)
      }
    }
  }

  findInTree(menus)
  return Array.from(parentIds)
}

// 提交权限
const handlePermissionSubmit = async () => {
  permissionLoading.value = true
  try {
    // 获取选中的节点（check-strictly=true 时只有明确选中的节点）
    const checkedKeys = treeRef.value?.getCheckedKeys() || [] as number[]

    // 收集所有需要添加的父节点（确保选择了子节点的父菜单也能显示）
    const parentIds = collectParentIds(menuTree.value, checkedKeys)

    // 合并选中的节点和父节点
    let menuIds = [...new Set([...checkedKeys, ...parentIds])]

    // 过滤掉受保护的菜单ID（防止前端绕过禁用）
    const protectedIds = getProtectedMenuIds(menuTree.value)
    menuIds = menuIds.filter(id => !protectedIds.includes(id))

    await assignRoleMenus(currentRoleId.value, menuIds)
    ElMessage.success('权限分配成功')
    permissionDialogVisible.value = false
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '权限分配失败')
  } finally {
    permissionLoading.value = false
  }
}

onMounted(() => {
  fetchRoleList()
})
</script>

<style scoped>
.tree-node {
  display: flex;
  align-items: center;
  gap: 8px;
}

.protect-tag {
  font-size: 12px;
}

.type-tag {
  font-size: 12px;
}

.permission-tips {
  margin-bottom: 16px;
}
</style>
