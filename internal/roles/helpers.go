package roles

import (
	"blueprint/internal/database"
	"log"

	"gorm.io/gorm"
)

func GetRoleByName(name string) Role {
	var role Role
	if err := database.DB.First(&role, "name = ?", name).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Panicf("Role not found: %s. Make sure roles are seeded.", name)
		} else {
			log.Panicf("Database error: %v", err)
		}
	}
	return role
}
