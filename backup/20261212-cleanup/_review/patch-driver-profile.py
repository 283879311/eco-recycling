# -*- coding: utf-8 -*-
"""按冻结方案改造司机资料接口：DTO / service / staff 公共规则 / handler。

每处替换都先断言锚点存在且唯一，命中数量不符直接退出非 0，
避免「改了一半还报成功」。
"""
import io
import sys

BASE = "/home/hp/driver-profile-wt/backend/"


def read(p):
    return io.open(p, encoding="utf-8").read()


def write(p, s):
    io.open(p, "w", encoding="utf-8", newline="").write(s)


def die(msg):
    sys.stderr.write("FAIL: " + msg + "\n")
    sys.exit(1)


def replace_func(src, sig, new_block):
    """把以 sig 开头的顶层函数整体替换为 new_block（含末尾换行）。"""
    if src.count(sig) != 1:
        die("sig not unique: " + sig)
    i = src.index(sig)
    j = src.index("\n}\n", i) + 3
    return src[:i] + new_block + src[j:]


# ---------------------------------------------------------------- 1) staff_service
p = BASE + "app/biz/service/staff_service.go"
s = read(p)

if s.count("func (e *BizStaff) normalizePhone(p string) (string, error) {") != 1:
    die("normalizePhone signature")
s = s.replace(
    "func (e *BizStaff) normalizePhone(p string) (string, error) {",
    "func normalizePhone(p string) (string, error) {",
    1,
)

if s.count("e.normalizePhone(c.Phone)") != 2:
    die("normalizePhone call sites != 2")
s = s.replace("e.normalizePhone(c.Phone)", "normalizePhone(c.Phone)")

NEW_ASSERT = '''// assertPhoneAvailable 校验手机号没有被其他活跃账号占用。
//
// 判断规则只写在 phoneOwner 一处：司机自助补资料（WeChatService）与后台员工
// 维护（BizStaff）共用同一套口径，避免两边各写一份、日后走偏。
func (e *BizStaff) assertPhoneAvailable(phone string, excludeUserId int) error {
	owner, err := phoneOwner(e.Orm, phone, excludeUserId)
	if err != nil {
		e.Log.Errorf("check phone error: %s", err)
		return err
	}
	if owner == nil {
		return nil
	}
	return bizErr(StaffRuleCode, phoneInUseMessage(owner))
}

// phoneOwner 返回占用该手机号的活跃账号，没有占用返回 nil。
//
// 只查活跃行：唯一索引是 (phone, deleted_at)，软删行不会与新账号冲突，
// 把历史账号算进来反而会误报。excludeUserId > 0 用于「改自己」的场景。
func phoneOwner(db *gorm.DB, phone string, excludeUserId int) (*adminModels.SysUser, error) {
	if phone == "" {
		return nil, nil
	}
	q := db.Model(&adminModels.SysUser{}).Where("phone = ? AND deleted_at = 0", phone)
	if excludeUserId > 0 {
		q = q.Where("user_id <> ?", excludeUserId)
	}
	var owner adminModels.SysUser
	if err := q.Select("user_id, nick_name, wx_nick_name, staff_no").First(&owner).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &owner, nil
}

// phoneInUseMessage 手机号被占用时的提示文案。
//
// 提示语里不能出现 username：微信注册的账号 username 是 "wx_"+openid，
// 管理员看了也认不出是谁。口径与后台各列表一致：姓名 → 昵称 → 工号。
func phoneInUseMessage(owner *adminModels.SysUser) string {
	name := owner.NickName
	if name == "" {
		name = owner.WxNickName
	}
	if name == "" {
		name = owner.StaffNo
	}
	if name == "" {
		name = "未填姓名"
	}
	return "手机号已被「" + name + "」使用，请更换或先释放该账号的手机号"
}
'''

s = replace_func(s, "func (e *BizStaff) assertPhoneAvailable(phone string, excludeUserId int) error {", NEW_ASSERT)
write(p, s)

# ---------------------------------------------------------------- 2) wechat_service
p = BASE + "app/biz/service/wechat_service.go"
s = read(p)

