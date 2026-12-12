#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""后台前端：员工页展示「微信昵称」，派单下拉按「昵称（工号）」显示。

后端已经把人员展示口径统一成「姓名 → 微信昵称 → 工号 → 未填姓名」，
前端这几处要把新字段接进来，否则司机自助填的昵称在后台看不到。
"""
import io
import sys

ROOT = '/home/hp/go-admin/web/src'
CHANGED = []


def patch(rel, pairs):
    path = f'{ROOT}/{rel}'
    with io.open(path, encoding='utf-8') as f:
        src = f.read()
    for old, new, label in pairs:
        if new in src and old not in src:
            print(f'  - {rel}: [{label}] 已是目标状态，跳过')
            continue
        if old not in src:
            print(f'!! {rel}: [{label}] 未匹配，未做任何修改')
            sys.exit(1)
        src = src.replace(old, new, 1)
        print(f'  + {rel}: [{label}]')
    with io.open(path, 'w', encoding='utf-8') as f:
        f.write(src)
    CHANGED.append(rel)


# ------------------------------------------------------------ 1. 接口类型
patch('api/bizSetting.ts', [(
    '''  staffNo?: string
  nickName?: string
  phone?: string
  /** 0未知 1男 2女 */
  sex?: string''',
    '''  staffNo?: string
  nickName?: string
  /** 微信昵称：司机在小程序个人中心自助填写，与姓名并存（姓名优先） */
  wxNickName?: string
  phone?: string
  /** 0未知 1男 2女 */
  sex?: string''',
    'StaffItem 加微信昵称',
), (
    '''  /** 姓名选填：微信注册的账号没有昵称，留空时后台用员工编号识别 */
  nickName?: string
  phone?: string''',
    '''  /** 姓名选填：微信注册的账号没有昵称，留空时后台用员工编号识别 */
  nickName?: string
  /** 微信昵称：正常由司机自助填写，这里开放给管理员代填；代填不覆盖姓名 */
  wxNickName?: string
  phone?: string''',
    'StaffForm 加微信昵称',
)])

patch('api/bizOrder.ts', [(
    '''export interface DriverOption {
  userId?: number
  username?: string
  nickName?: string
}''',
    '''export interface DriverOption {
  userId?: number
  username?: string
  nickName?: string
  /** 微信昵称（司机自助填）。姓名空时用它，不再退回 username */
  wxNickName?: string
  staffNo?: string
}''',
    'DriverOption 加字段',
)])

# ------------------------------------------------------------ 2. 员工列表页
patch('views/biz/staff/index.vue', [(
    '''    <el-table-column :label="$t('biz.staff.nickName')" min-width="100">
      <template #default="{ row }">
        <span :class="{ 'staff-empty': !row.nickName }">{{ row.nickName || '—' }}</span>
      </template>
    </el-table-column>''',
    '''    <el-table-column :label="$t('biz.staff.nickName')" min-width="100">
      <template #default="{ row }">
        <span :class="{ 'staff-empty': !row.nickName }">{{ row.nickName || '—' }}</span>
      </template>
    </el-table-column>
    <!--
      微信昵称单独一列，不并进姓名：两者是并存字段，姓名由管理员维护、
      昵称由司机自助填写。列宽小一些，它是辅助信息，不承担认人的职责。
    -->
    <el-table-column :label="$t('biz.staff.wxNickName')" min-width="110" show-overflow-tooltip>
      <template #default="{ row }">
        <span :class="{ 'staff-empty': !row.wxNickName }">{{ row.wxNickName || '—' }}</span>
      </template>
    </el-table-column>''',
    '列表加微信昵称列',
), (
    '''        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.nickName')" prop="nickName">
            <el-input
              v-model="form.model.nickName"
              :placeholder="$t('biz.staff.nickNamePlaceholder')"
            />
          </el-form-item>
        </el-col>
      </el-row>''',
    '''        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.nickName')" prop="nickName">
            <el-input
              v-model="form.model.nickName"
              :placeholder="$t('biz.staff.nickNamePlaceholder')"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <!-- 正常由司机在小程序个人中心自己填，这里是管理员代填的入口 -->
          <el-form-item :label="$t('biz.staff.wxNickName')" prop="wxNickName">
            <el-input
              v-model="form.model.wxNickName"
              :placeholder="$t('biz.staff.wxNickNamePlaceholder')"
              maxlength="32"
              show-word-limit
            />
          </el-form-item>
        </el-col>
      </el-row>''',
    '表单加微信昵称输入',
), (
    '''  staffNo: string
  username: string
  nickName: string
  phone: string''',
    '''  staffNo: string
  username: string
  nickName: string
  wxNickName: string
  phone: string''',
    '表单模型类型',
), (
    '''  staffNo: row?.staffNo ?? '',
  username: row?.username ?? '',
  nickName: row?.nickName ?? '',
  phone: row?.phone ?? '',''',
    '''  staffNo: row?.staffNo ?? '',
  username: row?.username ?? '',
  nickName: row?.nickName ?? '',
  wxNickName: row?.wxNickName ?? '',
  phone: row?.phone ?? '',''',
    'toForm',
), (
    '''  nickName: form.model.nickName.trim(),
  phone: form.model.phone.trim(),''',
    '''  nickName: form.model.nickName.trim(),
  wxNickName: form.model.wxNickName.trim(),
  phone: form.model.phone.trim(),''',
    'buildPayload',
), (
    '''    staffNo: '',
    username: '',
    nickName: '',
    phone: '',
    sex: '0',''',
    '''    staffNo: '',
    username: '',
    nickName: '',
    wxNickName: '',
    phone: '',
    sex: '0',''',
    'defaultModel',
)])

# --------------------------------------------------------- 3. 派单下拉文案
patch('views/biz/order/form.vue', [(
    '''            :label="item.nickName ? item.username + ' / ' + item.nickName : item.username"''',
    '''            :label="driverLabel(item)"''',
    '下拉 label 改函数',
), (
    '''const driverOptions = ref<DriverOption[]>([])''',
    '''const driverOptions = ref<DriverOption[]>([])

/**
 * 派单下拉里的人员名：姓名 → 微信昵称 → 员工编号，与后台各列表口径一致。
 *
 * 不拿 username 兜底：微信注册账号的 username 是 "wx_"+openid，下拉里显示
 * 一长串 openid，派单的人根本不知道自己选的是谁。
 */
function driverLabel(item: DriverOption) {
  const name = item.nickName || item.wxNickName || item.staffNo || '未填姓名'
  // 已经有姓名/昵称时把工号放括号里，方便和员工列表、审核页对号
  return item.staffNo && name !== item.staffNo ? `${name}（${item.staffNo}）` : name
}''',
    'driverLabel 函数',
)])

# ---------------------------------------------------------------- 4. 文案
patch('lang/zh-CN/biz.ts', [(
    "    nickNamePlaceholder: '选填',",
    "    nickNamePlaceholder: '选填',\n    wxNickName: '微信昵称',\n    wxNickNamePlaceholder: '司机在小程序个人中心填写的昵称，可代填',",
    'zh 微信昵称',
)])

patch('lang/en-US/biz.ts', [(
    "    nickNamePlaceholder: 'Optional',",
    "    nickNamePlaceholder: 'Optional',\n    wxNickName: 'WeChat nickname',\n    wxNickNamePlaceholder: 'Filled by the driver in the mini program profile; admins may fill it in',",
    'en 微信昵称',
)])

print('\n改动文件：')
for f in CHANGED:
    print('  -', f)
