package database

import (
	"blog_platform/internal/config"
	"blog_platform/internal/models"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	*gorm.DB
}

// New создает подключение к БД
func New(cfg *config.Config) (*DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DbHost, cfg.DbUser, cfg.DbPassword, cfg.DbName, cfg.DbPort)

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("Ошибка подключения к БД: %w", err)
	}

	sqlBD, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("Ошибка получения экземпляра БД: %w", err)
	}

	sqlBD.SetMaxIdleConns(10)
	sqlBD.SetMaxOpenConns(100)
	sqlBD.SetConnMaxLifetime(time.Hour)

	return &DB{db}, nil
}

func (db *DB) AutoMigrate() error {
	err := db.DB.AutoMigrate(
		&models.User{},
		&models.Task{})
	if err != nil {
		return fmt.Errorf("Ошибка автоматической миграции БД: %w", err)
	}
	log.Println("Миграции выполнены успешно")
	return nil
}

func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
