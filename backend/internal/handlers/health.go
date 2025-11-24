package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheck 健康检查端点
// 用于检查服务器是否正常运行
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"状态": "正常",
		"消息": "服务器运行正常",
	})
}
