# -*- coding: utf-8 -*-
"""给微信 code2session 失败补一条日志（带 errcode / errmsg / appid）。

现在登录失败只把中文提示丢给小程序，服务端什么都不留，线上「司机登不上」
只能靠猜是 code 过期、appid 不匹配还是 AppSecret 不对。errmsg 与 code 都是
微信侧给的诊断信息，不含用户隐私；secret 与 js_code 绝不进日志。
"""
import io
import sys

P = "/home/hp/go-admin/backend/app/biz/service/wechat_service.go"
s = io.open(P, encoding="utf-8").read()

OLD = """	if r.ErrCode != 0 || r.OpenId == "" {
		switch r.ErrCode {"""
NEW = """	if r.ErrCode != 0 || r.OpenId == "" {
		// 微信侧的错误码必须留痕：40029 = code 无效（多为小程序 appid 与后端
		// 配置不一致、或开发者工具跑在游客模式），40163 = code 被重复使用，
		// 40013/40125 = AppID 与 AppSecret 不配对。没有这条日志，线上只能靠猜。
		// 只记 errcode/errmsg 与 appid，js_code 与 secret 绝不进日志。
		logger.Logf(logger.WarnLevel, "wx code2session failed: appid=%s errcode=%d errmsg=%q",
			cfg.AppID, r.ErrCode, r.ErrMsg)
		switch r.ErrCode {"""
if OLD not in s:
    print("NO MATCH errcode block")
    sys.exit(1)
s = s.replace(OLD, NEW, 1)

# 补 import（放在 go-admin-core 分组里）
if '"github.com/go-admin-team/go-admin-core/v2/logger"' not in s:
    anchor = '"github.com/go-admin-team/go-admin-core/v2/sdk/api"'
    if anchor in s:
        s = s.replace(anchor, anchor + '\n\t"github.com/go-admin-team/go-admin-core/v2/logger"', 1)
    else:
        anchor2 = '"gorm.io/gorm"'
        s = s.replace(anchor2, anchor2 + '\n\n\t"github.com/go-admin-team/go-admin-core/v2/logger"', 1)

io.open(P, "w", encoding="utf-8").write(s)
print("日志已补")
