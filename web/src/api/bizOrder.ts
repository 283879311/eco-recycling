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
  staffId?: number
  status?: number
  source?: number
  planAddress?: string
  appointTime?: string
  pointCount?: number
  createdAt?: string
  createBy?: number
  /** 回收人员姓名（sys_user 昵称，空则用户名） */
  staffName?: string
  /** 收货站点：打卡选中的站点名去重、顿号分隔 */
  stationNames?: string
  /** 收货区域：打卡站点的四级区域全称去重 */
  stationRegions?: string
  /** 首条打卡地址（planAddress 为空时的收货地址兜底） */
  loadAddress?: string
  /** 现场图片：JSON 数组字符串，需前端 parse */
  images?: string
  /**
   * 收运现场图片合集：一单多现场后，把所有现场（回收人员打卡 + 后台补录）的图片
   * 去重合并成 JSON 数组字符串。老单没有现场记录时后端回退 images。
   */
  loadImages?: string
  /** 总重量（新单为货物净重 netWeight 的同步值）kg，选填 */
  totalWeight?: number | null
  /** 车辆与重量拆分：新单必有，历史单为空 */
  vehicleId?: number | null
  plateNoSnapshot?: string | null
  tareWeightSnapshot?: number | null
  grossWeight?: number | null
  netWeight?: number | null
  /** 货物描述（货名顿号分隔） */
  goodsDesc?: string
  /** 备注 */
  remark?: string
}

export interface BizOrderQuery {
  orderNo?: string
  staffId?: number
  status?: number
  source?: number
  beginTime?: string
  endTime?: string
  /** 区域四级 + 站点筛选：回收单无区域字段，后端按「打卡站点落在所选区域」过滤 */
  provinceId?: string
  cityId?: string
  countyId?: string
  townId?: string
  stationId?: number
}

/** 收运现场：一个回收单可以有多个现场，每个现场一组补拍图片 */
export interface OrderSiteInput {
  /** 收运站点 ID（biz_community.id） */
  stationId?: number
  /** 收运地址，留空时后端按站点档案回填 */
  address?: string
  /** 该现场补拍图片（/static/uploadfile/...），最多 6 张 */
  images: string[]
  remark?: string
}

/** 回场结算：回到分拣站后补拍图片 + 整车总毛重，后端按车辆自重算净重 */
export interface OrderSettleInput {
  /** 回场分拣站 ID（biz_community.type=2） */
  stationId?: number
  address?: string
  /** 回场图片，最多 6 张 */
  images: string[]
  /** 整车总毛重 kg，必须大于 0 且大于车辆自重 */
  grossWeight: number
  remark?: string
}

/** 录单/编辑表单（对应 Go dto.CreateOrderReq / dto.UpdateOrderReq） */
export interface BizOrderForm {
  id?: number
  staffId?: number
  source?: number
  /** 录单初始状态：10 等待装车（默认）/ 30 已完成 / 90 已取消 */
  status?: number
  /** 使用车辆（biz_vehicle.id）：录单/编辑必选 */
  vehicleId?: number
  planAddress?: string
  /** 选小区后回填；不选则为空，由回收人员现场定位 */
  planLng?: number
  planLat?: number
  appointTime?: string
  goodsDesc?: string
  remark?: string
  /** 现场图片 URL（/static/uploadfile/...），后端存 JSON 数组 */
  images?: string[]
  /** 总重量 kg，选填 */
  totalWeight?: number | null
  /** 收运现场（可多个）：提交后整体替换后台补录的现场，回收人员打卡现场不受影响 */
  sites?: OrderSiteInput[]
  /** 回场结算，选填；填了回收单即为已完成 */
  settle?: OrderSettleInput
  /** 编辑回填用：该单已有的现场记录（含回收人员打卡的，只读展示） */
  existingLoads?: BizOrderLoadRecord[]
  /** 编辑回填用：回场记录是否存在（存在则回场区展示已填值） */
  hasSettle?: boolean
}

/** 收运现场记录（对应 Go models.BizOrderLoadRecord） */
export interface BizOrderLoadRecord {
  id?: number
  orderId?: number
  pointSeq?: number
  photos?: string[] | null
  address?: string
  stationId?: number
  stationName?: string
  /** 1 后台补录 / 2 回收人员上报 */
  dataSource?: number
  remark?: string
  goodsList?: GoodsItem[]
}

