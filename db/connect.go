package db

import (
	"fmt"
	"log"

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
		connString = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
			connectionConfigInput.ConnectionDBHost,
			connectionConfigInput.ConnectionDBPort,
			connectionConfigInput.ConnectionUser,
			connectionConfigInput.ConnectionPassword,
			connectionConfigInput.ConnectionDBSchema)
	}

	switch connectionConfigInput.Driver {
	case "postgres":
		gormDB, err = gorm.Open(postgres.Open(connString), &gorm.Config{})
	default:
		return nil, nil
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
