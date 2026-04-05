<template>
  <div class="operation-log">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>操作日志</span>
          <el-button type="danger" @click="handleClear" :loading="clearLoading">
            清空日志
          </el-button>
        </div>
      </template>

      <!-- 搜索栏 -->
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="用户名">
          <el-input v-model="searchForm.username" placeholder="请输入用户名" clearable style="width: 150px" />
        </el-form-item>
        <el-form-item label="操作模块">
          <el-select v-model="searchForm.module" placeholder="请选择模块" clearable style="width: 150px">
            <el-option v-for="item in moduleOptions" :key="item" :label="item" :value="item" />
          </el-select>
        </el-form-item>
        <el-form-item label="操作类型">
          <el-select v-model="searchForm.action" placeholder="请选择类型" clearable style="width: 150px">
            <el-option v-for="item in actionOptions" :key="item" :label="item" :value="item" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="请选择状态" clearable style="width: 120px">
            <el-option label="成功" :value="1" />
            <el-option label="失败" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item label="时间范围">
          <el-date-picker
            v-model="dateRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 380px"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 批量操作 -->
      <div class="batch-operation">
        <el-button type="danger" :disabled="selectedIds.length === 0" @click="handleBatchDelete">
          批量删除
        </el-button>
        <span v-if="selectedIds.length > 0" class="selected-count">
          已选择 {{ selectedIds.length }} 条
        </span>
      </div>

      <!-- 表格 -->
      <el-table
        :data="tableData"
        v-loading="loading"
        style="width: 100%"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="操作用户" width="120">
          <template #default="{ row }">
            {{ row.username || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="module" label="操作模块" width="120">
          <template #default="{ row }">
            {{ row.module || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="action" label="操作类型" width="120">
          <template #default="{ row }">
            {{ row.action || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="description" label="操作描述" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.description || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="request_method" label="请求方式" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.request_method" :type="getMethodType(row.request_method)">
              {{ row.request_method }}
            </el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="ip" label="IP地址" width="140">
          <template #default="{ row }">
            {{ row.ip || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="execute_time" label="执行时间" width="100">
          <template #default="{ row }">
            <span v-if="row.execute_time">{{ row.execute_time }}ms</span>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="操作时间" width="180" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleView(row)">查看</el-button>
            <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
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

    <!-- 详情对话框 -->
    <el-dialog title="日志详情" v-model="dialogVisible" width="700px">
      <el-descriptions :column="2" border v-if="currentLog">
        <el-descriptions-item label="ID">{{ currentLog.id }}</el-descriptions-item>
        <el-descriptions-item label="操作用户">{{ currentLog.username || '-' }}</el-descriptions-item>
        <el-descriptions-item label="操作模块">{{ currentLog.module || '-' }}</el-descriptions-item>
        <el-descriptions-item label="操作类型">{{ currentLog.action || '-' }}</el-descriptions-item>
        <el-descriptions-item label="操作描述" :span="2">{{ currentLog.description || '-' }}</el-descriptions-item>
        <el-descriptions-item label="请求方式">
          <el-tag v-if="currentLog.request_method" :type="getMethodType(currentLog.request_method)">
            {{ currentLog.request_method }}
          </el-tag>
          <span v-else>-</span>
        </el-descriptions-item>
        <el-descriptions-item label="请求URL">{{ currentLog.request_url || '-' }}</el-descriptions-item>
        <el-descriptions-item label="IP地址">{{ currentLog.ip || '-' }}</el-descriptions-item>
        <el-descriptions-item label="IP归属地">{{ currentLog.ip_location || '-' }}</el-descriptions-item>
        <el-descriptions-item label="执行时间">
          <span v-if="currentLog.execute_time">{{ currentLog.execute_time }}ms</span>
          <span v-else>-</span>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="currentLog.status === 1 ? 'success' : 'danger'">
            {{ currentLog.status === 1 ? '成功' : '失败' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="操作时间" :span="2">{{ currentLog.created_at }}</el-descriptions-item>
        <el-descriptions-item label="请求参数" :span="2">
          <pre class="json-content">{{ formatJson(currentLog.request_params) }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="响应数据" :span="2">
          <pre class="json-content">{{ formatJson(currentLog.response_data) }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="错误信息" :span="2" v-if="currentLog.error_msg">
          <pre class="error-content">{{ currentLog.error_msg }}</pre>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getOperationLogList,
  deleteOperationLog,
  batchDeleteOperationLogs,
  clearOperationLogs,
  getOperationLogOptions,
} from '@/api'
import type { OperationLog, OperationLogQueryParams } from '@/api'

// 搜索表单
const searchForm = reactive({
  username: '',
  module: '',
  action: '',
  status: undefined as number | undefined,
})

// 日期范围
const dateRange = ref<[string, string] | null>(null)

// 表格数据
const loading = ref(false)
const tableData = ref<OperationLog[]>([])
const pagination = reactive({
  page: 1,
  page_size: 10,
  total: 0,
})

// 选项数据
const moduleOptions = ref<string[]>([])
const actionOptions = ref<string[]>([])

// 选中项
const selectedIds = ref<number[]>([])

// 详情对话框
const dialogVisible = ref(false)
const currentLog = ref<OperationLog | null>(null)

// 清空加载状态
const clearLoading = ref(false)

// 获取日志列表
const fetchLogList = async () => {
  loading.value = true
  try {
    const params: OperationLogQueryParams = {
      page: pagination.page,
      page_size: pagination.page_size,
    }

    if (searchForm.username) params.username = searchForm.username
    if (searchForm.module) params.module = searchForm.module
    if (searchForm.action) params.action = searchForm.action
    if (searchForm.status !== undefined) params.status = searchForm.status
    if (dateRange.value) {
      params.start_time = dateRange.value[0]
      params.end_time = dateRange.value[1]
    }

    const data = await getOperationLogList(params)
    tableData.value = data.list
    pagination.total = data.total
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '获取日志列表失败')
  } finally {
    loading.value = false
  }
}

// 获取筛选选项
const fetchOptions = async () => {
  try {
    const data = await getOperationLogOptions()
    moduleOptions.value = data.modules
    actionOptions.value = data.actions
  } catch (error) {
    console.error('获取筛选选项失败', error)
  }
}

// 搜索
const handleSearch = () => {
  pagination.page = 1
  fetchLogList()
}

// 重置
const handleReset = () => {
  searchForm.username = ''
  searchForm.module = ''
  searchForm.action = ''
  searchForm.status = undefined
  dateRange.value = null
  pagination.page = 1
  fetchLogList()
}

// 分页
const handlePageChange = (page: number) => {
  pagination.page = page
  fetchLogList()
}

const handleSizeChange = (size: number) => {
  pagination.page_size = size
  pagination.page = 1
  fetchLogList()
}

// 选择变化
const handleSelectionChange = (selection: OperationLog[]) => {
  selectedIds.value = selection.map((item) => item.id)
}

// 查看详情
const handleView = (row: OperationLog) => {
  currentLog.value = row
  dialogVisible.value = true
}

// 删除
const handleDelete = async (row: OperationLog) => {
  try {
    await ElMessageBox.confirm('确定要删除该日志吗？', '提示', {
      type: 'warning',
    })
    await deleteOperationLog(row.id)
    ElMessage.success('删除成功')
    fetchLogList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '删除失败')
    }
  }
}

// 批量删除
const handleBatchDelete = async () => {
  if (selectedIds.value.length === 0) return

  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${selectedIds.value.length} 条日志吗？`, '提示', {
      type: 'warning',
    })
    await batchDeleteOperationLogs(selectedIds.value)
    ElMessage.success('批量删除成功')
    selectedIds.value = []
    fetchLogList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '批量删除失败')
    }
  }
}

// 清空日志
const handleClear = async () => {
  try {
    await ElMessageBox.confirm('确定要清空所有日志吗？此操作不可恢复！', '警告', {
      type: 'warning',
      confirmButtonClass: 'el-button--danger',
    })
    clearLoading.value = true
    await clearOperationLogs()
    ElMessage.success('清空成功')
    fetchLogList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '清空失败')
    }
  } finally {
    clearLoading.value = false
  }
}

// 获取请求方法样式
const getMethodType = (method: string) => {
  const types: Record<string, string> = {
    GET: 'success',
    POST: 'primary',
    PUT: 'warning',
    DELETE: 'danger',
    PATCH: 'info',
  }
  return types[method?.toUpperCase()] || 'info'
}

// 格式化JSON
const formatJson = (jsonStr?: string) => {
  if (!jsonStr) return '-'
  try {
    return JSON.stringify(JSON.parse(jsonStr), null, 2)
  } catch {
    return jsonStr
  }
}

onMounted(() => {
  fetchLogList()
  fetchOptions()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-form {
  margin-bottom: 20px;
}

.batch-operation {
  margin-bottom: 16px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.selected-count {
  color: #606266;
  font-size: 14px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.json-content {
  margin: 0;
  padding: 12px;
  background-color: #f5f7fa;
  border-radius: 4px;
  font-family: 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 300px;
  overflow-y: auto;
}

.error-content {
  margin: 0;
  padding: 12px;
  background-color: #fef0f0;
  color: #f56c6c;
  border-radius: 4px;
  font-family: 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 200px;
  overflow-y: auto;
}
</style>
