import io, sys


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


WEB = '/home/hp/go-admin/web/src/'
BACK = '/home/hp/go-admin/backend/app/biz/service/'

# ---------- 后端：编号不可改，账号可改 ----------
patch(BACK + 'staff_service.go', [(
    'update-staffno-username',
    """	// 员工编号可改：与登录账号合并后，改编号等于改登录账号。
	// 旧编号留在台账里永久占用，不会再发给下一个人。
	if no := normalizeStaffNo(c.StaffNo); no != "" && no != user.StaffNo {
		if !validStaffNo(no) {
			return bizErr(StaffRuleCode, "员工编号格式应为 YG+数字，例如 YG001")
		}
		if err := assertStaffNoAvailable(e.Orm, no, id); err != nil {
			return err
		}
		updates["staff_no"] = no
		// 微信账号的 username 存的是 openid，不能动；账号原本就是编号的才同步，
		// 保持「编号即账号」这一个概念。自定义过登录账号的人，改编号不该顺手
		// 把他的账号也换掉——那等于悄悄改了别人的登录凭据。
		if strings.TrimSpace(user.WxOpenid) == "" && user.Username == user.StaffNo {
			updates["username"] = no
		}
	}
""",
    """	// 员工编号由系统分配，不可修改：编号在台账里永久占用，改号等于凭空作废一个号，
	// 也会让「我是 YG008」这种口头标识跟历史记录对不上。旧页面若还提交了改过的
	// 编号，明确拒绝而不是静默忽略——静默忽略会让人以为改成功了。
	if no := normalizeStaffNo(c.StaffNo); no != "" && no != user.StaffNo {
		return bizErr(StaffRuleCode, "员工编号由系统分配，不可修改")
	}

	// 登录账号可改：它才是员工真正记住、用来登录的东西，写错了要能修。
	// 规则与新增一致——不能占用 YG 编号格式（编号由系统发）、全局唯一
	// （唯一索引不看软删状态，所以判定也要 Unscoped）。留空表示不改。
	if newName := strings.TrimSpace(c.Username); newName != "" && newName != user.Username {
		if validStaffNo(newName) {
			return bizErr(StaffRuleCode, "登录账号不能填员工编号，编号由系统分配")
		}
		var exists int64
		if err := e.Orm.Model(&adminModels.SysUser{}).Unscoped().
			Where("username = ? AND user_id <> ?", newName, id).Count(&exists).Error; err != nil {
			e.Log.Errorf("check username error: %s", err)
			return err
		}
		if exists > 0 {
			return bizErr(StaffRuleCode, "登录账号已存在："+newName)
		}
		updates["username"] = newName
	}
""",
)])

# assertStaffNoAvailable 只服务于「改编号」，现在没有调用点，删掉避免留死代码。
patch(BACK + 'staff_no.go', [(
    'drop-assert-staffno',
    """// assertStaffNoAvailable 改号前的占用检查，三处都要查：
//  1. 台账（发出过的号，含已被改走的旧号）；
//  2. sys_user.staff_no（活跃与软删都算，唯一索引不看软删状态）；
//  3. sys_user.username（老账号可能 username 是编号但 staff_no 不同）。
func assertStaffNoAvailable(tx *gorm.DB, no string, excludeUserId int) error {
	var n int64
	if err := tx.Model(&bizModels.BizStaffNoLedger{}).
		Where("staff_no = ?", no).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return bizErr(StaffRuleCode, "员工编号已发放过，不能再用："+no)
	}
	if err := tx.Model(&adminModels.SysUser{}).Unscoped().
		Where("staff_no = ? AND user_id <> ?", no, excludeUserId).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return bizErr(StaffRuleCode, "员工编号已被使用："+no)
	}
	if err := tx.Model(&adminModels.SysUser{}).Unscoped().
		Where("username = ? AND user_id <> ?", no, excludeUserId).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return bizErr(StaffRuleCode, "该编号已被其他账号用作登录账号："+no)
	}
	return nil
}

""",
    '',
)])

