package seeds

import (
	"log"
	"user-service/internal/core/domain/model"

	"gorm.io/gorm"
)

func SeedRole(db *gorm.DB) {
	roles := []model.Role{
		{Name: "Super Admin"},
		{Name: "Customer"},
	}

	for _, role := range roles {
		var existingRole model.Role
		if err := db.Where("name = ?", role.Name).First(&existingRole).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				db.Create(&role)
				log.Printf("Seeded role created: %s", role.Name)
			}
		}
	}
}
