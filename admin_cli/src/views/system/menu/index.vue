<template>
  <div class="menu-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.menu') }}</span>
          <el-button type="primary" @click="handleAdd">{{ t('common.add') }}</el-button>
        </div>
      </template>
      
      <!-- 表格 -->
      <el-table :data="tableData" v-loading="loading" style="width: 100%" row-key="id" default-expand-all>
        <el-table-column prop="menu_name" label="菜单名称" width="180" />
        <el-table-column prop="menu_type" label="类型" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.menu_type === 1" type="info">目录</el-tag>
            <el-tag v-else-if="row.menu_type === 2" type="success">菜单</el-tag>
            <el-tag v-else type="warning">按钮</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="icon" label="图标" width="80">
          <template #default="{ row }">
            <el-icon v-if="row.icon"><component :is="row.icon" /></el-icon>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="path" label="路由路径" />
        <el-table-column prop="permission" label="权限标识" />
        <el-table-column prop="sort_order" label="排序" width="80" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleAddChild(row)">添加子项</el-button>
            <el-button type="primary" link @click="handleEdit(row)">{{ t('common.edit') }}</el-button>
            <el-button type="danger" link @click="handleDelete(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    
    <!-- 新增/编辑对话框 -->
    <el-dialog :title="dialogTitle" v-model="dialogVisible" width="600px">
      <el-form :model="form" :rules="formRules" ref="formRef" label-width="100px">
        <el-form-item label="上级菜单">
          <el-tree-select
            v-model="form.parent_id"
            :data="menuTree"
            :props="{ label: 'menu_name', value: 'id', children: 'children' }"
            clearable
            placeholder="不选则为顶级菜单"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="菜单类型" prop="menu_type">
          <el-radio-group v-model="form.menu_type">
            <el-radio :label="1">目录</el-radio>
            <el-radio :label="2">菜单</el-radio>
            <el-radio :label="3">按钮</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="菜单名称" prop="menu_name">
          <el-input v-model="form.menu_name" />
        </el-form-item>
        <el-form-item label="菜单编码">
          <el-input v-model="form.menu_code" placeholder="用于权限控制" />
        </el-form-item>
        <el-form-item label="图标" v-if="form.menu_type !== 3">
          <el-input v-model="form.icon" placeholder="Element Plus 图标名" />
        </el-form-item>
        <el-form-item label="路由路径" v-if="form.menu_type !== 3">
          <el-input v-model="form.path" placeholder="如: /system/user" />
        </el-form-item>
        <el-form-item label="组件路径" v-if="form.menu_type === 2">
          <el-input v-model="form.component" placeholder="如: views/system/user/index" />
        </el-form-item>
        <el-form-item label="权限标识" v-if="form.menu_type === 2 || form.menu_type === 3">
          <el-input v-model="form.permission" placeholder="如: user:add" />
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
        <el-form-item label="是否隐藏" v-if="form.menu_type !== 3">
          <el-radio-group v-model="form.is_hidden">
            <el-radio :label="0">显示</el-radio>
            <el-radio :label="1">隐藏</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="缓存页面" v-if="form.menu_type === 2">
          <el-radio-group v-model="form.keep_alive">
            <el-radio :label="0">否</el-radio>
            <el-radio :label="1">是</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitLoading">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { getMenuTree, createMenu, updateMenu, deleteMenu } from '@/api/menu'
import type { Menu } from '@/api'

const { t } = useI18n()

// 表格数据
const loading = ref(false)
const tableData = ref<Menu[]>([])
const menuTree = ref<Menu[]>([])

// 对话框
const dialogVisible = ref(false)
const dialogTitle = ref('')
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()

const form = reactive({
  id: 0,
  parent_id: 0,
  menu_name: '',
  menu_code: '',
  path: '',
  component: '',
  icon: '',
  menu_type: 1,
  permission: '',
  sort_order: 0,
  status: 1,
  is_hidden: 0,
  is_external: 0,
  external_link: '',
  keep_alive: 0,
})

const formRules: FormRules = {
  menu_name: [{ required: true, message: '请输入菜单名称', trigger: 'blur' }],
  menu_type: [{ required: true, message: '请选择菜单类型', trigger: 'change' }],
}

// 获取菜单树
const fetchMenuTree = async () => {
  loading.value = true
  try {
    const data = await getMenuTree()
    tableData.value = data
    menuTree.value = data
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '获取菜单列表失败')
  } finally {
    loading.value = false
  }
}

// 新增
const handleAdd = () => {
  isEdit.value = false
  dialogTitle.value = '新增菜单'
  resetForm()
  dialogVisible.value = true
}

// 添加子项
const handleAddChild = (row: Menu) => {
  isEdit.value = false
  dialogTitle.value = '新增子菜单'
  resetForm()
  form.parent_id = row.id
  dialogVisible.value = true
}

// 编辑
const handleEdit = (row: Menu) => {
  isEdit.value = true
  dialogTitle.value = '编辑菜单'
  form.id = row.id
  form.parent_id = row.parent_id
  form.menu_name = row.menu_name
  form.menu_code = row.menu_code || ''
  form.path = row.path || ''
  form.component = row.component || ''
  form.icon = row.icon || ''
  form.menu_type = row.menu_type
  form.permission = row.permission || ''
  form.sort_order = row.sort_order
  form.status = row.status
  form.is_hidden = row.is_hidden
  form.is_external = row.is_external
  form.external_link = row.external_link || ''
  form.keep_alive = row.keep_alive
  dialogVisible.value = true
}

// 删除
const handleDelete = async (row: Menu) => {
  try {
    await ElMessageBox.confirm('确定要删除该菜单吗？子菜单也会被删除', '提示', {
      type: 'warning',
    })
    await deleteMenu(row.id)
    ElMessage.success('删除成功')
    fetchMenuTree()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '删除失败')
    }
  }
}

// 重置表单
const resetForm = () => {
  form.id = 0
  form.parent_id = 0
  form.menu_name = ''
  form.menu_code = ''
  form.path = ''
  form.component = ''
  form.icon = ''
  form.menu_type = 1
  form.permission = ''
  form.sort_order = 0
  form.status = 1
  form.is_hidden = 0
  form.is_external = 0
  form.external_link = ''
  form.keep_alive = 0
}

// 提交
const handleSubmit = async () => {
  await formRef.value?.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        const data = {
          parent_id: form.parent_id,
          menu_name: form.menu_name,
          menu_code: form.menu_code || undefined,
          path: form.path || undefined,
          component: form.component || undefined,
          icon: form.icon || undefined,
          menu_type: form.menu_type,
          permission: form.permission || undefined,
          sort_order: form.sort_order,
          status: form.status,
          is_hidden: form.is_hidden,
          is_external: form.is_external,
          external_link: form.external_link || undefined,
          keep_alive: form.keep_alive,
        }
        
        if (isEdit.value) {
          await updateMenu(form.id, data)
          ElMessage.success('更新成功')
        } else {
          await createMenu(data)
          ElMessage.success('创建成功')
        }
        dialogVisible.value = false
        fetchMenuTree()
      } catch (error: any) {
        ElMessage.error(error.response?.data?.message || (isEdit.value ? '更新失败' : '创建失败'))
      } finally {
        submitLoading.value = false
      }
    }
  })
}

onMounted(() => {
  fetchMenuTree()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
