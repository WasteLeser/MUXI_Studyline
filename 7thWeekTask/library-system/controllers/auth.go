package controllers

import (
	"net/http"

	"library-system/middleware"
	"library-system/models"

	"github.com/gin-gonic/gin"
)

// 只有用户名和密码来自客户端，注册时由后端决定角色。
type credentials struct {
	Username string
	Password string
}

func Register(c *gin.Context) {
	var in credentials
	if c.ShouldBindJSON(&in) != nil || in.Username == "" || in.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "用户名和密码不能为空"})
		return
	}
	u := models.User{Username: in.Username, Password: in.Password, Role: "user"}
	if models.DB.Create(&u).Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "用户名已存在"})
		return
	}
	c.Header("X-User-Role", u.Role)
	c.JSON(http.StatusOK, gin.H{"msg": "注册成功", "role": u.Role})
}

func Login(c *gin.Context) {
	var in credentials
	var u models.User
	if c.ShouldBindJSON(&in) != nil ||
		models.DB.Where("username = ? AND password = ?", in.Username, in.Password).First(&u).Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "用户名或密码错误"})
		return
	}
	c.Header("X-User-Role", u.Role)
	c.JSON(http.StatusOK, gin.H{"token": middleware.NewToken(u), "role": u.Role})
}

func Me(c *gin.Context) {
	u := middleware.CurrentUser(c)
	c.JSON(http.StatusOK, gin.H{"id": u.ID, "username": u.Username, "role": u.Role})
}

// message 仅用于登录后的消息响应，图书和记录仍直接返回对象或数组。
func message(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"msg": msg, "role": middleware.CurrentUser(c).Role})
}
