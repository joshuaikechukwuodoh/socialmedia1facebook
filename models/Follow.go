package models

// import removed: "gorm.io/gorm"

type Follow struct {
	ID          uint `gorm:"primaryKey"`
	FollowerID uint
	FollowingID uint
}
