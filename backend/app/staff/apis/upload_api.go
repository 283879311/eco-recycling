package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	otherapis "go-admin/app/other/apis"
)

type UploadApi struct {
	api.Api
}

// Upload 回收人员端专用上传（3.4）：复用后台 File handler 逻辑，不复用其 admin JWT 中间件。
// type: 1单图 / 2多图 / 3base64，限 9 张 10MB 由小程序端约束，后端沿用框架上传能力。
func (e UploadApi) Upload(c *gin.Context) {
	e.MakeContext(c).MakeOrm()
	f := otherapis.File{}
	f.UploadFile(c)
}
