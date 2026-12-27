package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS 允许前端页面跨域调用接口。
// 本项目用 Authorization 头传 token，不使用 Cookie，所以允许来源设为 * 即可。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Header("Access-Control-Expose-Headers", "X-User-Role")
		c.Header("Access-Control-Max-Age", "86400")

		// 浏览器在跨域且带自定义请求头时会先发 OPTIONS 预检请求
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
