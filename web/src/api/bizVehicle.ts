import request from '@/utils/request'
import type { ApiResponse, Id, PageQuery, PageResult } from '@/types/api'

/**
 * 车辆档案 API（只增不改）：
 *   - GET    /api/v1/biz-vehicle              分页列表（含停用）
 *   - GET    /api/v1/biz-vehicle/options      启用车辆下拉
 *   - POST   /api/v1/biz-vehicle              新增车辆
 *   - PUT    /api/v1/biz-vehicle/:id/status   启用/停用
 *   - DELETE /api/v1/biz-vehicle/:id          删除未被回收单引用的车辆
 *   - POST   /api/v1/biz-vehicle/upload       车辆照片上传（≤500KB，最多 2 张）
 */
export interface VehicleItem {
  id?: number
  plateNo?: string
  /** 后端 decimal 以字符串返回 */
  tareWeight?: string | number
  photos?: string[]
  status?: number
  remark?: string
  createdAt?: string
  updatedAt?: string
}

export interface VehicleQuery {
  plateNo?: string
  status?: number
}

export interface VehicleCreate {
  plateNo: string
  tareWeight: string | number
  photos?: string[]
  remark?: string
}

export interface VehicleOption {
  id?: number
  plateNo?: string
  tareWeight?: string | number
  photos?: string[]
}

export function listVehicles(query: VehicleQuery & PageQuery) {
  return request<ApiResponse<PageResult<VehicleItem>>>({
    url: '/api/v1/biz-vehicle',
    method: 'get',
    params: query
  })
}

export function vehicleOptions() {
  return request<ApiResponse<VehicleOption[]>>({
    url: '/api/v1/biz-vehicle/options',
    method: 'get'
  })
}

export function addVehicle(data: VehicleCreate) {
  return request<ApiResponse<VehicleItem>>({
    url: '/api/v1/biz-vehicle',
    method: 'post',
    data
  })
}

export function updateVehicleStatus(id: Id, status: number) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-vehicle/' + id + '/status',
    method: 'put',
    data: { status }
  })
}

export function deleteVehicle(id: Id) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-vehicle/' + id,
    method: 'delete'
  })
}

/** 车辆照片上传：后端硬校验 ≤500KB、最多 2 张，返回通用 FileResponse */
export function uploadVehiclePhoto(file: File | Blob) {
  const fd = new FormData()
  fd.append('file', file, file instanceof File ? file.name : 'vehicle.jpg')
  return request<ApiResponse<{ path?: string; fullPath?: string; full_path?: string }>>({
    url: '/api/v1/biz-vehicle/upload',
    method: 'post',
    data: fd
  })
}
