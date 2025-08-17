package seed

import (
	"school/system/internal/domain"

	"gorm.io/gorm"
)


func SeedPermission(db *gorm.DB) error{
	permissions := []domain.Permission{
		{Name: "can_view_students"},
		{Name: "can_create_students"},
		{Name: "can_edit_students"},
		{Name: "can_delete_students"},
	}

	for _, perm := range permissions{
		var existing domain.Permission
		if err := db.Where("name = ?", perm.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&perm).Error; err != nil {
				return err
			}
		}
	}

	return nil
}