import request from '@/utils/request'
import type { ApiResponse, PageQuery, PageResult, Id } from '@/types/api'

/**
 * 站点设置 API（站点档案 + 站点员工）。
 *
 * 后端：/api/v1/biz-community（单表 CRUD，走 common/actions 泛型）、
 *       /api/v1/biz-region/options（省市区县乡镇四级区域下拉）、
 *       /api/v1/biz-staff（sys_user 的受限视图）。
 *
 * 注意两处与常规 CRUD 不同的契约：
 *  1. 站点的 PUT 必须把 id 放进 body —— 泛型 Update 是从 ToModel().Id 取主键的，
 *     路径参数不参与，漏传会得到「无权更新该数据」。
 *  2. 员工的 password 留空表示不修改密码；新增时必填且不少于 6 位。
 */

/** 站点行（对应 Go models.BizCommunity） */
export interface CommunityItem {
  id?: number
  name?: string
  /** 1 流动回收站 2 分拣站 3 回收站（口径对齐官方接口文档） */
  type?: number
  code?: string
  /** 后端是 *int，空值序列化成 null */
  points?: number | null
  provinceId?: string
  cityId?: string
  countyId?: string
  townId?: string
  provinceName?: string
  cityName?: string
  countyName?: string
  townName?: string
  /** 区域全称，省市区县乡镇拼成的一串 */
  region?: string
  district?: string
  address?: string
  lng?: number | null
  lat?: number | null
  contactName?: string
  contactPhone?: string
  status?: number | null
  remark?: string
  createdAt?: string
}

export interface CommunityQuery {
  name?: string
  type?: number
  provinceId?: string
  cityId?: string
  countyId?: string
  townId?: string
  status?: number
}

/** 新增/修改提交体（对应 Go dto.BizCommunityControl） */
export interface CommunityForm {
  id?: number
  name: string
  type?: number
  code?: string
  points?: number
  provinceId?: string
  cityId?: string
  countyId?: string
  townId?: string
  provinceName?: string
  cityName?: string
  countyName?: string
  townName?: string
  region?: string
  district?: string
  address?: string
  lng?: number
  lat?: number
  contactName?: string
  contactPhone?: string
  status?: number
  remark?: string
}

/** 录单联动用的下拉项 */
export interface CommunityOption {
  id?: number
  name?: string
  /** 站点类型：1 流动回收站 / 2 分拣站 / 3 回收站（回场结算只选分拣站） */
  type?: number
  district?: string
  address?: string
  lng?: number
  lat?: number
}

/** 区域下拉项（对应 Go dto.BizRegionOption） */
export interface RegionOption {
  id?: number
  parentId?: number
  /** 1 省 2 市 3 区县 4 乡镇 */
  level?: number
  name?: string
}

/**
 * 审核状态：0 待审核 / 1 已通过 / 2 已驳回。
 *
 * 只有微信自助注册的账号才会停在 0 或 2；后台手工创建的员工直接就是 1。
 */
export type StaffAuditStatus = 0 | 1 | 2

/** 员工行（对应 Go dto.BizStaffItem） */
export interface StaffItem {
  userId?: number
  username?: string
  /**
   * 员工编号（YG001），后台第一列展示它而不是 userId。
   *
   * user_id 是自增主键，删号会跳号；姓名又改成了选填，微信注册的账号没有名字。
   * 编号是唯一一个「短、稳定、人也能念」的标识，审核和派单都靠它对上人。
   */
  staffNo?: string
  nickName?: string
  /** 微信昵称：司机在小程序个人中心自助填写，与姓名并存（姓名优先） */
  wxNickName?: string
  phone?: string
  /** 0未知 1男 2女 */
  sex?: string
  roleName?: string
  /**
   * 角色标识（recycler / station_chief / station_admin …）。
   *
   * 具体取值由角色表决定，前端不再枚举：新增角色只要勾上「员工角色」
   * 就会出现在这里。
   */
  roleKey?: string
  /**
   * 该员工的角色是否需要绑定归属站点（来自 sys_role.need_station）。
   *
   * 站点列靠它决定「显示站点名」还是「全部站点」——不再判断
   * roleKey === 'station_admin'，换个角色名也不会失效。
   */
  needStation?: boolean
  /** 归属站点 id 列表（可多个） */
  stationIds?: number[]
  /** 归属站点名，列表页直接展示，不用再查站点表 */
  stationNames?: string[]
  status?: string
  remark?: string
  createdAt?: string
  /** 审核状态：0 待审核 / 1 已通过 / 2 已驳回 */
  auditStatus?: StaffAuditStatus
  /** 驳回原因，通过时为空 */
  auditRemark?: string
  /** 审核时间；未审核过为 null */
  auditAt?: string | null
  /** 是否由微信自助注册（只暴露布尔值，不暴露 openid 本身） */
  wxBound?: boolean
}

