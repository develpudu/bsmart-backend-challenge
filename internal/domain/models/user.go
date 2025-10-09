package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserRole represents the possible user roles in the system
type UserRole string

const (
	RoleAdmin  UserRole = "admin"
	RoleClient UserRole = "client"
)

// User represents a user in the system
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"not null;uniqueIndex;size:50;index" validate:"required,min=3,max=50"`
	Email     string    `json:"email" gorm:"not null;uniqueIndex;size:100;index" validate:"required,email,max=100"`
	Password  string    `json:"-" gorm:"not null" validate:"required,min=6"`
	Role      UserRole  `json:"role" gorm:"not null;default:'client';type:varchar(20)" validate:"required,oneof=admin client"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name for the User model
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook to hash password before saving
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}
	return nil
}

// BeforeUpdate hook to hash password if it's being updated
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// Only hash if password is being updated and it's not already hashed
	if u.Password != "" && !u.IsPasswordHashed() {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}
	return nil
}

// CheckPassword verifies if the provided password matches the user's password
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// IsPasswordHashed checks if the password is already hashed
func (u *User) IsPasswordHashed() bool {
	// bcrypt hashes always start with $2a$, $2b$, or $2y$
	return len(u.Password) >= 60 && (u.Password[:4] == "$2a$" || u.Password[:4] == "$2b$" || u.Password[:4] == "$2y$")
}

// IsAdmin checks if the user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsClient checks if the user has client role
func (u *User) IsClient() bool {
	return u.Role == RoleClient
}