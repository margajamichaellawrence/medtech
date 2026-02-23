package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type Message struct {
	ID          uint64
	JobID       uint64
	SenderID    uint64
	RecipientID uint64
	Content     string
	ReadAt      null.Time
	CreatedAt   time.Time
}

func (m *Message) IsRead() bool {
	return m.ReadAt.Valid
}
