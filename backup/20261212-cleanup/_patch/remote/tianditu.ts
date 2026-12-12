/**
 * 天地图 JS API 的按需加载
 * ------------------------------------------------------------------
 * 这个脚本内部用 document.write 注入子脚本，但实测在页面 load 完成后动态插入
 * 是安全的（不会清空文档），所以按需加载而不是放进 index.html——否则首页会被
 * 一个只在弹窗里用到外网资源拖慢，断网时还会一直等超时。
 *
 * Promise 存在模块级变量里：多个弹窗共用同一次加载，不会重复插 script。
 * 地图选点弹窗和回溯页的位置预览弹窗都走这里，避免两份逻辑各自漂移。
 */
import { getGeoConfig } from '@/api/bizSetting'

let scriptPromise: Promise<void> | null = null

/** 加载失败的类型，调用方据此给出不同的可操作提示 */
export type TiandituFailReason =
  /** 后端没配 extend.tianditu.browserKey */
  | 'NO_KEY'
  /** 后端配置都拿不到（服务异常 / 跨域 / 网络） */
  | 'CONFIG'
  /** 脚本插进去了但没加载起来（一般是被墙、断网或 tk 非法） */
  | 'SCRIPT'

export class TiandituError extends Error {
  reason: TiandituFailReason
  constructor(reason: TiandituFailReason, message: string) {
    super(message)
    this.name = 'TiandituError'
    this.reason = reason
  }
}

function injectScript(tk: string): Promise<void> {
  return new Promise<void>((resolve, reject) => {
    const script = document.createElement('script')
    script.src = `https://api.tianditu.gov.cn/api?v=4.0&tk=${tk}`
    script.async = true
    script.onload = () => resolve()
    script.onerror = () => {
      // 允许下次重试：网络恢复后不必刷新整个页面
      scriptPromise = null
      reject(new Error('天地图脚本加载失败'))
    }
    document.head.appendChild(script)
  })
}

/**
 * 确保天地图 JS API 可用。
 * 已加载过直接返回；否则先取浏览器端 tk 再插脚本。
 */
export async function ensureTianditu(): Promise<void> {
  if ((window as any).T) return

  let cfg: { enabled?: boolean, tk?: string } | undefined
  try {
    const res = await getGeoConfig()
    cfg = res.data
  } catch {
    throw new TiandituError('CONFIG', '读不到地图配置，请检查后端服务是否正常')
  }
  if (!cfg?.enabled || !cfg?.tk) {
    throw new TiandituError('NO_KEY', '后台尚未配置天地图浏览器端密钥（extend.tianditu.browserKey）')
  }

  if (!scriptPromise) {
    scriptPromise = injectScript(cfg.tk)
  }
  try {
    await scriptPromise
  } catch {
    throw new TiandituError('SCRIPT', '天地图加载失败，请检查网络能否访问 api.tianditu.gov.cn')
  }
}

/** 把 ensureTianditu 抛出的异常翻成能直接显示给用户的一句话 */
export function tiandituFailText(err: unknown): string {
  if (err instanceof TiandituError) return err.message
  return '地图加载失败，请稍后重试'
}
