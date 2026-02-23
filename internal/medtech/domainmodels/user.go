package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type UserRole string

const (
	UserRoleDoctor  UserRole = "doctor"
	UserRoleMedtech UserRole = "medtech"
	UserRoleAdmin   UserRole = "admin"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
)

type User struct {
	ID           uint64
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	Role         UserRole
	Phone        null.String
	Status       UserStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

func (u *User) IsDoctor() bool {
	return u.Role == UserRoleDoctor
}

func (u *User) IsMedtech() bool {
	return u.Role == UserRoleMedtech
}

func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}
