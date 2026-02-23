package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type Transcription struct {
	ID          uint64
	JobID       uint64
	Content     string
	Version     uint
	SubmittedAt null.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (t *Transcription) IsSubmitted() bool {
	return t.SubmittedAt.Valid
}
