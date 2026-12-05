package service

import (
	"fmt"
	"time"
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
	if alias != "" {
		alias += "."
	}
	return fmt.Sprintf(
		"COALESCE(NULLIF(%snick_name, ''), NULLIF(%swx_nick_name, ''), NULLIF(%sstaff_no, ''), '未填姓名')",
		alias, alias, alias,
	)
}
