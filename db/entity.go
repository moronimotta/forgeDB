package db

import (
	"gorm.io/gorm"
)

type Database interface {
	GetDB() *gorm.DB
}

type ConnectionConfig struct {
	Driver           string
	ConnectionString string
	// If user does not want to use connection string
	ConnectionUser     string
	ConnectionPassword string
	ConnectionDBSchema string
	ConnectionDBHost   string
	ConnectionDBPort   string
}
