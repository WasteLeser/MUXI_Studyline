package config

import (
	"fmt"
	"library-system/models"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// 数据库名留空时先连接 MySQL 实例，用于建库。
func openDB(name string) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		env("DB_USER", "root"),
		env("DB_PASS", "185107hll"),
		env("DB_HOST", "127.0.0.1"),
		env("DB_PORT", "3306"),
		name,
	)
	db, err := gorm.Open(mysql.Open(dsn))
	must(err)
	return db
}

// 启动失败时直接退出，避免在表没有建好时接收请求。
func must(err error) {
	if err != nil {
		panic(err)
	}
}

func InitDB() {
	name := env("DB_NAME", "library_db")
	server := openDB("")
	conn, err := server.DB()
	must(err)
	defer conn.Close()
	must(server.Exec("CREATE DATABASE IF NOT EXISTS " + name + " CHARACTER SET utf8mb4").Error)

	models.DB = openDB(name)
	must(models.DB.AutoMigrate(&models.User{}, &models.Book{}, &models.Borrow{}))

	// 只在账号不存在时填入默认值。
	admin := models.User{Username: "admin", Password: "admin123", Role: "admin"}
	must(models.DB.Where("username = ?", admin.Username).FirstOrCreate(&admin).Error)
}
