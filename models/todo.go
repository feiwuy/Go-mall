package models

import (
	"time"

	"gorm.io/gorm"
)

type TodoList struct {
	gorm.Model
	Title     string     `gorm:"not null;required"`
	Content   string     `gorm:"not null"`
	Completed bool       `gorm:"not null"`
	Deadline  *time.Time // deadline可选, 可为空
	UserID    uint       `gorm:"index;not null"` // 外键. 落在todo_lists上
}
