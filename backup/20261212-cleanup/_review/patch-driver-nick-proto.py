#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""把「昵称两字段」的协议在 DTO 层收口：
   - 新增 ResolveWxNickName()，归并 wxNickName / nickName 并判定冲突
   - handler 改为调用它，不再就地 if nil 回落
   - 新增纯内存单测
每处替换都有断言，改不动就报错，不静默跳过。
"""
import io
import os
import sys

ROOT = "/home/hp/driver-profile-wt/backend"


def read(rel):
    p = os.path.join(ROOT, rel)
    with io.open(p, encoding="utf-8") as f:
        return f.read()


def write(rel, s):
    p = os.path.join(ROOT, rel)
    with io.open(p, "w", encoding="utf-8", newline="") as f:
        f.write(s)


# ---------------------------------------------------------------- 1. DTO
rel_dto = "app/biz/dto/wechat_dto.go"
s = read(rel_dto)

old_head = "package dto\n"
assert s.startswith(old_head), "wechat_dto.go 头部不是 package dto"
if 'import (\n\t"errors"' not in s:
    s = s.replace(
        old_head,
        'package dto\n\nimport (\n\t"errors"\n\t"strings"\n)\n',
        1,
    )

anchor = '\tNickName   *string `json:"nickName" comment:"兼容旧客户端，语义等同 wxNickName"`\n}\n'
assert anchor in s, "WxProfileReq 的 NickName 字段/结尾没找到"

method = anchor + '''
// ResolveWxNickName 归并昵称的两个入参字段。
//
// wxNickName 是正式字段，nickName 只用于兼容已发布的老客户端：
//   - 只给一个：用那一个；
//   - 两个都给且值相同：用 wxNickName，结果等价；
//   - 两个都给但值不同：报错。同一语义只能有一个值——
//     静默取其中一个，会让「前端以为发的是 A、库里存的是 B」永远查不出来。
func (r *WxProfileReq) ResolveWxNickName() (*string, error) {
	if r.WxNickName != nil && r.NickName != nil {
		if strings.TrimSpace(*r.WxNickName) != strings.TrimSpace(*r.NickName) {
			return nil, errors.New("wxNickName 与 nickName 不一致，请只提交其中一个")
		}
		return r.WxNickName, nil
	}
	if r.WxNickName != nil {
		return r.WxNickName, nil
	}
	return r.NickName, nil
}
'''
s = s.replace(anchor, method, 1)
write(rel_dto, s)
print("DTO: ResolveWxNickName 已加入")

# --------------------------------------------------------------- 2. handler
rel_api = "app/driver/apis/wechat_api.go"
a = read(rel_api)

old_block = '''	// 旧客户端只发 nickName（语义是用户昵称）：新字段缺省时沿用它，
	// 保证已发布的版本不会因为接口扩展而失效。
	in := service.UpdateProfileInput{
		RealName:   req.RealName,
		Phone:      req.Phone,
		WxNickName: req.WxNickName,
	}
	if in.WxNickName == nil {
		in.WxNickName = req.NickName
	}
'''
new_block = '''	// 昵称有两个入参名：wxNickName 是正式字段，nickName 只为老客户端保留。
	// 归并与冲突判定放在 DTO 里（有单测），不让这段协议散落在 handler：
	// 两个字段同时给且值不同时直接 400，避免静默取一个造成「发 A 存 B」。
	nickName, err := req.ResolveWxNickName()
	if err != nil {
		fail(&e.Api, 400, err.Error())
		return
	}
	in := service.UpdateProfileInput{
		RealName:   req.RealName,
		Phone:      req.Phone,
		WxNickName: nickName,
	}
'''
assert old_block in a, "handler 里的昵称回落片段没找到（可能已被改过）"
a = a.replace(old_block, new_block, 1)
write(rel_api, a)
print("handler: 改为调用 ResolveWxNickName")

# ------------------------------------------------------------------ 3. test
rel_test = "app/biz/dto/wechat_dto_test.go"
test_src = '''package dto

import "testing"

func wxNickPtr(s string) *string { return &s }

// 昵称两字段的归并规则是接口协议的一部分：老客户端只发 nickName，
// 新客户端发 wxNickName，两边都不能因为对方的存在而失效。
func TestWxProfileReqResolveWxNickName(t *testing.T) {
	cases := []struct {
		name    string
		req     WxProfileReq
		want    string
		wantNil bool
		wantErr bool
	}{
		{
			name: "只给正式字段",
			req:  WxProfileReq{WxNickName: wxNickPtr("张三")},
			want: "张三",
		},
		{
			name: "只给兼容字段（老客户端）",
			req:  WxProfileReq{NickName: wxNickPtr("李四")},
			want: "李四",
		},
		{
			name: "两个都给且相同",
			req:  WxProfileReq{WxNickName: wxNickPtr("王五"), NickName: wxNickPtr("王五")},
			want: "王五",
		},
		{
			name: "两个都给且仅首尾空格不同",
			req:  WxProfileReq{WxNickName: wxNickPtr(" 王五 "), NickName: wxNickPtr("王五")},
			want: " 王五 ",
		},
		{
			name:    "两个都没给（本次不改昵称）",
			req:     WxProfileReq{},
			wantNil: true,
		},
		{
			name:    "两个都给但值不同",
			req:     WxProfileReq{WxNickName: wxNickPtr("张三"), NickName: wxNickPtr("李四")},
			wantErr: true,
		},
		{
			name: "清空昵称：显式空串",
			req:  WxProfileReq{WxNickName: wxNickPtr("")},
			want: "",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.req.ResolveWxNickName()
			if c.wantErr {
				if err == nil {
					t.Fatalf("期望报错，实际拿到 %v", ptrString(got))
				}
				return
			}
			if err != nil {
				t.Fatalf("不应报错：%v", err)
			}
			if c.wantNil {
				if got != nil {
					t.Fatalf("期望 nil，实际 %q", *got)
				}
				return
			}
			if got == nil {
				t.Fatalf("期望 %q，实际 nil", c.want)
			}
			if *got != c.want {
				t.Fatalf("期望 %q，实际 %q", c.want, *got)
			}
		})
	}
}

func ptrString(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}
'''
write(rel_test, test_src)
print("test: wechat_dto_test.go 已写入")
print("ALL PATCHED")
