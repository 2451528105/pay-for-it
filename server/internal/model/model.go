package model

import "gorm.io/gorm"

func AutoMigrate(db *gorm.DB) (err error) {
	return db.AutoMigrate(&User{}, &Room{})
}
