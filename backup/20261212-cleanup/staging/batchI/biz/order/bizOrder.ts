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
  totalWeight?: string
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

/** 录单表单（对应 Go dto.CreateOrderReq） */
export interface BizOrderForm {
  driverId?: number
  source?: number
  planAddress?: string
  /** 选小区后回填；不选则为空，由司机现场定位 */
  planLng?: number
  planLat?: number
  appointTime?: string
  goodsDesc?: string
  remark?: string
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

/** 司机远程搜索（仅 driver 角色） */
export function listDriverOptions(keyword: string) {
  return request<ApiResponse<DriverOption[]>>({
    url: '/api/v1/biz-order/driver-options',
    method: 'get',
    params: { keyword }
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
