package middleware

import (
	"testing"
	"time"
)

func ts(y int, mo time.Month, d, h, mi, s int) string {
	return time.Date(y, mo, d, h, mi, s, 0, BeijingZone).Format(dgTimeLayout)
}

func upperHex(s string) string {
	out := ""
	for _, r := range s {
		if r >= 'a' && r <= 'f' {
			r -= 32
		}
		out += string(r)
	}
	return out
}

func TestCheckDGHeaderValid(t *testing.T) {
	now := time.Now().In(BeijingZone)
	dgTime := now.Format(dgTimeLayout)
	token := CalcDGToken("key", dgTime)
	if code := CheckDGHeader("key", dgTime, token, now); code != 0 {
		t.Fatalf("当前时刻有效 token 应通过，got code %d", code)
	}
	// md5 十六进制大写形式也应通过（大小写不敏感）
	if code := CheckDGHeader("key", dgTime, upperHex(token), now); code != 0 {
		t.Fatalf("md5 大写形式应通过，got code %d", code)
	}
}

func TestCheckDGHeaderExpired(t *testing.T) {
	now := time.Now().In(BeijingZone)
	dgTime := now.Add(-6 * time.Minute).Format(dgTimeLayout)
	token := CalcDGToken("key", dgTime)
	if code := CheckDGHeader("key", dgTime, token, now); code != 10002 {
		t.Fatalf("超 5 分钟应 10002 token超时，got code %d", code)
	}
}

func TestCheckDGHeaderFutureBeyondSkew(t *testing.T) {
	now := time.Now().In(BeijingZone)
	dgTime := now.Add(6 * time.Minute).Format(dgTimeLayout)
	token := CalcDGToken("key", dgTime)
	if code := CheckDGHeader("key", dgTime, token, now); code != 10002 {
		t.Fatalf("未来时间超偏差应 10002，got code %d", code)
	}
}

func TestCheckDGHeaderWithinSkew(t *testing.T) {
	now := time.Now().In(BeijingZone)
	// 边界内：客户端快/慢 4 分钟都应通过
	for _, off := range []time.Duration{-4 * time.Minute, 4 * time.Minute} {
		dgTime := now.Add(off).Format(dgTimeLayout)
		token := CalcDGToken("key", dgTime)
		if code := CheckDGHeader("key", dgTime, token, now); code != 0 {
			t.Fatalf("偏差 %v 应通过，got code %d", off, code)
		}
	}
}

func TestCheckDGHeaderBadFormat(t *testing.T) {
	now := time.Now()
	if code := CheckDGHeader("key", "2026/11/30 15:00", "x", now); code != 10002 {
		t.Fatalf("格式错应 10002，got code %d", code)
	}
	if code := CheckDGHeader("key", "", "x", now); code != 10002 {
		t.Fatalf("C-DG-TIME 缺失应 10002，got code %d", code)
	}
}

func TestCheckDGHeaderWrongToken(t *testing.T) {
	now := time.Now().In(BeijingZone)
	dgTime := now.Format(dgTimeLayout)
	if code := CheckDGHeader("key", dgTime, "deadbeef", now); code != 10001 {
		t.Fatalf("token 不匹配应 10001，got code %d", code)
	}
	if code := CheckDGHeader("key", dgTime, "", now); code != 10001 {
		t.Fatalf("C-DG-TOKEN 缺失应 10001，got code %d", code)
	}
}

func TestCheckDGHeaderWrongKey(t *testing.T) {
	now := time.Now().In(BeijingZone)
	dgTime := now.Format(dgTimeLayout)
	token := CalcDGToken("other-key", dgTime)
	if code := CheckDGHeader("key", dgTime, token, now); code != 10001 {
		t.Fatalf("密钥不符应 10001，got code %d", code)
	}
}

// 与服务器时区无关：文档口径是北京时间，服务器即使是 UTC 也应按东八区解析。
func TestCheckDGHeaderTimezoneIndependent(t *testing.T) {
	// 构造北京时间 12:00:00，服务器假装是 UTC 04:00:00（同一时刻）
	beijingNoon := time.Date(2026, 11, 30, 12, 0, 0, 0, BeijingZone)
	dgTime := beijingNoon.Format(dgTimeLayout)
	token := CalcDGToken("key", dgTime)
	utcNow := beijingNoon.UTC()
	if code := CheckDGHeader("key", dgTime, token, utcNow); code != 0 {
		t.Fatalf("UTC 服务器应按东八区解析北京时间，got code %d", code)
	}
}
