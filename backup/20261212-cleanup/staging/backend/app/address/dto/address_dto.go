package dto

// AddressReq APP 端地址接口入参（垃圾分类-APP 文档 v1_0_0「区域站点」）。
//
// 文档口径：接口一律 POST、参数走 body、userkey 必传。
// 字段名严格按文档原文，含 provice_id 的拼写（文档如此，勿“修正”）。
type AddressReq struct {
	Userkey    string `json:"userkey" form:"userkey" example:"用户唯一标识"`
	ProvinceId string `json:"provice_id" form:"provice_id" example:"省份ID（get_cities 必传）"`
	CityId     string `json:"city_id" form:"city_id" example:"城市ID（get_county 必传）"`
	CountyId   string `json:"county_id" form:"county_id" example:"区县ID（get_town 必传）"`
}
