package dto

// OrderListReq 作业单列表查询（司机端强制按 driver_id 过滤）
type OrderListReq struct {
	Status   *int   `json:"status" form:"status"`
	Source   *int   `json:"source" form:"source"`
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"pageSize" form:"pageSize"`
}

// OrderDetailReq 作业单详情路径参数
type OrderDetailReq struct {
	OrderId int64 `json:"orderId" uri:"id" binding:"required"`
}
