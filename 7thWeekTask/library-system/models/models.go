package models

import "gorm.io/gorm"

// DB 是全局数据库连接，在 main 启动时由 config.InitDB 初始化
var DB *gorm.DB

// User 用户表，Role 为 admin 的是管理员，user 是普通用户
type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique"`
	Password string
	Role     string
}

// Book 图书表
type Book struct {
	ID     uint `gorm:"primaryKey"`
	Title  string
	Author string
	Stock  int
}

// Borrow 借阅记录表
type Borrow struct {
	ID     uint `gorm:"primaryKey"`
	UserID uint
	BookID uint
	Status string // borrowed 借出中，returned 已归还
}
