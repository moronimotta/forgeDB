package db

import "gorm.io/gorm"

type CurrentDatabase struct {
	DB *gorm.DB
}

func (c *CurrentDatabase) GetDB() *gorm.DB {
	return c.DB
}
