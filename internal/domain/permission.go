package domain

type Permission struct {
	ID   uint   `gorm:"primaryKey;autoIncrement"`
	Name string `gorm:"unique;not null"` // ex: "can_create_student"
}