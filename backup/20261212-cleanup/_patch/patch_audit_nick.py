# -*- coding: utf-8 -*-
"""
审核弹窗两处可读性修复（批次：昵称可见性 A+B）

A. 姓名回落微信昵称：微信注册的账号 nick_name 必空，管理员看不到人是谁。
B. 登录账号脱敏：username 存的是 wx_+openid，只留尾号 + tooltip 看全量。
"""
import datetime
import io
import os
import shutil
import sys

BASE = '/home/hp/go-admin'
STAMP = datetime.datetime.now().strftime('%Y%m%d-%H%M%S')


def patch(rel, pairs):
    path = os.path.join(BASE, rel)
    bak = path + '.bak-' + STAMP
    shutil.copy2(path, bak)
    s = io.open(path, encoding='utf-8').read()
    for old, new in pairs:
        cnt = s.count(old)
        if cnt != 1:
            print('FAIL %s: match=%d for %r' % (rel, cnt, old[:70]))
            sys.exit(1)
        s = s.replace(old, new)
    io.open(path, 'w', encoding='utf-8', newline='').write(s)
    print('OK %s  (bak: %s)' % (rel, os.path.basename(bak)))


# ---------------- audit.vue ----------------

OLD_NAME = """        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.nickName') }}</span>
          <span v-if="row.nickName" class="audit__value">{{ row.nickName }}</span>
          <span v-else class="audit__value audit__value--empty">{{ $t('biz.staff.auditNoName') }}</span>
        </div>"""

NEW_NAME = """        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.nickName') }}</span>
          <span v-if="row.nickName" class="audit__value">{{ row.nickName }}</span>
          <!--
            姓名由管理员维护，微信注册的账号一定为空；此时回落司机自助填写的
            微信昵称，否则审核员面对一条待审申请只能看到工号，认不出是谁。
            昵称后挂浅色小标，避免被当成已经核实过的真实姓名。
          -->
          <span v-else-if="row.wxNickName" class="audit__value">
            {{ row.wxNickName }}<span class="audit__tag">{{ $t('biz.staff.auditFromWxNick') }}</span>
          </span>
          <span v-else class="audit__value audit__value--empty">{{ $t('biz.staff.auditNoName') }}</span>
        </div>"""

OLD_USER = """        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.username') }}</span>
          <span class="audit__value">{{ row.username || '-' }}</span>
        </div>"""

NEW_USER = """        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.username') }}</span>
          <!--
            微信注册的 username 是 wx_+openid（近 30 位乱码），管理员既认不出
            也用不上；只留尾号做区分，完整值放 tooltip，需要排查时再复制。
          -->
          <el-tooltip v-if="isWxAccount" :content="row.username" placement="top">
            <span class="audit__value audit__value--wx">{{ wxAccountLabel }}</span>
          </el-tooltip>
          <span v-else class="audit__value">{{ row.username || '-' }}</span>
        </div>"""

OLD_COMPUTED = """const businessStations = computed(() => stationOptions.value.filter((item) => item.type !== 2))"""

NEW_COMPUTED = """const businessStations = computed(() => stationOptions.value.filter((item) => item.type !== 2))

/** 微信注册账号的 username 形如 wx_<openid>，原样展示对管理员等于一串乱码 */
const isWxAccount = computed(() => (row.value.username || '').startsWith('wx_'))

/** 只留尾号：同批次申请的前几位往往相同，尾号才有区分度 */
const wxAccountLabel = computed(() =>
  t('biz.staff.auditWxAccount', { tail: (row.value.username || '').slice(-4) })
)"""

OLD_STYLE = """.audit__value--warn {
  color: var(--el-color-danger);
}"""

NEW_STYLE = """.audit__value--warn {
  color: var(--el-color-danger);
}
/* 昵称小标：弱化处理，别让人以为这是核实过的姓名 */
.audit__tag {
  margin-left: 6px;
  padding: 0 5px;
  border-radius: 3px;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: 11px;
  vertical-align: 1px;
}
.audit__value--wx {
  font-family: Consolas, Menlo, monospace;
  letter-spacing: 0.3px;
}"""

patch('web/src/views/biz/staff/audit.vue', [
    (OLD_NAME, NEW_NAME),
    (OLD_USER, NEW_USER),
    (OLD_COMPUTED, NEW_COMPUTED),
    (OLD_STYLE, NEW_STYLE),
])

# ---------------- i18n ----------------

patch('web/src/lang/zh-CN/biz.ts', [
    ("    auditNoName: '未填写',",
     "    auditNoName: '未填写',\n"
     "    auditFromWxNick: '微信昵称',\n"
     "    auditWxAccount: '微信账号（尾号 {tail}）',"),
])

patch('web/src/lang/en-US/biz.ts', [
    ("    auditNoName: 'Not provided',",
     "    auditNoName: 'Not provided',\n"
     "    auditFromWxNick: 'WeChat nickname',\n"
     "    auditWxAccount: 'WeChat account (…{tail})',"),
])

print('done')
