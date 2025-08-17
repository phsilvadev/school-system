package domain

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID uint `gorm:"primaryKey;autoIncrement"`
	Email     string `gorm:"unique;not null"`
	Password  string `gorm:"not null"`
	RoleID    string `gorm:"type:uuid;not null"`  // Chave estrangeira
	Role      Role   `gorm:"foreignKey:RoleID"`  // Referência à struct Role
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}


