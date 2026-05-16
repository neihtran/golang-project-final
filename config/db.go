package config

import (
	"fmt"
	"log"

	"todo-app/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB(cfg DatabaseConfig) *gorm.DB {
	// DSN format: user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate models
	err = db.AutoMigrate(&domain.User{}, &domain.Task{})
	if err != nil {
		log.Printf("Warning: Failed to auto-migrate: %v", err)
	}

	return db
}
