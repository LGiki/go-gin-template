package scopes

import "gorm.io/gorm"

func Paginate(pageNum int, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset((pageNum - 1) * pageSize).Limit(pageSize)
	}
}
