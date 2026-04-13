import { http } from '@/utils/request'
import request from '@/utils/request'

// 获取 Demo 列表
export function getDemoList(params: {
  page?: number
  pageSize?: number
  keyword?: string
  status?: string
}) {
  return http.get<{
    list: any[]
    total: number
    page: number
    pageSize: number
  }>('/api/v1/demo/list', { params })
}

// 导出 Excel
export function exportDemoExcel(params: {
  keyword?: string
  status?: string
}) {
  return request.get('/api/v1/demo/export', {
    params,
    responseType: 'blob'
  })
}

// 上传文件
export function uploadDemoFile(data: FormData) {
  return http.post<{
    url: string
    name: string
    size: number
  }>('/api/v1/demo/upload', data, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

// 更新数据
export function updateDemoItem(id: number, data: any) {
  return http.put(`/api/v1/demo/${id}`, data)
}

// 删除数据
export function deleteDemoItem(id: number) {
  return http.delete(`/api/v1/demo/${id}`)
}
