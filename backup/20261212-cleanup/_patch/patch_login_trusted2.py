# -*- coding: utf-8 -*-
import io
import sys

W = "/home/hp/go-admin/web/src/"


def patch(path, pairs):
    s = io.open(path, encoding="utf-8").read()
    for old, new in pairs:
        if old not in s:
            print("NO MATCH in", path)
            print(old[:150])
            sys.exit(1)
        s = s.replace(old, new, 1)
    io.open(path, "w", encoding="utf-8").write(s)
    print("patched", path)


# ── 常量 + 样式 ────────────────────────────────────────────────────────
patch(W + "views/login/index.vue", [(
    """import { version } from '../../../package.json'""",
    """import { version } from '../../../package.json'

/**
 * 本机信任令牌在 localStorage 里的键。
 *
 * 刻意不复用 token 的键：那一个是会话令牌，退出登录会被清掉；本机信任
 * 要跨退出登录存活，两者生命周期不同。
 */
const DEVICE_STORAGE_KEY = 'trusted-login-device'""",
), (
    """.captcha-img { width: 100%; height: 100%; object-fit: cover; }""",
    """.captcha-img { width: 100%; height: 100%; object-fit: cover; }

// 「记住本机」勾选框。贴住验证码行下方，负边距抵消 el-form-item 的默认间距，
// 免得表单被撑长、登录按钮掉到折线以下。
.remember-row {
  margin: -6px 0 14px;

  :deep(.el-checkbox__label) {
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }
}

// 受信设备提示条：替代整块验证码的位置。
.trusted-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 14px;
  padding: 9px 12px;
  border: 1px solid var(--el-color-primary-light-7);
  border-radius: 8px;
  background: var(--el-color-primary-light-9);
  font-size: 13px;
  color: var(--el-text-color-secondary);

  &__icon {
    flex-shrink: 0;
    color: var(--el-color-primary);
  }

  &__text {
    flex: 1;
    min-width: 0;
  }

  &__undo {
    flex-shrink: 0;
    padding: 0;
    border: none;
    background: none;
    font-size: 13px;
    color: var(--el-color-primary);
    cursor: pointer;
    text-decoration: underline;

    &:hover { filter: brightness(1.12); }
  }
}""",
)])

# ── i18n ───────────────────────────────────────────────────────────────
patch(W + "lang/zh-CN/login.ts", [(
    """  forgotPassword: '忘记密码请联系系统管理员重置',""",
    """  forgotPassword: '忘记密码请联系系统管理员重置',
  rememberDevice: '记住本机（下次免验证码）',
  trustedTip: '本机已受信，无需输入验证码',
  forgetDevice: '不再记住',
  forgetDeviceDone: '已取消本机信任',""",
)])

patch(W + "lang/en-US/login.ts", [(
    """  forgotPassword: 'Contact the system administrator to reset your password',""",
    """  forgotPassword: 'Contact the system administrator to reset your password',
  rememberDevice: 'Remember this browser (skip captcha)',
  trustedTip: 'This browser is trusted — no captcha needed',
  forgetDevice: 'Stop trusting',
  forgetDeviceDone: 'This browser is no longer trusted',""",
)])

print("ok")
