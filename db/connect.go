package db

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(connectionConfigInput ConnectionConfig, entities ...interface{}) (Database, error) {
	var gormDB *gorm.DB
	var err error

	var connString string
	if connectionConfigInput.ConnectionString != "" {
		connString = connectionConfigInput.ConnectionString
	} else {
		switch connectionConfigInput.Driver {
		case "postgres":
			connString = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
				connectionConfigInput.ConnectionDBHost,
				connectionConfigInput.ConnectionDBPort,
				connectionConfigInput.ConnectionUser,
				connectionConfigInput.ConnectionPassword,
				connectionConfigInput.ConnectionDBSchema)
		case "mysql":
			connString = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
				connectionConfigInput.ConnectionUser,
				connectionConfigInput.ConnectionPassword,
				connectionConfigInput.ConnectionDBHost,
				connectionConfigInput.ConnectionDBPort,
				connectionConfigInput.ConnectionDBSchema)
		}
	}

	switch connectionConfigInput.Driver {
	case "postgres":
		gormDB, err = gorm.Open(postgres.Open(connString), &gorm.Config{})
	case "mysql":
		gormDB, err = gorm.Open(mysql.Open(connString), &gorm.Config{})
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", connectionConfigInput.Driver)
	}

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		if err := gormDB.AutoMigrate(entities...); err != nil {
			log.Fatalf("Error migrating database: %v", err)
		}
	}

	return &CurrentDatabase{DB: gormDB}, nil
}
