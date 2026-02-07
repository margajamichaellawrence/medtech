package domain

import "time"

type Transcription struct {
	ID          uint64
	JobID       uint64
	Content     string
	Version     uint32
	SubmittedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (t *Transcription) IsSubmitted() bool {
	return t.SubmittedAt != nil
}
