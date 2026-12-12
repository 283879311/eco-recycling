import io, sys

WEB = '/home/hp/go-admin/web/src/'
BACK = '/home/hp/go-admin/backend/app/biz/service/staff_service.go'


def patch(path, pairs):
    s = io.open(path, encoding='utf-8').read()
    for name, old, new in pairs:
        n = s.count(old)
        if n != 1:
            print('FAIL %s | %s matched %d' % (path.split('/')[-1], name, n))
            sys.exit(1)
        s = s.replace(old, new)
        print('ok %s | %s' % (path.split('/')[-1], name))
    io.open(path, 'w', encoding='utf-8').write(s)


# ---------- 1. 表单：加登录账号、重排列、禁自动填充 ----------
vue = WEB + 'views/biz/staff/index.vue'

pairs = []

# 1.1 编号说明：账号不再是「编号」唯一形态
pairs.append((
    'staffno-comment',
    '            <!-- 编号即登录账号：新增时由后端分配，编辑时可改 -->',
    '            <!-- 编号由后端分配：编辑时可改；改编号只同步「账号仍是编号」的登录账号 -->',
))

# 1.2 第一行：员工编号 | 登录账号，姓名下移
pairs.append((
    'row1-username',
    """            <div v-else class="staff-no-auto">{{ $t('biz.staff.staffNoAuto') }}</div>
          </el-form-item>
        </el-col>
        <el-col :span="12">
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
          <el-form-item :label="$t('biz.staff.wxNickName')" prop="wxNickName">""",
    """            <div v-else class="staff-no-auto">{{ $t('biz.staff.staffNoAuto') }}</div>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <!--
            登录账号选填：留空就用系统分配的员工编号登录，填了就按填的算。
            编辑时只读——账号是登录凭据，改了会让该员工手上的 token 与历史记录对不上，
            后端也明确忽略修改时传的 username。
          -->
          <el-form-item :label="$t('biz.staff.username')" prop="username">
            <el-input
              v-if="!form.isEdit"
              v-model="form.model.username"
              :placeholder="$t('biz.staff.usernameOptional')"
              autocomplete="off"
              name="username"
            />
            <div v-else class="staff-no-auto">{{ form.model.username || '—' }}</div>
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.nickName')" prop="nickName">
            <el-input
              v-model="form.model.nickName"
              :placeholder="$t('biz.staff.nickNamePlaceholder')"
              autocomplete="off"
              name="nickName"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <!-- 正常由司机在小程序个人中心自己填，这里是管理员代填的入口 -->
          <el-form-item :label="$t('biz.staff.wxNickName')" prop="wxNickName">""",
))

# 1.3 微信昵称后面收行，角色另起一行
pairs.append((
    'close-row-after-wx',
    """              maxlength="32"
              show-word-limit
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <!--
            角色决定站点范围""",
    """              maxlength="32"
              show-word-limit
              autocomplete="off"
              name="wxNickName"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <!--
            角色决定站点范围""",
))

# 1.4 角色与性别并排：去掉角色与 sex 之间的换行
pairs.append((
    'role-with-sex',
    """            </el-select>
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.sex')" prop="sex">""",
    """            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.sex')" prop="sex">""",
))

# 1.5 手机号与密码并排：手机号加 tel 语义，密码改 new-password 掐掉浏览器自动填充
pairs.append((
    'phone-password-row',
    """        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.phone')" prop="phone">
            <el-input v-model="form.model.phone" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item :label="$t('biz.staff.password')" prop="password">
        <el-input
          v-model="form.model.password"
          type="password"
          show-password
          :placeholder="form.isEdit ? $t('biz.staff.passwordKeep') : $t('biz.staff.passwordPlaceholder')"
        />
      </el-form-item>""",
    """        <el-col :span="12">
          <!--
            autocomplete="tel" 是给浏览器的明确语义。表单里有密码框时 Chrome 会把
            保存过的后台账号填进「密码框前最后一个文本框」，也就是这一格，看起来
            像是手机号默认带了个人名。
          -->
          <el-form-item :label="$t('biz.staff.phone')" prop="phone">
            <el-input
              v-model="form.model.phone"
              autocomplete="tel"
              name="phone"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.password')" prop="password">
            <el-input
              v-model="form.model.password"
              type="password"
              show-password
              autocomplete="new-password"
              name="password"
              :placeholder="form.isEdit ? $t('biz.staff.passwordKeep') : $t('biz.staff.passwordPlaceholder')"
            />
          </el-form-item>
        </el-col>
      </el-row>""",
))