if s.count('	"gorm.io/gorm"\n') != 1:
    die("gorm import anchor")
s = s.replace('	"gorm.io/gorm"\n', '	mysqlDriver "github.com/go-sql-driver/mysql"\n	"gorm.io/gorm"\n', 1)

NEW_UPDATE = '''// UpdateProfileInput 司机自助补资料。三个字段都用指针区分两种意图：
// nil = 本次不提交这一项；非 nil（含 ""）= 按提交值处理。
type UpdateProfileInput struct {
	RealName   *string
	Phone      *string
	WxNickName *string
}

// UpdateProfile 司机自助补资料：姓名、手机号、用户昵称。
//
// 三者定位不同，规则也不同：
//   - 姓名（nick_name）是审核与派单的正式字段，只允许「从空到有」补一次；
//     一旦有值就归后台维护，司机再提交不同的值一律拒绝——否则管理员按姓名
//     认人会串号。
//   - 手机号是登录标识之一，允许自助修改，但必须格式合法且唯一。
//   - 用户昵称（wx_nick_name）纯展示，可为空、可随时改。
//
// 免审核校验（路由只验 JWT）：待审核的司机也得先把自己填清楚，
// 管理员在审核列表里才认得出人。
func (s *WeChatService) UpdateProfile(userId int64, in UpdateProfileInput) (*WxLoginResult, error) {
	updates := map[string]interface{}{}

	if in.RealName != nil {
		name, err := normalizeRealName(*in.RealName)
		if err != nil {
			return nil, err
		}
		if name == "" {
			return nil, bizErr(CodeWxRegisterRule, "请填写姓名")
		}
		var cur adminModels.SysUser
		if err := s.db.Select("user_id, nick_name").
			Where("user_id = ? AND deleted_at = 0", userId).First(&cur).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, bizErr(CodeWxDeleted, "账号不存在或已被删除")
			}
			return nil, err
		}
		if existing := strings.TrimSpace(cur.NickName); existing != "" && existing != name {
			return nil, bizErr(CodeWxRegisterRule, "姓名已登记，如需修改请联系管理员")
		}
		updates["nick_name"] = name
	}

	if in.Phone != nil {
		phone, err := normalizePhone(*in.Phone)
		if err != nil {
			return nil, err
		}
		if phone == "" {
			return nil, bizErr(CodeWxRegisterRule, "请填写手机号")
		}
		owner, err := phoneOwner(s.db, phone, int(userId))
		if err != nil {
			return nil, err
		}
		if owner != nil {
			return nil, bizErr(CodeWxRegisterRule, phoneInUseMessage(owner))
		}
		updates["phone"] = phone
	}

	if in.WxNickName != nil {
		name, err := normalizeWxNickName(*in.WxNickName)
		if err != nil {
			return nil, err
		}
		updates["wx_nick_name"] = name
	}

	// 三项都没提交：当成「读一次资料」，不产生写操作，也不报错。
	if len(updates) == 0 {
		return s.Me(userId)
	}

	if err := s.db.Model(&adminModels.SysUser{}).
		Where("user_id = ? AND deleted_at = 0", userId).
		Updates(updates).Error; err != nil {
		// 并发下两个账号可能同时抢同一个手机号：预检查挡不住那一瞬，
		// 唯一索引会以 1062 拒绝。翻译成人话，别把 SQL 错误透给司机。
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, bizErr(CodeWxRegisterRule, "该手机号已被其他账号使用，请更换")
		}
		return nil, err
	}

	// 不用 RowsAffected 判断账号是否存在：MySQL 的 UPDATE 返回的是「实际改变的
	// 行数」，司机把同样的值再存一次就是 0，会被误判成「账号不存在或已被删除」。
	// 存在性交给 Me 判断，查不到它会返回 WX_ACCOUNT_DELETED。
	return s.Me(userId)
}

// normalizeRealName 清洗司机填的姓名。
//
// 与昵称同一套规则：按字符数限长（一个汉字算一个，避免 32 个汉字因 UTF-8
// 三字节被判超长），拒绝换行与控制字符——它们会撑坏后台表格的行高。
func normalizeRealName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", nil
	}
	if utf8.RuneCountInString(name) > 32 {
		return "", bizErr(CodeWxRegisterRule, "姓名最长 32 个字符")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", bizErr(CodeWxRegisterRule, "姓名不能包含换行或控制字符")
		}
	}
	return name, nil
}
'''

