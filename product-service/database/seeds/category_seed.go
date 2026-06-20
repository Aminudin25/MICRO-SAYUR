package seeds

import (
	"log"
	"product-service/internal/core/domain/model"

	"gorm.io/gorm"
)

func SeedCategory(db *gorm.DB) {

	modelCategory := model.Category{}
	err := db.Where("name = ?", "Sayuran").First(&modelCategory).Error
	if err != nil {
		log.Printf("Category 'Sayuran' not found: %v", err)
		return
	}

	category := model.Category{
		Name:        "Sayuran",
		Icon:        "",
		Slug:        "sayuran",
		Status:      true,
		Description: "category seeder",
	}

	// FirstOrCreate, parameter pertama non_existing, parameter kedua kondisi pencarian
	if err := db.FirstOrCreate(&category, model.Category{Name: category.Name}).Error; err != nil {
		log.Printf("Failed to seed admin user: %v", err)
	} else {
		log.Printf("Seeded admin user: %s,%s", category.Name, category.Slug)
	}
}
