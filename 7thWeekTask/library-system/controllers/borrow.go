package controllers

import (
	"net/http"

	"library-system/middleware"
	"library-system/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 谁借书由登录态决定，请求体只提供书号。
func loanRequest(c *gin.Context) models.Borrow {
	var in struct {
		BookID uint `json:"book_id"`
	}
	if c.ShouldBindJSON(&in) != nil {
		in.BookID = 0
	}
	return models.Borrow{UserID: middleware.CurrentUser(c).ID, BookID: in.BookID}
}

func BorrowBook(c *gin.Context) {
	switch loanRequest(c).Checkout() {
	case nil:
		message(c, http.StatusOK, "借书成功")
	case gorm.ErrRecordNotFound:
		message(c, http.StatusNotFound, "图书不存在")
	case models.ErrOutOfStock:
		message(c, http.StatusBadRequest, "库存不足")
	default:
		message(c, http.StatusInternalServerError, "借书失败")
	}
}

func ReturnBook(c *gin.Context) {
	switch loanRequest(c).Return() {
	case nil:
		message(c, http.StatusOK, "还书成功")
	case gorm.ErrRecordNotFound:
		message(c, http.StatusBadRequest, "没有借这本书")
	default:
		message(c, http.StatusInternalServerError, "还书失败")
	}
}

func ListBorrows(c *gin.Context) {
	user := middleware.CurrentUser(c)
	query := models.DB
	if user.Role != "admin" {
		query = query.Where("user_id = ?", user.ID)
	}
	var list []models.Borrow
	query.Find(&list)
	c.JSON(http.StatusOK, list)
}
