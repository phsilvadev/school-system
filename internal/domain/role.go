package domain

type Role struct {
	ID          uint         `gorm:"primaryKey;autoIncrement"`
	Name        string       `gorm:"unique;not null"`
	Permissions []Permission `gorm:"many2many:role_permissions"` // relacionamento N:N
}