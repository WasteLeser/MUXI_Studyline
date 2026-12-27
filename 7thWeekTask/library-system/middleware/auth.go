package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"library-system/models"
)

// sync.Map 支持多个请求同时读写，键是 token，值是 models.User。
var tokens sync.Map

func NewToken(u models.User) string {
	token := fmt.Sprint(time.Now().UnixNano())
	u.Password = ""
	tokens.Store(token, u)
	return token
}

// Auth 登录校验：没登录返回 401
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := tokens.Load(c.GetHeader("Authorization"))
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "请先登录"})
			return
		}
		c.Set("user", u)
		c.Header("X-User-Role", CurrentUser(c).Role)
		c.Next()
	}
}

// CurrentUser 只在 Auth 通过之后使用。
func CurrentUser(c *gin.Context) models.User {
	return c.MustGet("user").(models.User)
}

// AdminOnly 管理员校验：不是管理员返回 403
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := CurrentUser(c)
		if u.Role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "需要管理员权限", "role": u.Role})
			return
		}
		c.Next()
	}
}
