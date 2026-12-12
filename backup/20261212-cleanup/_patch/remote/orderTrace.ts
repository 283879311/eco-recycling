/**
 * 收运记录的公共判定
 * ------------------------------------------------------------------
 * 时间线行和地图标记都要回答两个同样的问题：这条记录有没有坐标、
 * 它在地图上的身份是什么。放在一处，避免两边算法漂移——一旦漂了，
 * 点「定位」会跳到别的点位上去，而这种错很难靠肉眼发现。
 */
import type { BizTraceEvent } from '@/api/bizOrder'

/** 有坐标且两个值都有效才算有定位（后台补录的记录 lng/lat 为空） */
export function hasCoord(e: BizTraceEvent): boolean {
  return e.lng != null && e.lat != null
    && Number.isFinite(Number(e.lng)) && Number.isFinite(Number(e.lat))
}

/**
 * 一条记录在时间线与地图之间的稳定标识。
 *
 * 不用 recordId：结算记录和装车记录在同一个时间线里，且后台补录可能没有 id；
 * kind + 点位序号 + 时间在同一单内足以唯一，两边各自算一次也能对得上。
 */
export function traceKey(e: BizTraceEvent): string {
  return [e.kind || '', e.pointSeq ?? '', e.at || ''].join('|')
}
