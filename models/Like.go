
package models

type Like struct {
	ID     uint `gorm:"primaryKey"`
	UserID uint
	PostID uint
}
