package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusProcessed PaymentStatus = "processed"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
)

type Payment struct {
	ID        uint64
	JobID     uint64
	MedtechID uint64
	Amount    float64
	Status    PaymentStatus
	PaidAt    null.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (p *Payment) IsPaid() bool {
	return p.Status == PaymentStatusPaid
}
