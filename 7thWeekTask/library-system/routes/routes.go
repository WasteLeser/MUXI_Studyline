package routes

import (
	"library-system/controllers"
	"library-system/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	// 静态页面：文件放在程序工作目录下的 files 目录里
	r.StaticFile("/christmas.html", "./files/christmas.html")

	api := r.Group("/api")
	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	// 子组继承父组的路径和中间件，管理员也必须先登录。
	auth := api.Group("", middleware.Auth())
	auth.GET("/me", controllers.Me)
	auth.GET("/books", controllers.ListBooks)
	auth.GET("/books/:id", controllers.GetBook)
	auth.GET("/borrows", controllers.ListBorrows)
	auth.POST("/borrow", controllers.BorrowBook)
	auth.POST("/return", controllers.ReturnBook)

	admin := auth.Group("", middleware.AdminOnly())
	admin.POST("/books", controllers.CreateBook)
	admin.PUT("/books/:id", controllers.UpdateBook)
	admin.DELETE("/books/:id", controllers.DeleteBook)
	return r
}
