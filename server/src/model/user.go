package model

import "time"

type UserRole string

const (
	RoleClient    UserRole = "CLIENT"
	RoleExecutive UserRole = "EXECUTIVE"
	RoleAdmin     UserRole = "ADMIN"
	RoleSystem    UserRole = "SYSTEM"
)

type User struct {
	ID           uint64    `gorm:"primaryKey"`
	Email        string    `gorm:"size:255;uniqueIndex;not null"`
	FirstName    string    `gorm:"size:100;not null"`
	LastName     string    `gorm:"size:100;not null"`
	PasswordHash string    `gorm:"size:255;not null"`
	CreatedAt    time.Time `gorm:"not null;default:now()"`
	Active       bool      `gorm:"not null;default:true"`
	Role         UserRole  `gorm:"size:20;not null"`

	Accounts         []Account  `gorm:"foreignKey:UserID"`
	CreatedTransfers []Transfer `gorm:"foreignKey:CreatedByID"`
}
