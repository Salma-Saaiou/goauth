package roles

import (
	"blueprint/internal/user"

	"gorm.io/gorm"
)

type Role struct {
	gorm.Model
	Name  string `gorm:"unique;not null"`
	Users []user.User
}
