package apis

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	"go-admin/common/actions"
)

// 扫码绑定微信的接口层。
//
// 后台三个（需要登录 + 数据范围）：出码、解绑、查状态。
// 小程序端两个（免登录）：读码里的目标员工、提交绑定。
// 小程序端不能要求登录态——员工正是因为「微信还没绑上」才来扫码，
// 此时他手里没有可用的微信身份；授权依据是后台发的一次性码本身。

// CreateBindQR 后台给员工生成绑定微信的小程序码
// @Summary 生成微信绑定码
// @Tags 大件垃圾清运-站点设置
// @Param id path int true "员工用户ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/{id}/bind-qrcode [post]
// @Security Bearer
func (e AdminStaffApi) CreateBindQR(c *gin.Context) {
	s := service.BizStaff{}
	if err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		e.Error(400, err, "员工ID不合法")
		return
	}

	res, err := s.CreateBindQR(id, requestOperator(c), actions.GetPermissionFromContext(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(res, "已生成绑定码")
}

// UnbindWechat 解绑员工微信
// @Summary 解绑微信
// @Tags 大件垃圾清运-站点设置
// @Param id path int true "员工用户ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/{id}/unbind-wechat [post]
// @Security Bearer
func (e AdminStaffApi) UnbindWechat(c *gin.Context) {
	s := service.BizStaff{}
	if err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		e.Error(400, err, "员工ID不合法")
		return
	}

	if err := s.UnbindWechat(id, requestOperator(c), actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "已解绑")
}

// WxBindStatus 查询员工微信绑定状态（后台弹窗轮询用）
// @Summary 微信绑定状态
// @Tags 大件垃圾清运-站点设置
// @Param id path int true "员工用户ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/{id}/wx-bind-status [get]
// @Security Bearer
func (e AdminStaffApi) WxBindStatus(c *gin.Context) {
	s := service.BizStaff{}
	if err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		e.Error(400, err, "员工ID不合法")
		return
	}

	bound, err := s.WxBindStatus(id, requestOperator(c), actions.GetPermissionFromContext(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(gin.H{"bound": bound}, "ok")
}

// StaffBindApi 小程序端的扫码绑定入口（免登录）。
type StaffBindApi struct {
	api.Api
}

// QRInfo 读出绑定码指向的员工，供确认页展示
// @Summary 绑定码信息
// @Tags 大件垃圾清运-回收端
// @Param scene query string true "绑定码"
// @Success 200 {object} response.Response
// @Router /app/staff/bind-qr-info [get]
func (e StaffBindApi) QRInfo(c *gin.Context) {
	s := service.BizStaff{}
	if err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	res, err := s.BindQRInfo(c.Query("scene"))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(res, "ok")
}

// BindByQR 提交绑定：把当前微信绑到码指向的员工账号
// @Summary 扫码绑定微信
// @Tags 大件垃圾清运-回收端
// @Param data body dto.StaffBindByQRReq true "绑定参数"
// @Success 200 {object} response.Response
// @Router /app/staff/bind-wechat-by-qr [post]
func (e StaffBindApi) BindByQR(c *gin.Context) {
	s := service.BizStaff{}
	req := dto.StaffBindByQRReq{}
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}

	res, err := s.BindByQR(req.Scene, req.Code)
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(res, "绑定成功")
}