export interface StaffQuery {
  username?: string
  /** 员工编号（YG001）。微信注册的账号没有姓名，这是唯一能定位它的条件 */
  staffNo?: string
  nickName?: string
  phone?: string
  status?: string
  /** 按归属站点筛选；后端走 EXISTS 子句，不与分页重复计数 */
  stationId?: number
  /**
   * 审核状态筛选。
   *
   * 用字符串而不是 number：0（待审核）是合法取值，而列表组件把 undefined
   * 当作「不筛选」，numeric 0 在参数拼装时容易被当成空值丢掉，筛选会静默失效。
   */
  auditStatus?: string
}

/** 新增/修改提交体（对应 Go dto.BizStaffControl） */
export interface StaffForm {
  /** 员工编号：与登录账号合并，编辑时可改；留空表示由系统分配 */
  staffNo?: string
  username?: string
  /** 姓名选填：微信注册的账号没有昵称，留空时后台用员工编号识别 */
  nickName?: string
  /** 微信昵称：正常由司机自助填写，这里开放给管理员代填；代填不覆盖姓名 */
  wxNickName?: string
  phone?: string
  /** 0未知 1男 2女 */
  sex?: string
  password?: string
  status?: string
  remark?: string
  /** 归属站点 id 列表；覆盖式写入，传空数组表示清空归属 */
  stationIds?: number[]
  /**
   * 角色：recycler 回收员 / station_admin 站点管理员。
   *
   * 后端把「不传」和「传 recycler」当成两件事：新增不传按回收员处理，
   * 编辑不传表示不改角色。所以这里必须把当前值带上去，不能省略。
   */
  roleKey?: string
}

/** 站点分页 */
export function listCommunity(query: CommunityQuery & PageQuery) {
  return request<ApiResponse<PageResult<CommunityItem>>>({
    url: '/api/v1/biz-community',
    method: 'get',
    params: query
  })
}

/** 站点详情 */
export function getCommunity(id: Id) {
  return request<ApiResponse<CommunityItem>>({
    url: '/api/v1/biz-community/' + id,
    method: 'get'
  })
}

/** 新增站点 */
export function addCommunity(data: CommunityForm) {
  return request<ApiResponse<number>>({
    url: '/api/v1/biz-community',
    method: 'post',
    data
  })
}

/** 修改站点（id 必须在 body 里） */
export function updateCommunity(id: Id, data: CommunityForm) {
  return request<ApiResponse<number>>({
    url: '/api/v1/biz-community/' + id,
    method: 'put',
    data: { ...data, id }
  })
}

/** 删除站点（支持批量） */
export function delCommunity(ids: Id[]) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-community',
    method: 'delete',
    data: { ids }
  })
}

/** 启用中的站点下拉（录单联动） */
export function communityOptions() {
  return request<ApiResponse<CommunityOption[]>>({
    url: '/api/v1/biz-community/options',
    method: 'get'
  })
}

/**
 * 区域下拉：省 / 市 / 区县 / 乡镇四级。
 *
 * 省份传 level=1&parentId=0，下一级传 level 与上级的 id 作为 parentId。
 */
export function getRegionOptions(params: { level: number, parentId: number }) {
  return request<ApiResponse<RegionOption[]>>({
    url: '/api/v1/biz-region/options',
    method: 'get',
    params
  })
}

/** 员工角色下拉项：只含「可作员工角色且已启用」的角色，由后端角色表驱动 */
export interface StaffRoleOption {
  roleKey: string
  roleName: string
  needStation: boolean
}

/** 员工角色下拉 */
export function staffRoleOptions() {
  return request<ApiResponse<StaffRoleOption[]>>({
    url: '/api/v1/biz-staff/role-options',
    method: 'get'
  })
}

/** 员工分页 */
export function listStaff(query: StaffQuery & PageQuery) {
  return request<ApiResponse<PageResult<StaffItem>>>({
    url: '/api/v1/biz-staff',
    method: 'get',
    params: query
  })
}

/** 员工详情 */
export function getStaff(id: Id) {
  return request<ApiResponse<StaffItem>>({
    url: '/api/v1/biz-staff/' + id,
    method: 'get'
  })
}

/** 新增员工 */
export function addStaff(data: StaffForm) {
  return request<ApiResponse<StaffItem>>({
    url: '/api/v1/biz-staff',
    method: 'post',
    data
  })
}

/** 修改员工（password 留空表示不改密码） */
export function updateStaff(id: Id, data: StaffForm) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-staff/' + id,
    method: 'put',
    data
  })
}

