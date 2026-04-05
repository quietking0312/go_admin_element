import request from '@/utils/request'
import type { ApiResponse, PageResponse, OperationLog, OperationLogQueryParams, OperationLogOptions } from './types'

// 获取操作日志列表
export const getOperationLogList = (params: OperationLogQueryParams): Promise<PageResponse<OperationLog>> => {
  return request({
    url: '/api/v1/logs/list',
    method: 'get',
    params,
  })
}

// 获取操作日志详情
export const getOperationLogById = (id: number): Promise<OperationLog> => {
  return request({
    url: `/api/v1/logs/${id}`,
    method: 'get',
  })
}

// 删除操作日志
export const deleteOperationLog = (id: number): Promise<void> => {
  return request({
    url: `/api/v1/logs/${id}`,
    method: 'delete',
  })
}

// 批量删除操作日志
export const batchDeleteOperationLogs = (ids: number[]): Promise<void> => {
  return request({
    url: '/api/v1/logs/batch',
    method: 'delete',
    data: { ids },
  })
}

// 清空操作日志
export const clearOperationLogs = (): Promise<void> => {
  return request({
    url: '/api/v1/logs/clear',
    method: 'delete',
  })
}

// 获取筛选选项
export const getOperationLogOptions = (): Promise<OperationLogOptions> => {
  return request({
    url: '/api/v1/logs/options',
    method: 'get',
  })
}
