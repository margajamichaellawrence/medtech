package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type DoctorProfile struct {
	ID             uint64
	UserID         uint64
	OrganizationID null.Uint64
	Specialty      null.String
	LicenseNumber  null.String
	NPINumber      null.String
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
