package auth

import (
	"time"

	"gorm.io/gorm"
)

type RefreshToken struct {
	gorm.Model
	UserID    uint      `gorm:"not null;index"` // one-to-one with User
	TokenHash string    `gorm:"not null"`       // bcrypt hash of the refresh token
	ExpiresAt time.Time `gorm:"not null"`
	Revoked   bool      `gorm:"default:false"`
}
