package apis

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/address/dto"
	"go-admin/app/address/response"
	"go-admin/app/address/service"
)

// 文档业务码（全局状态码表）：902 参数错误；500 为文档未定义的内部错误兜底。
const (
	docCodeParam    = service.CodeParam
	docCodeInternal = 500
)

// docMsgSuccess 文档规定的成功 message。
const docMsgSuccess = "请求响应正常"

// AddressApi APP 端地址四级接口（垃圾分类-APP 文档 v1_0_0「区域站点」）。
//
// 数据来自后台维护的 biz_region 四级字典；本模块只读不写。
// 出参严格按文档：HTTP 200 + {code, message, data}，id/name 全字符串。
type AddressApi struct {
	api.Api
}

// Provinces 省份列表（文档 /address/get_provinces）。
//
// @Summary 省份列表
// @Description 入参 userkey；出参 [{id, name}]，均为字符串
// @Tags 垃圾分类-APP-区域站点
// @Accept json
// @Produce json
// @Param body body dto.AddressReq true "userkey"
// @Success 200 {object} response.Response
// @Router /app/address/get_provinces [post]
func (e AddressApi) Provinces(c *gin.Context) {
	e.list(c, 1)
}

// Cities 城市列表（文档 /address/get_cities，入参名 provice_id 为文档原文拼写）。
//
// @Summary 城市列表
// @Description 入参 userkey + provice_id；出参 [{id, name}]，均为字符串
// @Tags 垃圾分类-APP-区域站点
// @Accept json
// @Produce json
// @Param body body dto.AddressReq true "userkey + provice_id"
// @Success 200 {object} response.Response
// @Router /app/address/get_cities [post]
func (e AddressApi) Cities(c *gin.Context) {
	e.list(c, 2)
}

// Counties 区县列表（文档 /address/get_county）。
//
// @Summary 区县列表
// @Description 入参 userkey + city_id；出参 [{id, name}]，均为字符串
// @Tags 垃圾分类-APP-区域站点
// @Accept json
// @Produce json
// @Param body body dto.AddressReq true "userkey + city_id"
// @Success 200 {object} response.Response
// @Router /app/address/get_county [post]
func (e AddressApi) Counties(c *gin.Context) {
	e.list(c, 3)
}

// Towns 乡镇/街道列表（文档 /address/get_town）。
//
// @Summary 乡镇街道列表
// @Description 入参 userkey + county_id；出参 [{id, name}]，均为字符串
// @Tags 垃圾分类-APP-区域站点
// @Accept json
// @Produce json
// @Param body body dto.AddressReq true "userkey + county_id"
// @Success 200 {object} response.Response
// @Router /app/address/get_town [post]
func (e AddressApi) Towns(c *gin.Context) {
	e.list(c, 4)
}

// list 四个接口的公共流程：userkey 非空 → 上级 ID 非空/合法/层级正确 → 查启用子级。
func (e AddressApi) list(c *gin.Context, level int) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		e.Logger.Error(err)
		response.Write(c, docCodeInternal, "系统繁忙", nil)
		return
	}

	// 文档：参数走 body、userkey 必传。省份列表只有 userkey，允许空 body，
	// 有内容时必须能解析成 JSON，否则 902。
	var req dto.AddressReq
	if c.Request.Body != nil && c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Write(c, docCodeParam, "参数错误", nil)
			return
		}
	}
	if req.Userkey == "" {
		response.Write(c, docCodeParam, "参数错误", nil)
		return
	}

	// 上级 ID：缺失 / 非法 / 不存在 / 层级不符，一律 902 参数错误
	parentId := 0
	if level > 1 {
		raw := ""
		switch level {
		case 2:
			raw = req.ProvinceId
		case 3:
			raw = req.CityId
		case 4:
			raw = req.CountyId
		}
		id, err := strconv.Atoi(raw)
		if err != nil || id <= 0 {
			response.Write(c, docCodeParam, "参数错误", nil)
			return
		}
		if code := service.CheckParent(e.Orm, level-1, id); code != 0 {
			response.Write(c, code, "参数错误", nil)
			return
		}
		parentId = id
	}

	items, err := service.RegionChildren(e.Orm, level, parentId)
	if err != nil {
		e.Logger.Error(err)
		response.Write(c, docCodeInternal, "系统繁忙", nil)
		return
	}
	response.Write(c, 200, docMsgSuccess, items)
}