# 1.6 表单根节点禁用自动填充（Chrome 之外的浏览器兜底）
pairs.append((
    'form-autocomplete',
    """      :rules="form.rules"
      label-width="96px"
    >""",
    """      :rules="form.rules"
      label-width="96px"
      autocomplete="off"
    >""",
))

# 1.7 校验：账号不能填成员工编号
pairs.append((
    'username-rule',
    """const rules = computed<FormRules>(() => ({
  // 角色必选：后端新增时不再把空值兜底成回收员，缺了直接 400。
  roleKey: [{ required: true, message: t('biz.staff.roleRequired'), trigger: 'change' }]
}))""",
    """const rules = computed<FormRules>(() => ({
  // 角色必选：后端新增时不再把空值兜底成回收员，缺了直接 400。
  roleKey: [{ required: true, message: t('biz.staff.roleRequired'), trigger: 'change' }],
  // 登录账号选填。填 YG 编号会被后端拒绝（编号由系统分配），在这里先拦一次。
  username: [
    {
      validator: (_rule, value, callback) => {
        const v = String(value ?? '').trim()
        if (v && /^YG\\d{3,}$/i.test(v)) {
          callback(new Error(t('biz.staff.usernameIsStaffNo')))
          return
        }
        callback()
      },
      trigger: 'blur'
    }
  ]
}))""",
))

patch(vue, pairs)

# ---------- 2. i18n ----------
patch(WEB + 'lang/zh-CN/biz.ts', [(
    'zh-staff-no-auto',
    """    // 12 个字在 96px 标签 + 半栏宽度里会被折成两行，压到 9 个字刚好一行
    staffNoAuto: '保存后分配，即登录账号',
    username: '登录账号',
    usernamePlaceholder: '员工登录账号',
    usernameRequired: '请填写登录账号',""",
    """    // 12 个字在 96px 标签 + 半栏宽度里会被折成两行，压到 9 个字刚好一行
    staffNoAuto: '保存后由系统分配',
    username: '登录账号',
    usernamePlaceholder: '员工登录账号',
    usernameOptional: '选填，留空则用系统分配的编号',
    usernameIsStaffNo: '不能填员工编号，编号由系统自动分配',
    usernameRequired: '请填写登录账号',""",
)])

patch(WEB + 'lang/en-US/biz.ts', [(
    'en-staff-no-auto',
    """    staffNoAuto: 'Auto-assigned; also the login',
    username: 'Account',
    usernamePlaceholder: 'Staff sign-in account',
    usernameRequired: 'Account is required',""",
    """    staffNoAuto: 'Assigned by the system',
    username: 'Account',
    usernamePlaceholder: 'Staff sign-in account',
    usernameOptional: 'Optional; defaults to the assigned staff no.',
    usernameIsStaffNo: 'Cannot be a staff no.; staff numbers are system-assigned',
    usernameRequired: 'Account is required',""",
)])

# ---------- 3. 后端：自定义账号不被改编号覆盖 ----------
patch(BACK, [(
    'backend-username-sync',
    """		// 微信账号的 username 存的是 openid，不能动；其它账号同步成新编号，
		// 保持「编号即账号」这一个概念。
		if strings.TrimSpace(user.WxOpenid) == "" {
			updates["username"] = no
		}""",
    """		// 微信账号的 username 存的是 openid，不能动；账号原本就是编号的才同步，
		// 保持「编号即账号」这一个概念。自定义过登录账号的人，改编号不该顺手
		// 把他的账号也换掉——那等于悄悄改了别人的登录凭据。
		if strings.TrimSpace(user.WxOpenid) == "" && user.Username == user.StaffNo {
			updates["username"] = no
		}""",
)])

print('DONE')
