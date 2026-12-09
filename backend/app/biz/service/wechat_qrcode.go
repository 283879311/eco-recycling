package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/go-admin-team/go-admin-core/v2/logger"

	"go-admin/config"
)

// 微信 access_token 缓存与小程序码生成。
//
// access_token 是调用微信服务端接口的全局凭证：2 小时有效，且微信对刷新频率
// 有限制——频繁刷新会让先前发出的 token 提前失效。所以必须缓存，并留提前量。
// 缓存落 Redis 而不是进程内存：多实例部署时各进程要共用同一个 token，
// 否则你刷一次我刷一次，彼此把对方的 token 踢掉。
const (
	wxAccessTokenKeyPrefix = "gaclean:wx:access_token:"
	// accessTokenAhead 提前这么多秒视为过期。取 token 的瞬间剩余寿命太短，
	// 走到后面调接口时可能已经失效，宁可多换一次。
	accessTokenAhead = 300
	// wxHTTPTimeout 调微信接口的超时。生成码偶尔偏慢，给足 10 秒。
	wxHTTPTimeout = 10 * time.Second
	// wxQRCodePage 扫码后打开的小程序页面。绑定页必须在已发布版本里存在，
	// 否则扫码会落到「页面不存在」。上线顺序：先发小程序，再启用本功能。
	wxQRCodePage = "pages/bind/bind"
)

var wxTokenMu sync.Mutex

// accessToken 取可用的 access_token，优先命中 Redis 缓存。
func (s *WeChatService) accessToken(ctx context.Context) (string, error) {
	cfg := config.ExtConfig.WeChat
	if !cfg.Configured() {
		return "", bizErr(CodeWxNotConfigured,
			"服务端未配置小程序 AppID/AppSecret，微信功能暂不可用")
	}

	key := wxAccessTokenKeyPrefix + cfg.AppID
	rdb := staffRedis()
	if rdb != nil {
		if v, err := rdb.Get(ctx, key).Result(); err == nil && v != "" {
			return v, nil
		}
	}

	// 进程内串行化：同一实例上并发请求只换一次 token。
	// 跨实例仍可能同时换，但微信返回的是「最新有效」的那个，后写覆盖先写，
	// 失败的实例下一次调用会重新取，能自愈。
	wxTokenMu.Lock()
	defer wxTokenMu.Unlock()

	if rdb != nil {
		if v, err := rdb.Get(ctx, key).Result(); err == nil && v != "" {
			return v, nil
		}
	}

	token, ttl, err := fetchWXAccessToken(cfg)
	if err != nil {
		return "", err
	}
	if rdb != nil && ttl > 0 {
		if err := rdb.Set(ctx, key, token, ttl).Err(); err != nil {
			// 缓存写失败不影响本次调用，只是下次要重新换一次。
			logger.Logf(logger.WarnLevel, "wx access_token cache set failed: %v", err)
		}
	}
	return token, nil
}

// fetchWXAccessToken 向微信换取 access_token，并算好可缓存时长。
func fetchWXAccessToken(cfg config.WeChatConfig) (string, time.Duration, error) {
	q := url.Values{}
	q.Set("grant_type", "client_credential")
	q.Set("appid", cfg.AppID)
	q.Set("secret", cfg.Secret)
	endpoint := "https://api.weixin.qq.com/cgi-bin/token?" + q.Encode()

	client := &http.Client{Timeout: wxHTTPTimeout}
	resp, err := client.Get(endpoint)
	if err != nil {
		return "", 0, bizErr(CodeWxAuthFailed, "无法连接微信服务器，请检查网络后重试")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", 0, bizErr(CodeWxAuthFailed, "微信返回数据读取失败，请重试")
	}

	var r struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return "", 0, bizErr(CodeWxAuthFailed, "微信返回数据格式异常，请重试")
	}
	if r.ErrCode != 0 || r.AccessToken == "" {
		// secret 与 appid 绝不进日志，只记错误码。
		logger.Logf(logger.WarnLevel, "wx access_token failed: appid=%s errcode=%d errmsg=%q",
			cfg.AppID, r.ErrCode, r.ErrMsg)
		if r.ErrCode == 40013 || r.ErrCode == 40125 {
			return "", 0, bizErr(CodeWxNotConfigured,
				fmt.Sprintf("小程序凭据配置有误（errcode=%d），请联系管理员检查 AppID/AppSecret", r.ErrCode))
		}
		return "", 0, bizErr(CodeWxAuthFailed,
			fmt.Sprintf("获取微信凭证失败（errcode=%d %s）", r.ErrCode, r.ErrMsg))
	}

	ttl := time.Duration(r.ExpiresIn)*time.Second - accessTokenAhead*time.Second
	if ttl <= 0 {
		ttl = time.Duration(r.ExpiresIn) * time.Second / 2
	}
	return r.AccessToken, ttl, nil
}

