import request from '@/utils/request'
import type { ApiResponse, PageQuery, PageResult, Id } from '@/types/api'

/**
 * 大件垃圾清运业务 API（方案 §4.5 / §6）。
 *
 * 注意：阶段 1 生成的 src/api/admin/biz-order.ts 指向旧 CRUD，
 * 真实后台端接口统一在 /api/v1/biz-order、/api/v1/biz-stat 下（kebab-case）。
 * 本文件是后台五模块的唯一封装入口，不要复用生成文件。
 */

/** 回收单列表行（对应 Go dto.AdminOrderItem） */
export interface BizOrderItem {
  id?: number
  orderNo?: string
  driverId?: number
  status?: number
  source?: number
  planAddress?: string
  appointTime?: string
  pointCount?: number
  createdAt?: string
  createBy?: number
  /** 回收人员姓名（sys_user 昵称，空则用户名） */
  driverName?: string
  /** 收货站点：打卡选中的站点名去重、顿号分隔 */
  stationNames?: string
  /** 收货区域：打卡站点的四级区域全称去重 */
  stationRegions?: string
  /** 首条打卡地址（planAddress 为空时的收货地址兜底） */
  loadAddress?: string
  /** 现场图片：JSON 数组字符串，需前端 parse */
  images?: string
  /** 总重量 kg，选填 */
  totalWeight?: number | null
}

export interface BizOrderQuery {
  orderNo?: string
  driverId?: number
  status?: number
  source?: number
  beginTime?: string
  endTime?: string
  /** 区域四级 + 站点筛选：订单无区域字段，后端按「打卡站点落在所选区域」过滤 */
  provinceId?: string
  cityId?: string
  countyId?: string
  townId?: string
  stationId?: number
}

/** 录单/编辑表单（对应 Go dto.CreateOrderReq / dto.UpdateOrderReq） */
export interface BizOrderForm {
  id?: number
  driverId?: number
  source?: number
  /** 录单初始状态：10 等待装车（默认）/ 30 已完成 / 90 已取消 */
  status?: number
  planAddress?: string
  /** 选小区后回填；不选则为空，由司机现场定位 */
  planLng?: number
  planLat?: number
  appointTime?: string
  goodsDesc?: string
  remark?: string
  /** 现场图片 URL（/static/uploadfile/...），后端存 JSON 数组 */
  images?: string[]
  /** 总重量 kg，选填 */
  totalWeight?: number | null
}

export interface DriverOption {
  userId?: number
  username?: string
  nickName?: string
}

export interface GoodsItem {
  goodsName?: string
  categoryId?: number
}

/** 补录装车（对应 Go dto.AdminLoadReq） */
export interface BizSupplyLoadForm {
  driverId?: number
  orderId?: number
  goodsList?: GoodsItem[]
  photos?: string[]
  address?: string
  district?: string
  adcode?: string
  lng?: number
  lat?: number
  clientTime?: string
  remark?: string
}

/** 补录回场（对应 Go dto.AdminSettleReq） */
export interface BizSupplySettleForm {
  driverId?: number
  orderId?: number
  totalWeight?: string
  photos?: string[]
  address?: string
  lng?: number
  lat?: number
  clientTime?: string
  remark?: string
}

/** 回溯时间线事件（对应 Go dto.TraceEvent） */
export interface BizTraceEvent {
  kind?: string
  at?: string
  recordId?: number
  pointSeq?: number
  photos?: string[]
  address?: string
  goodsList?: GoodsItem[]
  totalWeight?: string
  dataSource?: number
  remark?: string
}

export interface BizTraceResp {
  order?: Record<string, unknown>
  loads?: unknown[]
  settle?: unknown
  timeline?: BizTraceEvent[]
}

export interface BizWeightStat {
  driverId?: number
  day?: string
  source?: number
  totalKg?: string
  trips?: number
}

export interface BizGoodsStat {
  goodsName?: string
  categoryId?: number
  times?: number
}

export interface BizDistrictStat {
  district?: string
  adcode?: string
  points?: number
  trips?: number
}

export interface BizStatResp {
  weight?: BizWeightStat[]
  goods?: BizGoodsStat[]
  district?: BizDistrictStat[]
  auditLag?: { id?: number, lagMin?: number }[]
}

/** 台账分页（GET /api/v1/biz-order） */
export function listBizOrder(query: BizOrderQuery & PageQuery) {
  return request<ApiResponse<PageResult<BizOrderItem>>>({
    url: '/api/v1/biz-order',
    method: 'get',
    params: query
  })
}

/** 司机下拉（站点员工名单；可选按站点过滤） */
export function listDriverOptions(keyword: string, stationId?: number) {
  return request<ApiResponse<DriverOption[]>>({
    url: '/api/v1/biz-order/driver-options',
    method: 'get',
    params: { keyword, stationId }
  })
}

/** 录单图片上传：走通用上传接口（服务端存 static/uploadfile/），返回 { path, full_path } */
export function uploadOrderImage(file: File | Blob) {
  const fd = new FormData()
  fd.append('file', file, file instanceof File ? file.name : 'photo.jpg')
  return request<ApiResponse<{ path: string; fullPath: string }>>({
    url: '/api/v1/public/uploadFile',
    method: 'post',
    data: fd
  })
}

/** 录单 */
export function addBizOrder(data: BizOrderForm) {
  return request<ApiResponse<BizOrderItem>>({
    url: '/api/v1/biz-order',
    method: 'post',
    data
  })
}

// 手动改状态：四个状态（10/20/30/90）自由互改
export function updateOrderStatus(id: number, status: number) {
  return request<ApiResponse<null>>({
    url: `/api/v1/biz-order/${id}/status`,
    method: 'put',
    data: { status }
  })
}

/** 编辑回收单：详情取回溯接口的 order，提交走 PUT /:id */
export function getBizOrder(id: Id) {
  return request<ApiResponse<BizTraceResp>>({
    url: `/api/v1/biz-order/${id}`,
    method: 'get'
  })
}

export function updateBizOrder(id: number, data: BizOrderForm) {
  return request<ApiResponse<null>>({
    url: `/api/v1/biz-order/${id}`,
    method: 'put',
    data
  })
}

/** 硬删除：仅全局管理员可用，ids 逗号分隔走 query */
export function delBizOrder(ids: Id[]) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-order',
    method: 'delete',
    params: { ids: ids.join(',') }
  })
}

/** 回溯：单据 + 时间线 */
export function getBizOrderTrace(id: Id) {
  return request<ApiResponse<BizTraceResp>>({
    url: '/api/v1/biz-order/' + id + '/trace',
    method: 'get'
  })
}

/** 补录装车 */
export function addBizSupplyLoad(data: BizSupplyLoadForm) {
  return request<ApiResponse<unknown>>({
    url: '/api/v1/biz-order/load-record',
    method: 'post',
    data
  })
}

/** 补录回场 */
export function addBizSupplySettle(data: BizSupplySettleForm) {
  return request<ApiResponse<unknown>>({
    url: '/api/v1/biz-order/settle-record',
    method: 'post',
    data
  })
}

/** 统计汇总（三口径 + 补录时间差） */
export function getBizStatSummary() {
  return request<ApiResponse<BizStatResp>>({
    url: '/api/v1/biz-stat/summary',
    method: 'get'
  })
}
