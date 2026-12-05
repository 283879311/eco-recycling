package dto

// BizRegionSearch 区域下拉查询条件。
// level 与 parentId 都是可选：省级传 level=1&parentId=0，
// 子级传 level=N&parentId=上级ID。
type BizRegionSearch struct {
	Level    *int `form:"level"`
	ParentId *int `form:"parentId"`
}

// BizRegionOption 四级联动下拉项。
type BizRegionOption struct {
	Id       int    `json:"id"`
	ParentId int    `json:"parentId"`
	Level    int    `json:"level"`
	Name     string `json:"name"`
}
