import request from '@/utils/request'
import type { ApiResponse } from '@/types/api'
import type { AppInfo } from '@/stores/system'

/** Endpoints reachable before a session exists. */

/** Captcha image, as a data URI, plus the id to send back with it. */
export function getCodeImg() {
  return request<ApiResponse<{ id: string, data: string }>>({
    url: '/api/v1/captcha',
    method: 'get'
  })
}

/**
 * 本机信任令牌：登录成功后在「记住本机」勾选状态下签发，之后同一台机器
 * 可以跳过验证码。它不免密码，只免验证码。
 */
export function issueTrustedDevice() {
  return request<ApiResponse<{ token: string, expiresAt: string }>>({
    url: '/api/v1/login/device',
    method: 'post'
  })
}

/** 登录页渲染前问一次：这枚令牌还有效吗（决定要不要显示验证码）。 */
export function checkTrustedDevice(token: string) {
  return request<ApiResponse<{ trusted: boolean }>>({
    url: '/api/v1/login/device/trust',
    method: 'get',
    params: { token }
  })
}

/** 撤销本机信任，下次登录重新输验证码。 */
export function revokeTrustedDevice(token: string) {
  return request<ApiResponse<null>>({
    url: '/api/v1/login/device',
    method: 'delete',
    data: { token }
  })
}

/** Application branding. Deliberately outside the data-permission checks. */
export function getSetting() {
  return request<ApiResponse<AppInfo>>({
    url: '/api/v1/app-config',
    method: 'get'
  })
}
