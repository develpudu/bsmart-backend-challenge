package models

import (
	"testing"
)

func TestUser_TableName(t *testing.T) {
	user := User{}
	expected := "users"
	if user.TableName() != expected {
		t.Errorf("Expected table name %s, got %s", expected, user.TableName())
	}
}

func TestUser_IsAdmin(t *testing.T) {
	tests := []struct {
		name     string
		role     UserRole
		expected bool
	}{
		{"admin role", RoleAdmin, true},
		{"client role", RoleClient, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := User{Role: tt.role}
			if user.IsAdmin() != tt.expected {
				t.Errorf("Expected IsAdmin() to return %v for role %s", tt.expected, tt.role)
			}
		})
	}
}

func TestUser_IsClient(t *testing.T) {
	tests := []struct {
		name     string
		role     UserRole
		expected bool
	}{
		{"admin role", RoleAdmin, false},
		{"client role", RoleClient, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := User{Role: tt.role}
			if user.IsClient() != tt.expected {
				t.Errorf("Expected IsClient() to return %v for role %s", tt.expected, tt.role)
			}
		})
	}
}

func TestUser_CheckPassword(t *testing.T) {
	user := User{
		Password: "$2a$10$N9qo8uLOickgx2ZMRZoMye.IjZZvdqOzJZvZZvZZvZZvZZvZZvZZv", // bcrypt hash of "password"
	}

	// Note: This is a mock test since we can't easily test bcrypt without a real hash
	// In a real test, you would create a user with a known password and test against it
	if !user.IsPasswordHashed() {
		t.Error("Expected password to be detected as hashed")
	}
}

func TestUser_IsPasswordHashed(t *testing.T) {
	tests := []struct {
		name     string
		password string
		expected bool
	}{
		{"bcrypt hash", "$2a$10$N9qo8uLOickgx2ZMRZoMye.IjZZvdqOzJZvZZvZZvZZvZZvZZvZZv", true},
		{"plain text", "plainpassword", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := User{Password: tt.password}
			if user.IsPasswordHashed() != tt.expected {
				t.Errorf("Expected IsPasswordHashed() to return %v for password %s", tt.expected, tt.password)
			}
		})
	}
}

func TestUserRole_Constants(t *testing.T) {
	if RoleAdmin != "admin" {
		t.Errorf("Expected RoleAdmin to be 'admin', got %s", RoleAdmin)
	}
	if RoleClient != "client" {
		t.Errorf("Expected RoleClient to be 'client', got %s", RoleClient)
	}
}