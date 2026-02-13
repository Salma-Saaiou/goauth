package user

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model        // adds ID, CreatedAt, UpdatedAt, DeletedAt
	Name     string `gorm:"not null"`
	Email    string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
	RoleID   uint
}
