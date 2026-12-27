package main

import (
	"library-system/config"
	"library-system/routes"
)

func main() {
	// 初始化数据库：自动建库、建表、创建默认管理员
	config.InitDB()

	// 注册路由并启动服务
	r := routes.SetupRouter()
	r.Run(":8080")
}
