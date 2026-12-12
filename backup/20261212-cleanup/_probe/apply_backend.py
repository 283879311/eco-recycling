from pathlib import Path
import sys

BASE = Path('/home/hp/go-admin/backend/app/biz')

def patch(rel, old, new, label):
    p = BASE / rel
    s = p.read_text(encoding='utf-8')
    n = s.count(old)
    if n != 1:
        print('FAIL %s: occurrences=%d' % (label, n))
        sys.exit(1)
    p.write_text(s.replace(old, new, 1), encoding='utf-8')
    print('OK ' + label)

def append_if_missing(rel, marker, text, label):
    p = BASE / rel
    s = p.read_text(encoding='utf-8')
    if marker in s:
        print('SKIP ' + label + ': already applied')
        return
    p.write_text(s.rstrip('\n') + '\n\n' + text.strip('\n') + '\n', encoding='utf-8')
    print('OK ' + label)

# ---- dto/admin_dto.go ----
dto_anchor = '''// CreateOrderReq 后台录单（初始状态 10）
// UpdateOrderStatusReq 回收单列表手动改状态：四个状态自由互改。
type UpdateOrderStatusReq struct {
\tStatus int `json:"status"`
}
'''
dto_new = dto_anchor + '''
// UpdateOrderReq 后台编辑回收单：字段口径与录单一致，状态允许四态自由互改。
type UpdateOrderReq struct {
\tDriverId    int64      `json:"driverId" binding:"required"`
\tSource      int        `json:"source" binding:"required"`
\tStatus      int        `json:"status"`
\tPlanAddress *string    `json:"planAddress"`
\tPlanLng     *float64   `json:"planLng"`
\tPlanLat     *float64   `json:"planLat"`
\tAppointTime *time.Time `json:"appointTime"`
\tGoodsDesc   *string    `json:"goodsDesc"`
\tRemark      *string    `json:"remark"`
\tImages      []string   `json:"images"`
\tTotalWeight *float64   `json:"totalWeight"`
}

// DeleteOrderReq 批量硬删除回收单：ids 为逗号分隔的主键串。
type DeleteOrderReq struct {
\tIds string `form:"ids" binding:"required"`
}

// OperatorInfo 操作人上下文：由 HTTP 层采集，Service 只负责落库与日志。
type OperatorInfo struct {
\tUserId   int
\tUserName string
\tRoleKey  string
\tIP       string
\tURL      string
}
'''
patch('dto/admin_dto.go', dto_anchor, dto_new, 'dto: update/delete/operator')

# ---- service/admin_service.go imports ----
svc_import_old = '''import (
\t"strings"

\t"errors"
\t"sort"
'''
svc_import_new = '''import (
\t"encoding/json"
\t"fmt"
\t"strings"

\t"errors"
\t"sort"
'''
patch('service/admin_service.go', svc_import_old, svc_import_new, 'service: imports')

