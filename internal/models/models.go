package models

import (
	"time"

	"gorm.io/gorm"
)

// User представляет модель пользователя
type User struct {
	ID       uint   `json:"id" gorm:"PrimaryKey"`
	Username string `json:"username" gorm:"uniqueIndex;not null"`
	Email    string `json:"email" gorm:"uniqueIndex;not null"`
	Password string `json:"-" gorm:"not null"`

	Tasks     []Task         `json:"tasks" gorm:"ForeignKey:UserID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Task представляет модель задачи
type Task struct {
	ID          uint           `json:"id" gorm:"PrimaryKey"`
	UserID      uint           `json:"userID" gorm:"not null;index"`
	Title       string         `json:"title" gorm:"not null"`
	Description string         `json:"description" gorm:"not_null"`
	Status      string         `json:"status" gorm:"default:'pending''"`
	Priority    string         `json:"priority" gorm:"default:'medium'"`
	DueDate     *time.Time     `json:"due_date"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}
