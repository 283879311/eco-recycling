package dto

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
