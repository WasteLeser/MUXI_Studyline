package models

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var forUpdate = clause.Locking{Strength: "UPDATE"}
var ErrOutOfStock = errors.New("库存不足")

// Checkout 借书。事务内只用 tx，任一步返回错误都会回滚。
func (loan Borrow) Checkout() error {
	return DB.Transaction(func(tx *gorm.DB) error {
		// 先锁住这本书，再判断库存，避免两个人同时借走最后一本。
		var book Book
		if err := tx.Clauses(forUpdate).First(&book, loan.BookID).Error; err != nil {
			return err
		}
		if book.Stock <= 0 {
			return ErrOutOfStock
		}
		if err := tx.Model(&book).Update("stock", book.Stock-1).Error; err != nil {
			return err
		}
		loan.Status = "borrowed"
		return tx.Create(&loan).Error
	})
}

// Return 每次只归还本人最早的一条未还记录。
func (loan Borrow) Return() error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var record Borrow
		err := tx.Clauses(forUpdate).
			Where("user_id = ? AND book_id = ? AND status = ?", loan.UserID, loan.BookID, "borrowed").
			First(&record).Error
		if err != nil {
			return err
		}
		if err := tx.Model(&record).Update("status", "returned").Error; err != nil {
			return err
		}
		return tx.Model(&Book{}).Where("id = ?", loan.BookID).Update("stock", gorm.Expr("stock + 1")).Error
	})
}
