package apis

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"github.com/go-admin-team/go-admin-core/v2/sdk/pkg"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)

// getStaffId 从回收人员 JWT claim 取 staffId（jwt.ExtractClaims 返回 float64/int64/json.Number 均兼容）
func getStaffId(c *gin.Context) int64 {
	claims := jwt.ExtractClaims(c)
	v := claims["staffId"]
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
	// 兼容 jwtauth 的 IdentityKey：staffId 缺失时回退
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

// getPendingOpenid 取待补资料令牌里的微信 openid。
//
// 只有 staffId=0（账号尚未创建）的令牌才算待补资料；账号建出来后
// StaffIdentityHandler 已把 staffId 解析成真实值，此时返回空串，走正常流程。
func getPendingOpenid(c *gin.Context) string {
	if getStaffId(c) != 0 {
		return ""
	}
	v, _ := jwt.ExtractClaims(c)["wxopenid"].(string)
	return v
}

// getPendingUnionid 待补资料令牌里的 unionid，可为空。
func getPendingUnionid(c *gin.Context) string {
	if getStaffId(c) != 0 {
		return ""
	}
	v, _ := jwt.ExtractClaims(c)["wxunionid"].(string)
	return v
}

// staffRoleKey 取当前登录人的角色 key。
//
// 新 token 直接带 rolekey；改造前签发的老 token 没有这个 claim，回查一次数据库兜底。
// 不做「空角色一律拒绝」：token 有效期 7 天，升级瞬间让全部在线回收员掉线不可接受。
func staffRoleKey(c *gin.Context) string {
	claims := jwt.ExtractClaims(c)
	if v, ok := claims["rolekey"].(string); ok && v != "" {
		return v
	}
	uid := getStaffId(c)
	if uid == 0 {
		return ""
	}
	db, err := pkg.GetOrm(c)
	if err != nil || db == nil {
		return ""
	}
	var key string
	db.Table("sys_user u").
		Select("r.role_key").
		Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0").
		Where("u.user_id = ? AND u.deleted_at = 0", uid).
		Scan(&key)
	return key
}

// getStaffOperator 组装操作人信息，供 service 层的范围函数（applyOrderScope）使用。
func getStaffOperator(c *gin.Context) dto.OperatorInfo {
	op := dto.OperatorInfo{UserId: int(getStaffId(c)), RoleKey: staffRoleKey(c)}
	if v, ok := jwt.ExtractClaims(c)["nice"].(string); ok {
		op.UserName = v
	}
	return op
}

// isManagerRole 小程序「管理视图」的角色集合。
//
// 管理角色与回收员共用同一账号，可在管理台与工作台之间切换视图，
// 所以这个判断只用来决定「能不能进管理台」，不用来限制现场写接口
// （现场接口由 RequireFieldWorker 按视图切换口径放行管理角色）。
func isManagerRole(roleKey string) bool {
	switch roleKey {
	case "station_chief", "station_admin", "admin":
		return true
	}
	return false
}

// isFieldWorker 能执行打卡/结算等现场回收的角色。
// 与 middleware.RequireFieldWorker 的白名单保持一致（含管理角色视图切换）。
func isFieldWorker(roleKey string) bool {
	switch roleKey {
	case "recycler", "station_chief", "station_admin", "admin":
		return true
	}
	return false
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
		case service.CodeOrderOutOfScope:
			// 跨站点访问别人的单据：语义是「无权」，不是参数错。
			fail(e, 403, be.Msg)
		default:
			fail(e, 400, be.Code+": "+be.Msg)
		}
		return true
	}
	e.Error(500, err, err.Error())
	return true
}
