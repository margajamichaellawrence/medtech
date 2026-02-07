package domain

import "time"

type Organization struct {
	ID        uint64
	Name      string
	Address   *string
	Phone     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}