// UnlimitedQRCode 生成带 scene 的小程序码（无限码，数量不受限）。
//
// 用 getwxacodeunlimit 而不是 getwxacode：后者要求页面路径已在线上存在，
// 且码的数量有限额；无限码只要小程序发布了对应页面即可，适合一员工一码。
//
// access_token 可能在两次调用之间失效（被别的实例刷掉），这里重试一次：
// 第二次会读到新缓存的 token，或重新换一个。
func (s *WeChatService) UnlimitedQRCode(ctx context.Context, scene, page string) ([]byte, error) {
	if page == "" {
		page = wxQRCodePage
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		token, err := s.accessToken(ctx)
		if err != nil {
			return nil, err
		}
		img, err := requestWXQRCode(token, scene, page)
		if err == nil {
			return img, nil
		}
		lastErr = err
		if !isWXTokenInvalid(err) {
			return nil, err
		}
		// token 失效：清缓存，下一轮重新换。
		if rdb := staffRedis(); rdb != nil {
			_ = rdb.Del(ctx, wxAccessTokenKeyPrefix+config.ExtConfig.WeChat.AppID).Err()
		}
	}
	return nil, lastErr
}

// wxAPIError 微信业务错误：用于区分「token 失效」和「其他失败」。
type wxAPIError struct {
	Code int
	Msg  string
}

func (e *wxAPIError) Error() string {
	return fmt.Sprintf("微信接口返回 errcode=%d %s", e.Code, e.Msg)
}

func isWXTokenInvalid(err error) bool {
	if e, ok := err.(*wxAPIError); ok {
		return e.Code == 40001 || e.Code == 42001 || e.Code == 40014
	}
	return false
}

// requestWXQRCode 真正发起生成码请求。
//
// 微信的响应有两种：成功时是 PNG 二进制，失败时是 JSON。
// 只能按 Content-Type 判断，不能按状态码——微信失败也回 200。
func requestWXQRCode(token, scene, page string) ([]byte, error) {
	payload := map[string]interface{}{
		"scene":      scene,
		"page":       page,
		"width":      430,
		"check_path": false,
		// 测试阶段小程序常只有体验版：若扫码要落到体验版，把这里改成 "trial"。
		"env_version": "release",
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpoint := "https://api.weixin.qq.com/wxa/getwxacodeunlimit?access_token=" + url.QueryEscape(token)
	client := &http.Client{Timeout: wxHTTPTimeout}
	resp, err := client.Post(endpoint, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, bizErr(CodeWxAuthFailed, "生成小程序码超时，请稍后重试")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, bizErr(CodeWxAuthFailed, "小程序码读取失败，请稍后重试")
	}

	ct := resp.Header.Get("Content-Type")
	if len(body) > 0 && body[0] == '{' {
		var e struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if json.Unmarshal(body, &e) == nil && e.ErrCode != 0 {
			logger.Logf(logger.WarnLevel, "wx qrcode failed: errcode=%d errmsg=%q page=%s",
				e.ErrCode, e.ErrMsg, page)
			if e.ErrCode == 41030 {
				return nil, bizErr(CodeWxQRCodeFailed,
					"小程序尚未发布该页面，请先发布含绑定页的版本后重试")
			}
			if e.ErrCode == 45009 {
				return nil, bizErr(CodeWxQRCodeFailed,
					"生成小程序码过于频繁，请稍后再试")
			}
			return nil, &wxAPIError{Code: e.ErrCode, Msg: e.ErrMsg}
		}
	}
	if len(body) == 0 || ct == "application/json" {
		return nil, bizErr(CodeWxQRCodeFailed, "生成小程序码失败，请稍后重试")
	}
	return body, nil
}
