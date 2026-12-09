package apis

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"go-admin/app/biz/service"
)

type DictApi struct {
	api.Api
}

// GoodsCategory 货物分类（3.7）：与后台「分类设置」同源，读 biz_goods_category。
//
// 原先读的是 sys_dict_data 里 goods_category 那份静态字典，与后台「分类设置」页面
// （biz_goods_category，带积分/价格/服务类型的树形分类）是两份独立数据：运营在后台
// 维护的分类，司机在小程序里根本选不到。改成读同一张表后只有一个真相源。
//
// 出参仍保留 dictCode / dictLabel / dictValue 三个字段名：已发布过的旧版小程序只认
// 这几个名字，直接换结构会让旧客户端下拉变成空白。
func (e DictApi) GoodsCategory(c *gin.Context) {
	err := e.MakeContext(c).MakeOrm().Errors
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}

	var rows []struct {
		Id   int64  `json:"id"`
		Pid  int64  `json:"pid"`
		Lev  int    `json:"lev"`
		Name string `json:"name"`
	}
	// 按 lev 排序：父级一定排在子级前面，前端拿到的顺序就是下拉里的展示顺序。
	err = e.Orm.Table("biz_goods_category").
		Select("id, pid, lev, name").
		Where("status = 1 AND deleted_at = 0").
		Order("lev ASC, sort ASC, id ASC").Scan(&rows).Error
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}

	// 两级树：先把 id→name 铺平，子级再拼「父 / 子」。
	// 运营若加了三级，这里只会取到直接父级名，但仍能看出归属；真要支持 N 级再改递归。
	nameById := make(map[int64]string, len(rows))
	for _, r := range rows {
		nameById[r.Id] = r.Name
	}

	type item struct {
		DictCode  int64  `json:"dictCode"`
		DictLabel string `json:"dictLabel"`
		DictValue string `json:"dictValue"`
		Id        int64  `json:"id"`
		Pid       int64  `json:"pid"`
		Lev       int    `json:"lev"`
		Name      string `json:"name"`
		Path      string `json:"path"`
	}
	list := make([]item, 0, len(rows))
	for _, r := range rows {
		label := r.Name
		if r.Pid != 0 {
			if pn, ok := nameById[r.Pid]; ok {
				label = pn + " / " + r.Name
			}
		}
		list = append(list, item{
			DictCode:  r.Id,
			DictLabel: label,
			DictValue: strconv.FormatInt(r.Id, 10),
			Id:        r.Id,
			Pid:       r.Pid,
			Lev:       r.Lev,
			Name:      r.Name,
			Path:      label,
		})
	}
	ok(&e.Api, list, "查询成功")
}

// CheckRecords 我的打卡记录（3.8）
func (e DictApi) CheckRecords(c *gin.Context) {
	var req struct {
		Page     int    `form:"page"`
		PageSize int    `form:"pageSize"`
		Type     string `form:"type"`
	}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).Errors
	if err != nil {
		e.Error(400, err, err.Error())
		return
	}
	driverId := getStaffId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	loads, settles, err := service.NewOrderService(e.Orm).CheckRecords(driverId, req.Type, req.Page, req.PageSize)
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	ok(&e.Api, gin.H{"loadRecords": loads, "settleRecords": settles}, "查询成功")
}