s = replace_func(s, "func (s *WeChatService) UpdateProfile(userId int64, nickName string) (*WxLoginResult, error) {", NEW_UPDATE)
write(p, s)

# ---------------------------------------------------------------- 3) dto
p = BASE + "app/biz/dto/wechat_dto.go"
s = read(p)

old_me_comment = '''	// NickName 姓名（后台维护）；WxNickName 微信昵称（司机自助填）。两者并存，
	// 小程序个人中心分别展示，姓名不可在此修改。'''
new_me_comment = '''	// NickName 姓名；WxNickName 用户昵称。两者并存，小程序个人中心分别展示。
	// 姓名允许司机在首次登录时自助补录一次，之后由后台维护（见 UpdateProfile）。'''
if s.count(old_me_comment) != 1:
    die("WxMeResp NickName comment")
s = s.replace(old_me_comment, new_me_comment, 1)

NEW_REQ = '''// WxProfileReq 司机自助补资料。
//
// 三个字段都用指针：nil 表示本次不提交这一项，非 nil（含 ""）按提交值处理。
// 这样「只改昵称」与「姓名、手机号、昵称一起提交」共用同一个接口，
// 旧客户端只发 nickName 也照旧生效。
type WxProfileReq struct {
	RealName   *string `json:"realName" comment:"姓名，首次登录必填；有值后只读"`
	Phone      *string `json:"phone" comment:"手机号，首次登录必填，11 位"`
	WxNickName *string `json:"wxNickName" comment:"用户昵称，可为空"`
	NickName   *string `json:"nickName" comment:"兼容旧客户端，语义等同 wxNickName"`
}
'''

old_req = '''// WxProfileReq 司机自助修改资料。目前只有昵称一项，允许为空（清空后退回显示工号）。
type WxProfileReq struct {
	NickName string `json:"nickName" comment:"微信昵称，可为空"`
}
'''
if s.count(old_req) != 1:
    die("WxProfileReq block")
s = s.replace(old_req, NEW_REQ, 1)
write(p, s)

# ---------------------------------------------------------------- 4) driver api
p = BASE + "app/driver/apis/wechat_api.go"
s = read(p)

old_comment = '''// UpdateProfile 保存司机自助填写的微信昵称。免审核校验（挂在只验 JWT 的路由组）：
// 待审核的司机也应该能先把自己叫啥填上，管理员在审核列表里才认得出人。'''
new_comment = '''// UpdateProfile 司机自助补资料：姓名、手机号、用户昵称。免审核校验（挂在只验
// JWT 的路由组）：待审核的司机也应该能先把自己填清楚，管理员在审核列表里才
// 认得出人。三个字段都可独立提交，未提交的项保持不变。'''
if s.count(old_comment) != 1:
    die("UpdateProfile comment")
s = s.replace(old_comment, new_comment, 1)

old_call = '''	res, err := service.NewWeChatService(e.Orm).UpdateProfile(driverId, req.NickName)'''
new_call = '''	// 旧客户端只发 nickName（语义是用户昵称）：新字段缺省时沿用它，
	// 保证已发布的版本不会因为接口扩展而失效。
	in := service.UpdateProfileInput{
		RealName:   req.RealName,
		Phone:      req.Phone,
		WxNickName: req.WxNickName,
	}
	if in.WxNickName == nil {
		in.WxNickName = req.NickName
	}

	res, err := service.NewWeChatService(e.Orm).UpdateProfile(driverId, in)'''
if s.count(old_call) != 1:
    die("UpdateProfile call")
s = s.replace(old_call, new_call, 1)
write(p, s)

print("ALL PATCHES APPLIED")
