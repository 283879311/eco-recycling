package service

import (
	"encoding/json"
	"testing"

	"go-admin/app/biz/dto"
)

// 指针语义是这个接口的地基：nil = 本次不改，非 nil（含 ""）= 按提交值处理。
// 用真实 JSON 验证，而不是手搓 struct——手搓永远造不出「字段没出现」。
func TestWxProfileReqPointerPresence(t *testing.T) {
	var req dto.WxProfileReq
	body := `{"realName":"张三","phone":"13900000009","wxNickName":""}`
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if req.RealName == nil || *req.RealName != "张三" {
		t.Fatalf("realName 应被提交，实际 %#v", req.RealName)
	}
	if req.Phone == nil || *req.Phone != "13900000009" {
		t.Fatalf("phone 应被提交，实际 %#v", req.Phone)
	}
	// 空串也是「提交了，值为空」，必须与「没提交」区分开
	if req.WxNickName == nil || *req.WxNickName != "" {
		t.Fatalf("wxNickName 提交了空串，应为非 nil 且指向空串，实际 %#v", req.WxNickName)
	}
	// 未出现的字段必须是 nil，否则空值会被误当成「清空」
	if req.NickName != nil {
		t.Fatalf("nickName 未提交，应为 nil，实际 %#v", req.NickName)
	}

	// 旧客户端：只发 nickName
	var legacy dto.WxProfileReq
	if err := json.Unmarshal([]byte(`{"nickName":"老王"}`), &legacy); err != nil {
		t.Fatalf("legacy unmarshal: %v", err)
	}
	if legacy.RealName != nil || legacy.Phone != nil || legacy.WxNickName != nil {
		t.Fatalf("旧载荷不应带出任何新字段: %#v %#v %#v", legacy.RealName, legacy.Phone, legacy.WxNickName)
	}
	if legacy.NickName == nil || *legacy.NickName != "老王" {
		t.Fatalf("nickName 应为老王，实际 %#v", legacy.NickName)
	}
}

func TestNormalizeRealName(t *testing.T) {
	ok := []struct{ in, want string }{
		{"  张三  ", "张三"},
		{"欧阳·娜娜", "欧阳·娜娜"},
		{"", ""},
	}
	for _, c := range ok {
		got, err := normalizeRealName(c.in)
		if err != nil {
			t.Fatalf("%q 应通过，实际报错 %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("%q 期望 %q，实际 %q", c.in, c.want, got)
		}
	}

	// 32 个汉字：按字符数算必须通过（按字节会被 96 字节判超长）
	long := "一二三四五六七八九十一二三四五六七八九十一二三四五六七八九十一二"
	if _, err := normalizeRealName(long); err != nil {
		t.Fatalf("32 个汉字应通过，实际 %v", err)
	}
	if _, err := normalizeRealName(long + "三"); err == nil {
		t.Fatal("33 个汉字应被拒")
	}
	if _, err := normalizeRealName("张\n三"); err == nil {
		t.Fatal("含换行应被拒")
	}
}

func TestNormalizePhone(t *testing.T) {
	if got, err := normalizePhone(" 13900000009 "); err != nil || got != "13900000009" {
		t.Fatalf("正常号码应通过，got=%q err=%v", got, err)
	}
	if got, err := normalizePhone(""); err != nil || got != "" {
		t.Fatalf("空串应原样返回，交给上层判必填，got=%q err=%v", got, err)
	}
	bad := []string{"1390000000", "139000000099", "12900000009", "10000000000", "1390000000a"}
	for _, p := range bad {
		if _, err := normalizePhone(p); err == nil {
			t.Fatalf("%q 应被拒", p)
		}
	}
}
