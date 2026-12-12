package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Write 按「垃圾分类-APP」文档公共出参写响应：HTTP 200 + {code, message, data}。
//
// 与 go-admin 框架响应（body 字段为 msg）不同，文档要求的字段名是 message，
// 且「其余为异常，无 data 数据」——因此这里不用框架的 response.Response，
// 异常时不带 data 键。HTTP 状态码统一 200，业务码放 body.code，
// 与本项目 AGENTS.md / docs/contract.md「业务码放 body、HTTP 固定 200」的契约一致。
func Write(c *gin.Context, code int, message string, data interface{}) {
	body := gin.H{"code": code, "message": message}
	if code == 200 && data != nil {
		body["data"] = data
	}
	c.JSON(http.StatusOK, body)
}
