<template>
  <div class="demo-container">
    <el-card class="search-card">
      <template #header>
        <span>搜索条件</span>
      </template>
      <el-form :model="searchForm" inline>
        <el-form-item label="关键词">
          <el-input v-model="searchForm.keyword" placeholder="请输入关键词" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="请选择状态" clearable>
            <el-option label="启用" value="1" />
            <el-option label="禁用" value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>数据列表</span>
          <div>
            <el-button type="success" @click="handleRichEditor" style="margin-right: 10px">
              富文本编辑
            </el-button>
            <el-button type="warning" @click="handleExport" :loading="exportLoading" style="margin-right: 10px">
              导出 Excel
            </el-button>
            <el-button type="primary" @click="handleUpload">文件上传</el-button>
          </div>
        </div>
      </template>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column type="index" label="序号" width="60" align="center" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="名称" min-width="150" />
        <el-table-column prop="email" label="邮箱" min-width="180" />
        <el-table-column prop="phone" label="电话" width="130" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createTime" label="创建时间" width="180" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="handleEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- 富文本编辑弹窗 -->
    <el-dialog v-model="richEditorVisible" title="富文本编辑" width="900px">
      <el-form :model="richEditorForm" label-width="80px">
        <el-form-item label="标题">
          <el-input v-model="richEditorForm.title" placeholder="请输入标题" />
        </el-form-item>
        <el-form-item label="内容">
          <RichEditor
            ref="richEditorRef"
            v-model="richEditorForm.content"
            placeholder="请输入内容..."
            height="400px"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="richEditorVisible = false">取消</el-button>
        <el-button @click="handlePreview">预览 HTML</el-button>
        <el-button type="primary" @click="handleSaveContent" :loading="saveLoading">
          保存
        </el-button>
      </template>
    </el-dialog>

    <!-- 内容预览弹窗 -->
    <el-dialog v-model="previewVisible" title="内容预览" width="700px">
      <div class="preview-content" v-html="richEditorForm.content"></div>
      <template #footer>
        <el-button @click="previewVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 文件上传弹窗 -->
    <el-dialog v-model="uploadVisible" title="文件上传" width="500px">
      <el-form :model="uploadForm" label-width="80px">
        <el-form-item label="文件名称">
          <el-input v-model="uploadForm.name" placeholder="请输入文件名称" />
        </el-form-item>
        <el-form-item label="文件类型">
          <el-select v-model="uploadForm.type" placeholder="请选择文件类型">
            <el-option label="图片" value="image" />
            <el-option label="文档" value="document" />
            <el-option label="视频" value="video" />
          </el-select>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="uploadForm.description" type="textarea" rows="3" placeholder="请输入描述" />
        </el-form-item>
        <el-form-item label="上传文件">
          <el-upload
            ref="uploadRef"
            action="/api/v1/demo/upload"
            :auto-upload="false"
            :on-change="handleFileChange"
            :on-success="handleUploadSuccess"
            :on-error="handleUploadError"
            :limit="1"
          >
            <el-button type="primary">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">
                支持上传 jpg/png/pdf 文件，且不超过 10MB
              </div>
            </template>
          </el-upload>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="uploadVisible = false">取消</el-button>
        <el-button type="primary" @click="submitUpload" :loading="uploadLoading">上传</el-button>
      </template>
    </el-dialog>

    <!-- 编辑弹窗 -->
    <el-dialog v-model="editVisible" title="编辑" width="500px">
      <el-form :model="editForm" label-width="80px" :rules="editRules" ref="editFormRef">
        <el-form-item label="名称" prop="name">
          <el-input v-model="editForm.name" placeholder="请输入名称" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="editForm.email" placeholder="请输入邮箱" />
        </el-form-item>
        <el-form-item label="电话" prop="phone">
          <el-input v-model="editForm.phone" placeholder="请输入电话" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="editForm.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" @click="submitEdit" :loading="editLoading">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, UploadInstance } from 'element-plus'
import { getDemoList, exportDemoExcel, uploadDemoFile, updateDemoItem, deleteDemoItem } from '@/api/demo'
import RichEditor from '@/components/RichEditor/index.vue'

// 搜索表单
const searchForm = reactive({
  keyword: '',
  status: ''
})

// 表格数据
const tableData = ref<any[]>([])
const loading = ref(false)

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

// 富文本编辑弹窗
const richEditorVisible = ref(false)
const richEditorRef = ref<InstanceType<typeof RichEditor>>()
const richEditorForm = reactive({
  title: '',
  content: '<p>欢迎使用 <b>富文本编辑器</b>！</p><p>这是一段示例内容。</p>'
})
const saveLoading = ref(false)
const previewVisible = ref(false)

// 上传弹窗
const uploadVisible = ref(false)
const uploadLoading = ref(false)
const uploadRef = ref<UploadInstance>()
const uploadForm = reactive({
  name: '',
  type: '',
  description: '',
  file: null as File | null
})

// 导出加载
const exportLoading = ref(false)

// 编辑弹窗
const editVisible = ref(false)
const editLoading = ref(false)
const editFormRef = ref<FormInstance>()
const editForm = reactive({
  id: 0,
  name: '',
  email: '',
  phone: '',
  status: 1
})
const editRules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  email: [{ required: true, message: '请输入邮箱', trigger: 'blur' }],
  phone: [{ required: true, message: '请输入电话', trigger: 'blur' }]
}