service_methods = r'''
// validateOrderFields 录单/编辑共用的业务校验。
func validateOrderFields(db *gorm.DB, driverId int64, source, status int, images []string, weight *float64) error {
    if driverId <= 0 {
        return bizErr("DRIVER_INVALID", "指派司机不能为空")
    }
    if source <= 0 || source >= models.SourceSelfBuilt {
        return bizErr("SOURCE_INVALID", "来源无效（仅允许 1 物业 / 2 街道 / 3 公司清运计划）")
    }
    switch status {
    case models.OrderStatusPending, models.OrderStatusActive, models.OrderStatusSettled, models.OrderStatusCancelled:
    default:
        return bizErr("STATUS_INVALID", "订单状态无效")
    }
    var n int64
    if err := db.Table("sys_user").Where("user_id = ? AND deleted_at = 0", driverId).Count(&n).Error; err != nil {
        return err
    }
    if n == 0 {
        return bizErr("DRIVER_NOT_FOUND", "指派司机不存在")
    }
    if len(images) > 6 {
        return bizErr("IMAGES_TOO_MANY", "现场图片最多上传 6 张")
    }
    for _, img := range images {
        if !strings.HasPrefix(img, "/static/uploadfile/") {
            return bizErr("IMAGE_INVALID", "图片地址无效，请重新上传")
        }
    }
    if weight != nil && (*weight < 0 || *weight > 999999) {
        return bizErr("WEIGHT_INVALID", "总重量无效（0-999999 kg）")
    }
    return nil
}

// orderSnapshot 编辑日志的字段快照，只取可编辑的基础字段。
func orderSnapshot(o *models.BizOrder) string {
    b, _ := json.Marshal(map[string]interface{}{
        "driverId": o.DriverId, "source": o.Source, "status": o.Status,
        "planAddress": o.PlanAddress, "planLng": o.PlanLng, "planLat": o.PlanLat,
        "appointTime": o.AppointTime, "goodsDesc": o.GoodsDesc, "remark": o.Remark,
        "images": o.Images, "totalWeight": o.TotalWeight,
    })
    return string(b)
}

// writeOrderOperaLog 写后台「操作日志」：编辑记前后快照，删除记订单号。
func (e *AdminService) writeOrderOperaLog(op dto.OperatorInfo, title, method, requestMethod, param string) {
    at := now()
    err := e.Orm.Table("sys_opera_log").Create(map[string]interface{}{
        "title": title, "business_type": "回收单", "method": method,
        "request_method": requestMethod, "operator_type": "0",
        "oper_name": op.UserName, "oper_url": op.URL, "oper_ip": op.IP,
        "oper_param": param, "status": "1", "oper_time": at,
        "json_result": "", "remark": "", "created_at": at, "updated_at": at,
        "create_by": op.UserId, "update_by": op.UserId,
    }).Error
    if err != nil {
        e.Log.Errorf("write order opera log failed: %s", err)
    }
}

// UpdateOrder 后台编辑回收单：校验后更新基础字段，并记录变更前后的操作日志。
// 数据权限沿用列表口径——员工只能编辑自己可见的单据。
func (e *AdminService) UpdateOrder(id int64, req *dto.UpdateOrderReq, op dto.OperatorInfo, p *actions.DataPermission) error {
    var old models.BizOrder
    q := e.Orm.Model(&models.BizOrder{}).Where("id = ? AND deleted_at = 0", id)
    if p != nil {
        q = q.Scopes(actions.Permission(models.BizOrder{}.TableName(), p))
    }
    if err := q.First(&old).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return ErrNotFound
        }
        return err
    }
    if err := validateOrderFields(e.Orm, req.DriverId, req.Source, req.Status, req.Images, req.TotalWeight); err != nil {
        return err
    }
    before := orderSnapshot(&old)
    images := ""
    if len(req.Images) > 0 {
        b, _ := json.Marshal(req.Images)
        images = string(b)
    }
    updates := map[string]interface{}{
        "driver_id": req.DriverId, "source": req.Source, "status": req.Status,
        "plan_address": req.PlanAddress, "plan_lng": req.PlanLng, "plan_lat": req.PlanLat,
        "appoint_time": req.AppointTime, "goods_desc": req.GoodsDesc, "remark": req.Remark,
        "images": images, "total_weight": req.TotalWeight, "update_by": op.UserId,
    }
    if err := e.Orm.Model(&models.BizOrder{}).Where("id = ? AND deleted_at = 0", id).Updates(updates).Error; err != nil {
        e.Log.Errorf("update order %d error: %s", id, err)
        return err
    }
    var fresh models.BizOrder
    if err := e.Orm.Where("id = ?", id).First(&fresh).Error; err != nil {
        return err
    }
    param := fmt.Sprintf("{\"orderNo\":%q,\"before\":%s,\"after\":%s}", old.OrderNo, before, orderSnapshot(&fresh))
    e.writeOrderOperaLog(op, "回收单编辑", "AdminService.UpdateOrder", "PUT", param)
    return nil
}

// HardDeleteOrders 全局管理员专用：物理删除订单及其装车/回场/货物明细。
func (e *AdminService) HardDeleteOrders(ids []int64, op dto.OperatorInfo) error {
    if len(ids) == 0 {
        return bizErr("IDS_INVALID", "请选择要删除的回收单")
    }
    var orders []models.BizOrder
    if err := e.Orm.Where("id IN ? AND deleted_at = 0", ids).Find(&orders).Error; err != nil {
        return err
    }
    if len(orders) == 0 {
        return ErrNotFound
    }
    realIds := make([]int64, 0, len(orders))
    orderNos := make([]string, 0, len(orders))
    for _, o := range orders {
        realIds = append(realIds, o.Id)
        orderNos = append(orderNos, o.OrderNo)
    }
    var loadIds, settleIds []int64
    if err := e.Orm.Table("biz_order_load_record").Where("order_id IN ?", realIds).Pluck("id", &loadIds).Error; err != nil {
        return err
    }
    if err := e.Orm.Table("biz_order_settle_record").Where("order_id IN ?", realIds).Pluck("id", &settleIds).Error; err != nil {
        return err
    }
    tx := e.Orm.Begin()
    if tx.Error != nil {
        return tx.Error
    }
    if err := tx.Exec("DELETE FROM biz_record_goods WHERE (record_type = ? AND record_id IN ?) OR (record_type = ? AND record_id IN ?)",
        models.RecordTypeLoad, loadIds, models.RecordTypeSettle, settleIds).Error; err != nil {
        tx.Rollback()
        return err
    }
    if err := tx.Exec("DELETE FROM biz_order_load_record WHERE order_id IN ?", realIds).Error; err != nil {
        tx.Rollback()
        return err
    }
    if err := tx.Exec("DELETE FROM biz_order_settle_record WHERE order_id IN ?", realIds).Error; err != nil {
        tx.Rollback()
        return err
    }
    if err := tx.Exec("DELETE FROM biz_order WHERE id IN ?", realIds).Error; err != nil {
        tx.Rollback()
        return err
    }
    if err := tx.Commit().Error; err != nil {
        return err
    }
    b, _ := json.Marshal(orderNos)
    e.writeOrderOperaLog(op, "回收单删除", "AdminService.HardDeleteOrders", "DELETE", fmt.Sprintf("{\"orderNos\":%s}", string(b)))
    return nil
}
'''
append_if_missing('service/admin_service.go', 'func (e *AdminService) UpdateOrder(', service_methods, 'service: update/delete methods')

