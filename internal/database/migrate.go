package database

import (
	"log"

	"gorm.io/gorm"
)

// MigrateModels auto-migrates all provided models
func MigrateModels(DB *gorm.DB, models ...interface{}) {
	for _, m := range models {
		if err := DB.AutoMigrate(m); err != nil {
			log.Panicf("Failed to migrate model: %v", err)
		}
	}
}
