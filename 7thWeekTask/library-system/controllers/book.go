package controllers

import (
	"net/http"

	"library-system/middleware"
	"library-system/models"

	"github.com/gin-gonic/gin"
)

func ListBooks(c *gin.Context) {
	var books []models.Book
	models.DB.Find(&books)
	c.JSON(http.StatusOK, books)
}

// 详情和修改共用同一条按路径 ID 查书的规则。
func findBook(c *gin.Context) *models.Book {
	var book models.Book
	if models.DB.First(&book, "id = ?", c.Param("id")).Error != nil {
		message(c, http.StatusNotFound, "图书不存在")
		return nil
	}
	return &book
}

func GetBook(c *gin.Context) {
	if book := findBook(c); book != nil {
		c.JSON(http.StatusOK, book)
	}
}

func CreateBook(c *gin.Context) {
	var book models.Book
	if c.ShouldBindJSON(&book) != nil || book.Title == "" {
		message(c, http.StatusBadRequest, "参数错误")
		return
	}
	book.ID = 0
	if models.DB.Create(&book).Error != nil {
		message(c, http.StatusInternalServerError, "添加失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "添加成功", "data": book, "role": middleware.CurrentUser(c).Role})
}

func UpdateBook(c *gin.Context) {
	book := findBook(c)
	if book == nil {
		return
	}
	// nil 表示没有传这个字段。传 stock: 0 时指针非空，GORM 也会更新。
	var changes struct {
		Title  *string
		Author *string
		Stock  *int
	}
	if c.ShouldBindJSON(&changes) != nil {
		message(c, http.StatusBadRequest, "参数错误")
		return
	}
	if models.DB.Model(book).Updates(changes).Error != nil {
		message(c, http.StatusInternalServerError, "修改失败")
		return
	}
	message(c, http.StatusOK, "修改成功")
}

func DeleteBook(c *gin.Context) {
	if models.DB.Delete(&models.Book{}, "id = ?", c.Param("id")).Error != nil {
		message(c, http.StatusInternalServerError, "删除失败")
		return
	}
	message(c, http.StatusOK, "删除成功")
}
