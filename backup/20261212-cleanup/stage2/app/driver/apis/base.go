package apis

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"go-admin/app/biz/service"
)

// getDriverId 从司机 JWT claim 取 driverId（jwt.ExtractClaims 返回 float64/int64/json.Number 均兼容）
func getDriverId(c *gin.Context) int64 {
	claims := jwt.ExtractClaims(c)
	v := claims["driverId"]
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	case json.Number:
		n, _ := strconv.ParseInt(string(x), 10, 64)
		return n
	}
	// 兼容 jwtauth 的 IdentityKey：driverId 缺失时回退
	if v == nil {
		if id := claims[jwt.IdentityKey]; id != nil {
			switch x := id.(type) {
			case float64:
				return int64(x)
			case int64:
				return x
			case int:
				return int64(x)
			case json.Number:
				n, _ := strconv.ParseInt(string(x), 10, 64)
				return n
			}
		}
	}
	return 0
}

// ok 统一成功响应：走 api.Api.OK -> response.OK，HTTP 200 + body code 200。
func ok(e *api.Api, data interface{}, msg string) {
	e.OK(data, msg)
}

// pageOK 分页响应：data 内含 count/pageIndex/pageSize/list，符合框架契约。
func pageOK(e *api.Api, list interface{}, count int, pageIndex, pageSize int, msg string) {
	e.PageOK(list, count, pageIndex, pageSize, msg)
}

// fail 统一业务失败：HTTP 200 + body code（go-admin 响应契约，不写自定义 c.JSON）。
func fail(e *api.Api, code int, msg string) {
	e.Error(code, nil, msg)
}

// conflict 状态冲突/幂等进行中：body code 409，HTTP 仍为 200。
// AGENTS.md / docs/contract.md 明确 response.Error 固定 HTTP 200；
// 业务码放在 body.code，前端 request 拦截器按 body.code 处理。
func conflict(e *api.Api, code int, msg string) {
	fail(e, code, msg)
}

// handleBizErr 把 service 层 BizError 映射到统一响应（409 仅两场景，体现在 body code）。
func handleBizErr(e *api.Api, err error) bool {
	if err == nil {
		return false
	}
	var be *service.BizError
	if errors.As(err, &be) {
		switch be.Code {
		case service.CodeOrderStatusInvalid:
			conflict(e, 409, be.Msg)
		default:
			fail(e, 400, be.Code+": "+be.Msg)
		}
		return true
	}
	e.Error(500, err, err.Error())
	return true
}
