# -*- coding: utf-8 -*-
import io
import sys

P = "/home/hp/go-admin/web/src/views/login/index.vue"
s = io.open(P, encoding="utf-8").read()

pairs = [
    # $message 依赖全局挂载，本项目是本地导入风格；显式导入更稳
    (
        """import { getCodeImg, checkTrustedDevice, issueTrustedDevice, revokeTrustedDevice } from '@/api/login'""",
        """import { ElMessage } from 'element-plus'
import { getCodeImg, checkTrustedDevice, issueTrustedDevice, revokeTrustedDevice } from '@/api/login'""",
    ),
    (
        """      if (token) revokeTrustedDevice(token).catch(() => {})
      this.$message.success(this.$t('login.forgetDeviceDone'))""",
        """      if (token) revokeTrustedDevice(token).catch(() => {})
      ElMessage.success(this.$t('login.forgetDeviceDone'))""",
    ),
    # 清空后不要留下「验证码不能为空」的红字：那不是用户要处理的问题，
    # 顶上已经告诉过他「验证码错误」了
    (
        """            this.loginForm.code = ''
            this.getCode()
            this.$nextTick(() => {""",
        """            this.loginForm.code = ''
            if (this.$refs.loginForm) this.$refs.loginForm.clearValidate('code')
            this.getCode()
            this.$nextTick(() => {""",
    ),
]

for old, new in pairs:
    if old not in s:
        print("NO MATCH:", old[:80])
        sys.exit(1)
    s = s.replace(old, new, 1)

io.open(P, "w", encoding="utf-8").write(s)
print("ok")
