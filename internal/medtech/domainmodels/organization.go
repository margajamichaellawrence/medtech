package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type Organization struct {
	ID        uint64
	Name      string
	Address   null.String
	Phone     null.String
	CreatedAt time.Time
	UpdatedAt time.Time
}
