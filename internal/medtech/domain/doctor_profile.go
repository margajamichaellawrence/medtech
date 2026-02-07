package domain

import "time"

type DoctorProfile struct {
	ID             uint64
	UserID         uint64
	OrganizationID *uint64
	Specialty      *string
	LicenseNumber  *string
	NPINumber      *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
