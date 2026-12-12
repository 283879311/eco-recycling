#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""批次：微信昵称（wx_nick_name）

姓名与微信昵称是两个并存字段：姓名由后台维护，昵称由司机在小程序个人中心
自助填写。展示口径统一为「姓名 → 微信昵称 → 员工编号 → 未填姓名」，
绝不再回退到 username（微信账号的 username 是 wx_+openid，露出来没人看得懂）。
"""
import io
import sys

ROOT = '/home/hp/go-admin/backend/app'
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


# ---------------------------------------------------------------- 1. 模型字段
patch('admin/models/sys_user.go', [(
    '\tWxOpenid    string     `json:"-" gorm:"column:wx_openid;size:64;default:null;comment:微信openid"`',
    '''\t// WxNickName 微信昵称。与 NickName（姓名）是并存关系，不是替代关系：
\t// 姓名由后台维护（审核、派单、对账以它为准），昵称由司机在小程序个人中心
\t// 用「头像昵称填写能力」（input type="nickname"）自助填写——微信自 2022-10-25
\t// 起不再允许静默获取昵称，只能由用户点一下确认。展示时姓名优先，姓名空才用它。
\tWxNickName  string     `json:"wxNickName" gorm:"column:wx_nick_name;size:64;default:null;comment:微信昵称"`
\tWxOpenid    string     `json:"-" gorm:"column:wx_openid;size:64;default:null;comment:微信openid"`''',
    'WxNickName 字段',
)])

# ------------------------------------------------------- 2. 展示名口径（公共）
patch('biz/service/helpers.go', [(
    'import "time"\n\nfunc now() time.Time { return time.Now() }',
    '''import (
\t"fmt"
\t"time"
)

func now() time.Time { return time.Now() }

// personNameExpr 生成「人员展示名」的 COALESCE 表达式：姓名 → 微信昵称 → 员工编号 → 未填姓名。
//
// 为什么不回退 username：微信注册的账号 username 是 "wx_"+openid（见
// WeChatService.createPendingAccount），那是身份凭据，露在列表里运营也认不出是谁。
// 姓名与微信昵称是两个并存字段，姓名空才用昵称，都空再退工号——工号是管理员
// 审核时唯一稳定的认人依据。
//
// alias 传表别名（如 "su"），无别名传空串。
func personNameExpr(alias string) string {
\tif alias != "" {
\t\talias += "."
\t}
\treturn fmt.Sprintf(
\t\t"COALESCE(NULLIF(%snick_name, ''), NULLIF(%swx_nick_name, ''), NULLIF(%sstaff_no, ''), '未填姓名')",
\t\talias, alias, alias,
\t)
}''',
    'personNameExpr',
)])

# --------------------------------------------------- 3. 订单列表 + 回溯 + 下拉
patch('biz/service/admin_service.go', [(
    '''\t\t\t"COALESCE((SELECT NULLIF(su.nick_name, '') FROM sys_user su WHERE su.user_id = biz_order.driver_id AND su.deleted_at = 0 LIMIT 1), " +
\t\t\t"(SELECT su.username FROM sys_user su WHERE su.user_id = biz_order.driver_id AND su.deleted_at = 0 LIMIT 1), '') AS driver_name, " +''',
    '''\t\t\t"(SELECT " + personNameExpr("su") + " FROM sys_user su WHERE su.user_id = biz_order.driver_id AND su.deleted_at = 0 LIMIT 1) AS driver_name, " +''',
    '订单列表 driver_name',
), (
    '''\t\t\t"SELECT COALESCE(NULLIF(nick_name, ''), username) FROM sys_user WHERE user_id = ? AND deleted_at = 0 LIMIT 1",''',
    '''\t\t\t"SELECT "+personNameExpr("")+" FROM sys_user WHERE user_id = ? AND deleted_at = 0 LIMIT 1",''',
    '回溯 driverName',
), (
    '\t\tSelect("DISTINCT u.user_id, u.username, u.nick_name").',
    '\t\tSelect("DISTINCT u.user_id, u.username, u.nick_name, u.wx_nick_name, u.staff_no").',
    '派单下拉字段',
)])

patch('biz/dto/admin_dto.go', [(
    '''type DriverOption struct {
\tUserId   int64  `json:"userId"`
\tUsername string `json:"username"`
\tNickName string `json:"nickName"`
}''',
    '''type DriverOption struct {
\tUserId   int64  `json:"userId"`
\tUsername string `json:"username"`
\tNickName string `json:"nickName"`
\t// WxNickName / StaffNo 供前端拼「昵称（YG003）」：name 全空时至少还能显示工号，
\t// 不会退回 username 露出 wx_+openid。
\tWxNickName string `json:"wxNickName"`
\tStaffNo    string `json:"staffNo"`
}''',
    'DriverOption 补字段',
)])

# --------------------------------------------------------- 4. 员工管理（后台）
patch('biz/service/staff_service.go', [(
    'const staffSelect = "user_id, username, staff_no, nick_name, phone, sex, status, remark, created_at, " +',
    'const staffSelect = "user_id, username, staff_no, nick_name, wx_nick_name, phone, sex, status, remark, created_at, " +',
    'staffSelect',
), (
    '''\tupdates := map[string]interface{}{
\t\t"nick_name": strings.TrimSpace(c.NickName),''',
    '''\tupdates := map[string]interface{}{
\t\t"nick_name":    strings.TrimSpace(c.NickName),
\t\t"wx_nick_name": strings.TrimSpace(c.WxNickName),''',
    'Update 写微信昵称',
), (
    '''\tif err := q.Select("user_id, username, nick_name").First(&owner).Error; err != nil {''',
    '''\tif err := q.Select("user_id, nick_name, wx_nick_name, staff_no").First(&owner).Error; err != nil {''',
    '手机号占用查询字段',
), (
    '''\tname := owner.NickName
\tif name == "" {
\t\tname = owner.Username
\t}
\treturn bizErr(StaffRuleCode, "手机号已被「"+name+"」使用，请更换或先释放该账号的手机号")''',
    '''\t// 提示语里不能出现 username：微信注册的账号 username 是 "wx_"+openid，
\t// 管理员看了也认不出是谁。口径与后台各列表一致：姓名 → 昵称 → 工号。
\tname := owner.NickName
\tif name == "" {
\t\tname = owner.WxNickName
\t}
\tif name == "" {
\t\tname = owner.StaffNo
\t}
\tif name == "" {
\t\tname = "未填姓名"
\t}
\treturn bizErr(StaffRuleCode, "手机号已被「"+name+"」使用，请更换或先释放该账号的手机号")''',
    '手机号提示口径',
)])

patch('biz/dto/staff_dto.go', [(
    '''\tStaffNo      string    `json:"staffNo"`
\tNickName     string    `json:"nickName"`''',
    '''\tStaffNo      string    `json:"staffNo"`
\tNickName     string    `json:"nickName"`
\tWxNickName   string    `json:"wxNickName"`''',
    'BizStaffItem 加昵称',
), (
    '''\tNickName string `json:"nickName" comment:"姓名（选填）"`''',
    '''\tNickName string `json:"nickName" comment:"姓名（选填）"`
\t// WxNickName 微信昵称。正常情况下由司机在小程序个人中心自助填写，
\t// 这里开放是因为不少司机不会去点——管理员可以代填，代填不覆盖姓名。
\tWxNickName string `json:"wxNickName" comment:"微信昵称（选填，司机自助填写，管理员可代改）"`''',
    'BizStaffControl 加昵称',
)])

# ---------------------------------------------------------- 5. 微信登录/资料
patch('biz/service/wechat_service.go', [(
    '''type WxLoginResult struct {
\tNeedProfile   bool
\tRegisterToken string
\tUserId        int
\tUsername      string
\tNickName      string
\tStaffNo       string
\tAuditStatus   int
\tAuditRemark   string
}''',
    '''type WxLoginResult struct {
\tNeedProfile   bool
\tRegisterToken string
\tUserId        int
\tUsername      string
\tNickName      string
\tWxNickName    string
\tPhone         string
\tStaffNo       string
\tAuditStatus   int
\tAuditRemark   string
}''',
    'WxLoginResult 加字段',
), (
    '''\t\treturn &WxLoginResult{
\t\t\tUserId:      user.UserId,
\t\t\tUsername:    user.Username,
\t\t\tNickName:    user.NickName,
\t\t\tStaffNo:     user.StaffNo,
\t\t\tAuditStatus: user.AuditStatus,
\t\t\tAuditRemark: user.AuditRemark,
\t\t}, nil''',
    '''\t\treturn &WxLoginResult{
\t\t\tUserId:      user.UserId,
\t\t\tUsername:    user.Username,
\t\t\tNickName:    user.NickName,
\t\t\tWxNickName:  user.WxNickName,
\t\t\tPhone:       user.Phone,
\t\t\tStaffNo:     user.StaffNo,
\t\t\tAuditStatus: user.AuditStatus,
\t\t\tAuditRemark: user.AuditRemark,
\t\t}, nil''',
    'Login 已有账号返回',
), (
    '''\treturn &WxLoginResult{
\t\tUserId:      created.UserId,
\t\tUsername:    created.Username,
\t\tNickName:    created.NickName,
\t\tStaffNo:     created.StaffNo,
\t\tAuditStatus: AuditPending,
\t}, nil''',
    '''\treturn &WxLoginResult{
\t\tUserId:      created.UserId,
\t\tUsername:    created.Username,
\t\tNickName:    created.NickName,
\t\tWxNickName:  created.WxNickName,
\t\tPhone:       created.Phone,
\t\tStaffNo:     created.StaffNo,
\t\tAuditStatus: AuditPending,
\t}, nil''',
    'Login 建号返回',
), (
    '''\terr := s.db.Select("user_id, username, nick_name, staff_no, status, audit_status, audit_remark").
\t\tWhere("user_id = ? AND deleted_at = 0", userId).First(&user).Error''',
    '''\terr := s.db.Select("user_id, username, nick_name, wx_nick_name, phone, staff_no, status, audit_status, audit_remark").
\t\tWhere("user_id = ? AND deleted_at = 0", userId).First(&user).Error''',
    'Me 查询字段',
), (
    '''\treturn &WxLoginResult{
\t\tUserId:      user.UserId,
\t\tUsername:    user.Username,
\t\tNickName:    user.NickName,
\t\tStaffNo:     user.StaffNo,
\t\tAuditStatus: user.AuditStatus,
\t\tAuditRemark: user.AuditRemark,
\t}, nil
}

// code2Session''',
    '''\treturn &WxLoginResult{
\t\tUserId:      user.UserId,
\t\tUsername:    user.Username,
\t\tNickName:    user.NickName,
\t\tWxNickName:  user.WxNickName,
\t\tPhone:       user.Phone,
\t\tStaffNo:     user.StaffNo,
\t\tAuditStatus: user.AuditStatus,
\t\tAuditRemark: user.AuditRemark,
\t}, nil
}

// UpdateProfile 保存司机自助填写的微信昵称。
//
// 只写 wx_nick_name，不动 nick_name：姓名是后台维护的正式字段（审核、派单、对账
// 都以它为准），司机改不了，否则管理员按姓名认人会对不上号。
// 允许传空——清空后退回显示员工编号，这比拦住不让清更符合「昵称不是必填」的定位。
func (s *WeChatService) UpdateProfile(userId int64, nickName string) (*WxLoginResult, error) {
\tname, err := normalizeWxNickName(nickName)
\tif err != nil {
\t\treturn nil, err
\t}
\tres := s.db.Model(&adminModels.SysUser{}).
\t\tWhere("user_id = ? AND deleted_at = 0", userId).
\t\tUpdate("wx_nick_name", name)
\tif res.Error != nil {
\t\treturn nil, res.Error
\t}
\tif res.RowsAffected == 0 {
\t\treturn nil, bizErr(CodeWxDeleted, "账号不存在或已被删除")
\t}
\treturn s.Me(userId)
}

// normalizeWxNickName 清洗司机填的昵称。
//
// 按「字符数」而不是字节数限长：微信昵称常带 emoji，一个表情占 4 字节，
// 按字节算 8 个表情就被判超长，司机会莫名其妙存不进去。
// 换行与控制字符一律拒绝——它们会撑坏后台表格的行高。
func normalizeWxNickName(raw string) (string, error) {
\tname := strings.TrimSpace(raw)
\tif name == "" {
\t\treturn "", nil
\t}
\tif utf8.RuneCountInString(name) > 32 {
\t\treturn "", bizErr(CodeWxRegisterRule, "昵称最长 32 个字符")
\t}
\tfor _, r := range name {
\t\tif unicode.IsControl(r) {
\t\t\treturn "", bizErr(CodeWxRegisterRule, "昵称不能包含换行或控制字符")
\t\t}
\t}
\treturn name, nil
}

// code2Session''',
    'Me 返回 + UpdateProfile',
), (
    '\t"time"\n\t"unicode/utf8"',
    '\t"time"\n\t"unicode"\n\t"unicode/utf8"',
    'import unicode',
)])

patch('biz/dto/wechat_dto.go', [(
    '''type WxMeResp struct {
\tUserId      int    `json:"userId"`
\tNickName    string `json:"nickName"`
\tStaffNo     string `json:"staffNo"`
\tAuditStatus int    `json:"auditStatus"`
\tAuditRemark string `json:"auditRemark"`
}''',
    '''type WxMeResp struct {
\tUserId int `json:"userId"`
\t// NickName 姓名（后台维护）；WxNickName 微信昵称（司机自助填）。两者并存，
\t// 小程序个人中心分别展示，姓名不可在此修改。
\tNickName    string `json:"nickName"`
\tWxNickName  string `json:"wxNickName"`
\tPhone       string `json:"phone"`
\tStaffNo     string `json:"staffNo"`
\tAuditStatus int    `json:"auditStatus"`
\tAuditRemark string `json:"auditRemark"`
}

// WxProfileReq 司机自助修改资料。目前只有昵称一项，允许为空（清空后退回显示工号）。
type WxProfileReq struct {
\tNickName string `json:"nickName" comment:"微信昵称，可为空"`
}''',
    'WxMeResp + WxProfileReq',
)])

patch('driver/apis/wechat_api.go', [(
    '''\tok(&e.Api, dto.WxMeResp{
\t\tUserId:      res.UserId,
\t\tNickName:    res.NickName,
\t\tStaffNo:     res.StaffNo,
\t\tAuditStatus: res.AuditStatus,
\t\tAuditRemark: res.AuditRemark,
\t}, "ok")''',
    '''\tok(&e.Api, dto.WxMeResp{
\t\tUserId:      res.UserId,
\t\tNickName:    res.NickName,
\t\tWxNickName:  res.WxNickName,
\t\tPhone:       res.Phone,
\t\tStaffNo:     res.StaffNo,
\t\tAuditStatus: res.AuditStatus,
\t\tAuditRemark: res.AuditRemark,
\t}, "ok")''',
    'Me 出参',
), (
    '''\tok(&e.Api, dto.WxLoginResp{
\t\tToken:       token,
\t\tExpire:      expire.Format(time.RFC3339),
\t\tUserId:      res.UserId,
\t\tNickName:    res.NickName,
\t\tStaffNo:     res.StaffNo,
\t\tAuditStatus: res.AuditStatus,
\t\tAuditRemark: res.AuditRemark,
\t}, msg)''',
    '''\tok(&e.Api, dto.WxLoginResp{
\t\tToken:       token,
\t\tExpire:      expire.Format(time.RFC3339),
\t\tUserId:      res.UserId,
\t\tNickName:    res.NickName,
\t\tWxNickName:  res.WxNickName,
\t\tPhone:       res.Phone,
\t\tStaffNo:     res.StaffNo,
\t\tAuditStatus: res.AuditStatus,
\t\tAuditRemark: res.AuditRemark,
\t}, msg)''',
    '登录出参',
), (
    '''// issueToken 用司机端 JWT 实例签发 token。''',
    '''// UpdateProfile 保存司机自助填写的微信昵称。免审核校验（挂在只验 JWT 的路由组）：
// 待审核的司机也应该能先把自己叫啥填上，管理员在审核列表里才认得出人。
func (e WeChatApi) UpdateProfile(c *gin.Context) {
\tvar req dto.WxProfileReq
\tif err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
\t\te.Error(400, err, err.Error())
\t\treturn
\t}

\tdriverId := getDriverId(c)
\tif driverId == 0 {
\t\tfail(&e.Api, 401, "回收员身份无效")
\t\treturn
\t}

\tres, err := service.NewWeChatService(e.Orm).UpdateProfile(driverId, req.NickName)
\tif err != nil {
\t\thandleBizErr(&e.Api, err)
\t\treturn
\t}
\tok(&e.Api, dto.WxMeResp{
\t\tUserId:      res.UserId,
\t\tNickName:    res.NickName,
\t\tWxNickName:  res.WxNickName,
\t\tPhone:       res.Phone,
\t\tStaffNo:     res.StaffNo,
\t\tAuditStatus: res.AuditStatus,
\t\tAuditRemark: res.AuditRemark,
\t}, "已保存")
}

// issueToken 用司机端 JWT 实例签发 token。''',
    'UpdateProfile handler',
)])

patch('driver/router/driver_router.go', [(
    '''\t\tonlyJWT.GET("/me", apis.WeChatApi{}.Me)''',
    '''\t\tonlyJWT.GET("/me", apis.WeChatApi{}.Me)
\t\t// 昵称保存也放在只验 JWT 的组：待审核的司机先把自己叫啥填上，
\t\t// 管理员在审核列表里才认得出人，不必等审核通过。
\t\tonlyJWT.POST("/profile", apis.WeChatApi{}.UpdateProfile)''',
    'profile 路由',
)])

print('\n改动文件：')
for f in CHANGED:
    print('  -', f)
