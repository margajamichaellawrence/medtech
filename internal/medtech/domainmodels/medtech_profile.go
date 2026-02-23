package domainmodels

import "time"

type Availability string

const (
	AvailabilityAvailable Availability = "available"
	AvailabilityBusy      Availability = "busy"
	AvailabilityOffline   Availability = "offline"
)

type MedtechProfile struct {
	ID           uint64
	UserID       uint64
	RatePerMinute float64
	Specialties  []string
	Availability Availability
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (m *MedtechProfile) IsAvailable() bool {
	return m.Availability == AvailabilityAvailable
}