# ---------- 前端 ----------
patch(WEB + 'views/biz/staff/index.vue', [
    (
        'staffno-readonly',
        """            <!-- 编号由后端分配：编辑时可改；改编号只同步「账号仍是编号」的登录账号 -->
            <el-input
              v-if="form.isEdit"
              v-model="form.model.staffNo"
              :placeholder="$t('biz.staff.staffNoPlaceholder')"
            />
            <div v-else class="staff-no-auto">{{ $t('biz.staff.staffNoAuto') }}</div>""",
        """            <!-- 编号由系统分配且不可修改：台账里永久占用，改号等于凭空作废一个号 -->
            <div class="staff-no-auto">
              {{ form.isEdit ? form.model.staffNo || '—' : $t('biz.staff.staffNoAuto') }}
            </div>""",
    ),
    (
        'username-editable',
        """          <!--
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
          </el-form-item>""",
        """          <!--
            登录账号新增、编辑都能改：账号写错了要能修正，员工也是靠它登录。
            新增时留空就用系统分配的编号，编辑时必填（清空等于夺走登录凭据）。
          -->
          <el-form-item :label="$t('biz.staff.username')" prop="username">
            <el-input
              v-model="form.model.username"
              :placeholder="form.isEdit ? $t('biz.staff.usernamePlaceholder') : $t('biz.staff.usernameOptional')"
              autocomplete="off"
              name="username"
            />
          </el-form-item>""",
    ),
    (
        'username-rule-required',
        """  // 登录账号选填。填 YG 编号会被后端拒绝（编号由系统分配），在这里先拦一次。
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
  ]""",
        """  // 登录账号：新增选填（留空用系统分配的编号），编辑必填——清空等于让他登录不了。
  // 填 YG 编号会被后端拒绝（编号由系统发），在这里先拦一次。
  username: [
    {
      validator: (_rule, value, callback) => {
        const v = String(value ?? '').trim()
        if (!v) {
          if (form.isEdit) {
            callback(new Error(t('biz.staff.usernameRequired')))
            return
          }
          callback()
          return
        }
        if (/^YG\\d{3,}$/i.test(v)) {
          callback(new Error(t('biz.staff.usernameIsStaffNo')))
          return
        }
        callback()
      },
      trigger: 'blur'
    }
  ]""",
    ),
    (
        'payload-drop-staffno',
        """/**
 * 表单模型 -> 提交体。
 *
 * 编号可改（编号即登录账号）：后端会同步 username 并校验唯一性，旧编号进台账
 * 永久占用、不再发给别人。角色随表单一起提交：切到站点管理员时后端会清空
 * 归属站点，切回回收员时必须重新选站点，校验在后端做。
 */
const buildPayload = (): StaffForm => ({
  staffNo: form.model.staffNo.trim(),
  username: form.model.username.trim(),""",
        """/**
 * 表单模型 -> 提交体。
 *
 * 编号不提交：由系统分配且不可修改，后端收到改过的编号会直接拒绝。
 * 登录账号新增选填、编辑可改，唯一性由后端校验。角色随表单一起提交：
 * 切到站点管理员时后端会清空归属站点，切回回收员时必须重新选站点，校验在后端做。
 */
const buildPayload = (): StaffForm => ({
  username: form.model.username.trim(),""",
    ),
])

patch(WEB + 'lang/zh-CN/biz.ts', [(
    'zh-staff-no-auto-2',
    "    staffNoAuto: '保存后由系统分配',",
    "    staffNoAuto: '系统分配，不可修改',",
)])

patch(WEB + 'lang/en-US/biz.ts', [(
    'en-staff-no-auto-2',
    "    staffNoAuto: 'Assigned by the system',",
    "    staffNoAuto: 'System-assigned, read-only',",
)])

# 类型注释同步：staffNo 不再提交
patch(WEB + 'api/bizSetting.ts', [(
    'staffform-comment',
    """  /** 员工编号：与登录账号合并，编辑时可改；留空表示由系统分配 */
  staffNo?: string""",
    """  /** 员工编号：系统分配、不可修改；仅回显用，不再提交 */
  staffNo?: string""",
)])

print('DONE')
