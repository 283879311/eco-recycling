import { getBizOrderTrace } from '@/api/bizOrder'
import type { BizTraceResp } from '@/api/bizOrder'

/**
 * 回溯数据缓存（回收单列表展开行用）。
 *
 * 展开行关闭后会卸载，重新展开如果每次都请求接口，同一条回收单会被反复拉取。
 * 缓存放模块级：跨行、跨页共享，页面刷新或路由离开后自然释放。
 */
const cache = new Map<number, BizTraceResp>()

/** 取缓存；未命中返回 undefined。 */
export function getCachedTrace(id: number): BizTraceResp | undefined {
  return cache.get(id)
}

/** 写缓存。 */
export function setCachedTrace(id: number, data: BizTraceResp): void {
  cache.set(id, data)
}

/** 失效缓存：不传 id 清空全部。回收单被编辑/删除/改状态后调用。 */
export function invalidateTraceCache(id?: number): void {
  if (id === undefined) cache.clear()
  else cache.delete(id)
}

/** 取回溯数据（优先缓存）。失败返回 null，由调用方展示空态。 */
export async function loadTrace(id: number): Promise<BizTraceResp | null> {
  const hit = cache.get(id)
  if (hit) return hit

  try {
    const res = await getBizOrderTrace(id)
    const data = res.data || null
    if (data) cache.set(id, data)
    return data
  } catch {
    return null
  }
}
