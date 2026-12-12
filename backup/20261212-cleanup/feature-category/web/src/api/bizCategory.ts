import request from '@/utils/request'
import type { ApiResponse, Id } from '@/types/api'

/**
 * 货物分类设置 API（分类树 + 服务类型）。
 *
 * 后端：/api/v1/biz-goods-category（分类树，整棵树一次返回，不分页）、
 *       /api/v1/biz-goods-service-type（服务类型，运营自己增删改）。
 *
 * 字段名与官方接口文档 /category/lists 的出参保持一致：
 * id / pid / lev / name / image / jifen / price / type / is_modify / children。
 */

/** 计算方式（官方 type）：{1:积分/kg; 2:积分/次; 3:金额/kg; 4:金额/次} */
export const GOODS_CALC_TYPE = {
  POINTS_PER_KG: 1,
  POINTS_PER_TIME: 2,
  MONEY_PER_KG: 3,
  MONEY_PER_TIME: 4
} as const

/** 是否允许修改价格或积分（官方 is_modify）：{1:允许修改; 2:不许修改} */
export const GOODS_IS_MODIFY = {
  ALLOW: 1,
  DENY: 2
} as const

/** 分类树节点 */
export interface GoodsCategoryNode {
  id?: number
  /** 上级分类 id，0 表示顶级 */
  pid?: number
  /** 层级，顶级为 1，最多三级 */
  lev?: number
  name?: string
  image?: string
  /** 服务类型 id；null 表示未归类 */
  serviceTypeId?: number | null
  /** 服务类型名，后端顺带返回，省得前端再查一次 */
  serviceTypeName?: string
  /** 计算方式，取值见 GOODS_CALC_TYPE */
  type?: number
  jifen?: number
  price?: number
  /** 是否允许修改价格或积分，取值见 GOODS_IS_MODIFY */
  isModify?: number
  status?: number
  sort?: number
  remark?: string
  children?: GoodsCategoryNode[]
}

/** 分类树筛选条件 */
export interface GoodsCategoryQuery {
  name?: string
  serviceTypeId?: number
  type?: number
  status?: number
}

/** 新增/修改提交体 */
export interface GoodsCategoryForm {
  id?: number
  name: string
  pid?: number
  image?: string
  serviceTypeId?: number | null
  type?: number
  jifen?: number
  price?: number
  isModify?: number
  status?: number
  sort?: number
  remark?: string
}

/** 服务类型 */
export interface GoodsServiceTypeItem {
  id?: number
  name?: string
  sort?: number
  status?: number
}

/** 服务类型提交体 */
export interface GoodsServiceTypeForm {
  id?: number
  name: string
  sort?: number
  status?: number
}

/** 分类树：整棵树一次返回，不分页 */
export function listGoodsCategoryTree(query: GoodsCategoryQuery) {
  return request<ApiResponse<GoodsCategoryNode[]>>({
    url: '/api/v1/biz-goods-category/tree',
    method: 'get',
    params: query
  })
}

/** 新增分类 */
export function addGoodsCategory(data: GoodsCategoryForm) {
  return request<ApiResponse<number>>({
    url: '/api/v1/biz-goods-category',
    method: 'post',
    data
  })
}

/** 修改分类（id 必须在 body 里） */
export function updateGoodsCategory(id: Id, data: GoodsCategoryForm) {
  return request<ApiResponse<number>>({
    url: '/api/v1/biz-goods-category/' + id,
    method: 'put',
    data: { ...data, id }
  })
}

/** 删除分类（支持批量；选中项里有子分类时整批拒绝） */
export function delGoodsCategory(ids: Id[]) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-goods-category',
    method: 'delete',
    data: { ids }
  })
}

/** 服务类型列表（含停用） */
export function listGoodsServiceType() {
  return request<ApiResponse<GoodsServiceTypeItem[]>>({
    url: '/api/v1/biz-goods-service-type',
    method: 'get'
  })
}

/** 新增服务类型 */
export function addGoodsServiceType(data: GoodsServiceTypeForm) {
  return request<ApiResponse<number>>({
    url: '/api/v1/biz-goods-service-type',
    method: 'post',
    data
  })
}

/** 修改服务类型 */
export function updateGoodsServiceType(id: Id, data: GoodsServiceTypeForm) {
  return request<ApiResponse<number>>({
    url: '/api/v1/biz-goods-service-type/' + id,
    method: 'put',
    data: { ...data, id }
  })
}

/** 删除服务类型 */
export function delGoodsServiceType(id: Id) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-goods-service-type/' + id,
    method: 'delete'
  })
}