/** 回场结算记录（对应 Go models.BizOrderSettleRecord） */
export interface BizOrderSettleRecord {
  id?: number
  orderId?: number
  photos?: string[] | null
  address?: string
  stationId?: number
  stationName?: string
  /** 货物净重（total_weight 同步存净重） */
  totalWeight?: string
  vehicleId?: number | null
  plateNo?: string | null
  tareWeight?: string | null
  grossWeight?: string | null
  netWeight?: string | null
  dataSource?: number
  remark?: string
}

export interface StaffOption {
  userId?: number
  username?: string
  nickName?: string
  /** 微信昵称（回收人员自助填）。姓名空时用它，不再退回 username */
  wxNickName?: string
  staffNo?: string
}

export interface GoodsItem {
  goodsName?: string
  categoryId?: number
}

/** 回溯时间线事件（对应 Go dto.TraceEvent） */
export interface BizTraceEvent {
  kind?: string
  at?: string
  recordId?: number
  pointSeq?: number
  photos?: string[]
  address?: string
  /** 该次回收对应的站点名：现场为收运站点，结算为回场分拣站 */
  stationName?: string
  goodsList?: GoodsItem[]
  totalWeight?: string
  dataSource?: number
  remark?: string
  /** 打卡坐标（GCJ-02，与系统内所有坐标口径一致）；后台补录的记录没有 */
  lng?: number | null
  lat?: number | null
  /**
   * 客户端上报的定位精度（米）。坐标有值而这里为空说明老客户端没上报；
   * 数值越大坐标越不可信，时间线据此给「偏差大」提示。
   */
  accuracy?: number | null
}

export interface BizTraceResp {
  /** 单据主表：复用列表行的类型定义（字段一致） */
  order?: BizOrderItem
  /** 回收员名称（昵称，为空回退用户名） */
  staffName?: string
  loads?: BizOrderLoadRecord[]
  settle?: BizOrderSettleRecord | null
  timeline?: BizTraceEvent[]
  /**
   * 老单兼容：该单还没有任何现场记录时，后端用「回收员归属站点 + 原地址/图片」
   * 预填的一行现场，编辑弹窗直接带出。
   */
  defaultSites?: OrderSiteInput[]
}

export interface BizWeightStat {
  staffId?: number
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
}

/** 台账分页（GET /api/v1/biz-order） */
export function listBizOrder(query: BizOrderQuery & PageQuery) {
  return request<ApiResponse<PageResult<BizOrderItem>>>({
    url: '/api/v1/biz-order',
    method: 'get',
    params: query
  })
}

/** 回收人员下拉（站点员工名单；可选按站点过滤） */
export function listStaffOptions(keyword: string, stationId?: number) {
  return request<ApiResponse<StaffOption[]>>({
    url: '/api/v1/biz-order/staff-options',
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

/**
 * 回场结算：列表里直接补录「分拣站 + 图片 + 总重量」。
 * 成功后后端会把回收单置为已完成并同步主表总重量。
 */
export function settleBizOrder(id: number, data: OrderSettleInput) {
  return request<ApiResponse<null>>({
    url: `/api/v1/biz-order/${id}/settle`,
    method: 'put',
    data
  })
}

/** 硬删除：仅全局管理员可用，ids 逗号分隔走 query */export function delBizOrder(ids: Id[]) {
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

/** 统计汇总（总重 / 货物 / 区域三口径） */
export function getBizStatSummary() {
  return request<ApiResponse<BizStatResp>>({
    url: '/api/v1/biz-stat/summary',
    method: 'get'
  })
}

/** 后台首页业务看板（对应 Go dto.DashboardOverviewResp） */
export interface BizDashboardOverview {
  orderTotal: number
  todayOrders: number
  weekOrders: number
  netWeightTotal: number
  todayNetWeight: number
  grossWeightTotal: number
  settledTrips: number
  avgNetWeight: number
  activeOrders: number
  pendingAuditStaff: number
  monthlyTrend: { month: string; netWeight: number; trips: number }[]
  ranking: { name: string; netWeight: number; trips: number }[]
}

/** 首页业务看板：回收单量 / 净重 / 车次 / 回收员排行 */
export function getBizDashboard() {
  return request<ApiResponse<BizDashboardOverview>>({
    url: '/api/v1/biz-stat/dashboard',
    method: 'get'
  })
}