/** 删除员工（有未完成作业单时后端会拒绝，需改为停用） */
export function delStaff(id: Id) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-staff/' + id,
    method: 'delete'
  })
}

/**
 * 批量删除员工。
 *
 * 与单删不同：后端对整批做校验——只要选中的人里有未完成作业单，
 * 整批拒绝（而不是只删掉没有作业单的那几个），避免用户以为删干净了。
 */
export function delStaffBatch(ids: Id[]) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-staff',
    method: 'delete',
    data: { ids }
  })
}

/** 切换员工状态：2 正常 / 1 停用 */
export function updateStaffStatus(id: Id, status: string) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-staff/' + id + '/status',
    method: 'put',
    data: { status }
  })
}

/**
 * 审核请求体（对应 Go dto.BizStaffAudit）。
 *
 * approve=true 时 stationIds 必填：派单下拉是从 biz_staff_station 取人的，
 * 不绑站点的回收员即使审核通过也永远派不到单。
 * approve=false 时 remark 必填，会原样返回给小程序端展示。
 */
export interface StaffAuditForm {
  approve: boolean
  stationIds?: number[]
  remark?: string
}

/** 审核微信自助注册的回收员账号 */
export function auditStaff(id: Id, data: StaffAuditForm) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-staff/' + id + '/audit',
    method: 'put',
    data
  })
}


/* ------------------------------------------------------------------ *
 * 地图选点（天地图）
 *
 * 坐标口径：geo-search / geo-reverse 的 lng/lat 都是**天地图坐标系
 * （CGCS2000 ≈ WGS84）**，而库里 biz_community.lng/lat 存的是 GCJ-02
 * （与小程序 wx.getLocation 同口径，附近站点按它算距离）。两者在上海一带
 * 相差约 500 米：入库前用 utils/coord 的 wgs84ToGcj02 转，回显地图前用
 * gcj02ToWgs84 转回去，漏了任何一边都会整体错位。
 * ------------------------------------------------------------------ */

export interface GeoPlace {
  name: string
  address: string
  lng: number
  lat: number
}

export interface GeoConfig {
  /** 浏览器端 tk；为空说明后台没配 extend.tianditu.browserKey，选点不可用 */
  tk: string
  enabled: boolean
  center: { lng: number, lat: number }
}

export interface GeoReverseResult {
  address: string
  district: string
  /** 乡镇/街道，用于校验坐标是否落在表单所选区域 */
  town: string
  adcode: string
  source: string
}

/** 地图选点配置（下发浏览器端 tk，服务端 tk 不会出现在响应里） */
export function getGeoConfig() {
  return request<ApiResponse<GeoConfig>>({
    url: '/api/v1/biz-community/geo-config',
    method: 'get'
  })
}

/** 按关键词搜地点；关键词建议拼上区县/乡镇，否则容易命中外地同名点 */
export function geoSearch(params: { keyword: string, bound?: string }) {
  return request<ApiResponse<GeoPlace[]>>({
    url: '/api/v1/biz-community/geo-search',
    method: 'get',
    params
  })
}

/** 坐标反查地址（lng/lat 传天地图坐标系 WGS84，不是 GCJ-02） */
export function geoReverse(lng: number, lat: number) {
  return request<ApiResponse<GeoReverseResult>>({
    url: '/api/v1/biz-community/geo-reverse',
    method: 'get',
    params: { lng, lat }
  })
}

/** 绑定码（对应 Go service.StaffBindQR） */
export interface StaffBindQR {
  /** 一次性凭证，写在小程序码里 */
  scene: string
  /** 图片的 base64，不含 data URI 前缀 */
  imageBase64: string
  /** 图片真实类型（微信实测返回 image/jpeg） */
  imageMime: string
  /** 过期时间（ISO） */
  expireAt: string
}

/** 生成微信绑定码：15 分钟内一次有效，员工扫码完成绑定 */
export function createStaffBindQR(id: Id) {
  return request<ApiResponse<StaffBindQR>>({
    url: '/api/v1/biz-staff/' + id + '/bind-qrcode',
    method: 'post'
  })
}

/** 解绑微信：清空 openid，员工改回账号 / 手机号 + 密码登录 */
export function unbindStaffWechat(id: Id) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-staff/' + id + '/unbind-wechat',
    method: 'post'
  })
}

/** 查询微信绑定状态：绑定弹窗轮询用 */
export function getStaffWxBindStatus(id: Id) {
  return request<ApiResponse<{ bound: boolean }>>({
    url: '/api/v1/biz-staff/' + id + '/wx-bind-status',
    method: 'get'
  })
}

