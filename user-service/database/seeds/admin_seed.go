package seeds

import (
	"log"
	"user-service/internal/core/domain/model"
	"user-service/utils/conv"

	"gorm.io/gorm"
)

func SeedAdmin(db *gorm.DB) {
	// Implementation for seeding admin user
	bytes, err := conv.HashPassword("admin123")
	if err != nil {
		log.Printf("%s: %v", err.Error(), err)
	}

	modelRole := model.Role{}
	err = db.Where("name = ?", "Super Admin").First(&modelRole).Error
	if err != nil {
		log.Printf("Role 'Super Admin' not found: %v", err)
		return
	}

	admin := model.User{
		Name:       "Super Admin",
		Email:      "superadmin@admin.com",
		Password:   bytes,
		IsVerified: true,
		Latitude:   "",
		Longitude:  "",
		Roles:      []model.Role{modelRole},
	}

	// FirstOrCreate, parameter pertama non_existing, parameter kedua kondisi pencarian
	if err := db.FirstOrCreate(&admin, model.User{Email: admin.Email}).Error; err != nil {
		log.Printf("Failed to seed admin user: %v", err)
	} else {
		log.Printf("Seeded admin user: %s,%s", admin.Email, admin.Name)
	}
}
