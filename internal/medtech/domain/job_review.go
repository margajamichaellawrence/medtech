package domain

import "time"

type ReviewStatus string

const (
	ReviewStatusApproved          ReviewStatus = "approved"
	ReviewStatusRevisionRequested ReviewStatus = "revision_requested"
)

type JobReview struct {
	ID              uint64
	JobID           uint64
	ReviewerID      uint64
	TranscriptionID uint64
	Status          ReviewStatus
	Comments        *string
	CreatedAt       time.Time
}

func (r *JobReview) IsApproved() bool {
	return r.Status == ReviewStatusApproved
}
