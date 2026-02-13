package roles

import (
	"blueprint/internal/database"
	"fmt"

	"gorm.io/gorm"
)

// SeedRoles inserts default roles if they don't exist
func SeedRoles() {
	roleList := []Role{
		{Name: AdminRole},
		{Name: UserRole},
		{Name: ModeratorRole},
	}

	for _, r := range roleList {
		var existing Role
		if err := database.DB.First(&existing, "name = ?", r.Name).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				database.DB.Create(&r)
				fmt.Println("Inserted role:", r.Name)
			}
		}
	}
}