// 获取列表数据
const fetchData = async () => {
  loading.value = true
  try {
    const res = await getDemoList({
      page: pagination.page,
      pageSize: pagination.pageSize,
      keyword: searchForm.keyword,
      status: searchForm.status
    })
    tableData.value = res.list
    pagination.total = res.total
  } catch (error) {
    console.error('获取数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索
const handleSearch = () => {
  pagination.page = 1
  fetchData()
}

// 重置
const handleReset = () => {
  searchForm.keyword = ''
  searchForm.status = ''
  pagination.page = 1
  fetchData()
}

// 页码变化
const handlePageChange = (page: number) => {
  pagination.page = page
  fetchData()
}

// 每页条数变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  pagination.page = 1
  fetchData()
}

// 打开富文本编辑弹窗
const handleRichEditor = () => {
  richEditorVisible.value = true
  richEditorForm.title = ''
  richEditorForm.content = '<p>欢迎使用 <b>富文本编辑器</b>！</p><p>这是一段示例内容。</p>'
}

// 预览 HTML
const handlePreview = () => {
  previewVisible.value = true
}

// 保存富文本内容
const handleSaveContent = async () => {
  if (!richEditorForm.title) {
    ElMessage.warning('请输入标题')
    return
  }
  
  saveLoading.value = true
  try {
    // 这里可以调用 API 保存富文本内容
    const htmlContent = richEditorRef.value?.getHtml()
    const textContent = richEditorRef.value?.getText()
    
    console.log('标题:', richEditorForm.title)
    console.log('HTML 内容:', htmlContent)
    console.log('纯文本内容:', textContent)
    
    ElMessage.success('保存成功')
    richEditorVisible.value = false
  } catch (error) {
    console.error('保存失败:', error)
  } finally {
    saveLoading.value = false
  }
}

// 导出 Excel
const handleExport = async () => {
  exportLoading.value = true
  try {
    const res = await exportDemoExcel({
      keyword: searchForm.keyword,
      status: searchForm.status
    })

    // 从响应头获取文件名，或使用默认文件名
    const contentDisposition = res.headers['content-disposition']
    let filename = 'demo_data.xlsx'
    if (contentDisposition) {
      const match = contentDisposition.match(/filename=([^;]+)/)
      if (match) {
        filename = decodeURIComponent(match[1])
      }
    }

    // 创建 Blob 并下载
    const blob = new Blob([res.data], {
      type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
    })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)

    ElMessage.success('导出成功')
  } catch (error) {
    console.error('导出失败:', error)
    ElMessage.error('导出失败')
  } finally {
    exportLoading.value = false
  }
}

// 打开上传弹窗
const handleUpload = () => {
  uploadVisible.value = true
  uploadForm.name = ''
  uploadForm.type = ''
  uploadForm.description = ''
  uploadForm.file = null
}

// 文件选择变化
const handleFileChange = (file: any) => {
  uploadForm.file = file.raw
}

// 提交上传
const submitUpload = async () => {
  if (!uploadForm.file) {
    ElMessage.warning('请选择文件')
    return
  }
  
  uploadLoading.value = true
  try {
    const formData = new FormData()
    formData.append('file', uploadForm.file)
    formData.append('name', uploadForm.name)
    formData.append('type', uploadForm.type)
    formData.append('description', uploadForm.description)
    
    await uploadDemoFile(formData)
    ElMessage.success('上传成功')
    uploadVisible.value = false
    fetchData()
  } catch (error) {
    console.error('上传失败:', error)
  } finally {
    uploadLoading.value = false
  }
}

// 上传成功
const handleUploadSuccess = () => {
  ElMessage.success('文件上传成功')
}

// 上传失败
const handleUploadError = () => {
  ElMessage.error('文件上传失败')
}

// 编辑
const handleEdit = (row: any) => {
  editForm.id = row.id
  editForm.name = row.name
  editForm.email = row.email
  editForm.phone = row.phone
  editForm.status = row.status
  editVisible.value = true
}

// 提交编辑
const submitEdit = async () => {
  if (!editFormRef.value) return
  
  await editFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    editLoading.value = true
    try {
      await updateDemoItem(editForm.id, editForm)
      ElMessage.success('保存成功')
      editVisible.value = false
      fetchData()
    } catch (error) {
      console.error('保存失败:', error)
    } finally {
      editLoading.value = false
    }
  })
}

// 删除
const handleDelete = (row: any) => {
  ElMessageBox.confirm('确认删除该数据吗？', '提示', {
    confirmButtonText: '确认',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await deleteDemoItem(row.id)
      ElMessage.success('删除成功')
      fetchData()
    } catch (error) {
      console.error('删除失败:', error)
    }
  })
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped lang="scss">
.demo-container {
  padding: 20px;

  .search-card {
    margin-bottom: 20px;
  }

  .preview-content {
    padding: 20px;
    border: 1px solid #dcdfe6;
    border-radius: 4px;
    background-color: #f5f7fa;
    min-height: 200px;
    max-height: 400px;
    overflow-y: auto;
    white-space: pre-wrap; // 保留空格和换行
  }
}
</style>