# ---- apis/admin_api.go imports ----
api_import_old = '''import (
\t"errors"

\t"github.com/gin-gonic/gin"
'''
api_import_new = '''import (
\t"errors"
\t"strconv"
\t"strings"

\t"github.com/gin-gonic/gin"
'''
patch('apis/admin_api.go', api_import_old, api_import_new, 'api: imports')

api_methods = r'''
// Update 后台编辑回收单
// @Summary 编辑回收单
// @Tags 大件垃圾清运-作业单
// @Accept application/json
// @Param data body dto.UpdateOrderReq true "data"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order/{id} [put]
// @Security Bearer
func (e AdminOrderApi) Update(c *gin.Context) {
    s := service.AdminService{}
    req := dto.UpdateOrderReq{}
    err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
    if err != nil {
        e.Error(500, err, err.Error())
        return
    }
    id, ok := parsePathId(c)
    if !ok {
        return
    }
    if err := s.UpdateOrder(int64(id), &req, operatorFrom(c), actions.GetPermissionFromContext(c)); err != nil {
        writeError(&e.Api, err)
        return
    }
    e.OK(nil, "更新成功")
}

// Delete 批量硬删除回收单：仅全局管理员（rolekey=admin）可用。
// @Summary 硬删除回收单
// @Tags 大件垃圾清运-作业单
// @Param ids query string true "逗号分隔的订单ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order [delete]
// @Security Bearer
func (e AdminOrderApi) Delete(c *gin.Context) {
    if user.GetRoleName(c) != "admin" {
        e.Error(403, errors.New("forbidden"), "仅全局管理员可删除回收单")
        return
    }
    req := dto.DeleteOrderReq{}
    s := service.AdminService{}
    err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Form).MakeService(&s.Service).Errors
    if err != nil {
        e.Error(500, err, err.Error())
        return
    }
    ids := parseOrderIds(req.Ids)
    if len(ids) == 0 {
        e.Error(400, errors.New("bad ids"), "请选择要删除的回收单")
        return
    }
    if err := s.HardDeleteOrders(ids, operatorFrom(c)); err != nil {
        writeError(&e.Api, err)
        return
    }
    e.OK(nil, "删除成功")
}

// operatorFrom 汇总操作人上下文，供 Service 写审计日志。
func operatorFrom(c *gin.Context) dto.OperatorInfo {
    return dto.OperatorInfo{
        UserId: user.GetUserId(c), UserName: user.GetUserName(c),
        RoleKey: user.GetRoleName(c), IP: c.ClientIP(), URL: c.Request.URL.Path,
    }
}

// parseOrderIds 把 query 里的 "1,2,3" 解析为正整数主键。
func parseOrderIds(raw string) []int64 {
    out := make([]int64, 0)
    for _, part := range strings.Split(raw, ",") {
        v, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
        if err == nil && v > 0 {
            out = append(out, v)
        }
    }
    return out
}
'''
append_if_missing('apis/admin_api.go', 'func (e AdminOrderApi) Update(', api_methods, 'api: update/delete handlers')

# ---- router/biz_router.go ----
router_old = '\t\torder.PUT("/:id/status", api.UpdateStatus)\n'
router_new = router_old + '\t\torder.PUT("/:id", api.Update)\n\t\torder.DELETE("", api.Delete)\n'
patch('router/biz_router.go', router_old, router_new, 'router: update/delete routes')

print('BACKEND PATCH DONE')
