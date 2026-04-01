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
      <el-tree
        ref="treeRef"
        :data="menuTree"
        show-checkbox
        node-key="id"
        :props="{ label: 'menu_name', children: 'children' }"
        default-expand-all
      />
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

// 获取菜单树
const fetchMenuTree = async () => {
  try {
    const data = await getMenuTree()
    menuTree.value = data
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
  
  try {
    const menus = await getRoleMenus(row.id)
    const menuIds = menus.map((m: Menu) => m.id)
    
    await fetchMenuTree()
    
    // 等待 DOM 更新后设置选中
    setTimeout(() => {
      treeRef.value?.setCheckedKeys(menuIds)
    }, 100)
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '获取角色权限失败')
  }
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

// 提交权限
const handlePermissionSubmit = async () => {
  permissionLoading.value = true
  try {
    const checkedKeys = treeRef.value?.getCheckedKeys() || []
    const halfCheckedKeys = treeRef.value?.getHalfCheckedKeys() || []
    const menuIds = [...checkedKeys, ...halfCheckedKeys]
    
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
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
