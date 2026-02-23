package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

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
	Comments        null.String
	CreatedAt       time.Time
}

func (r *JobReview) IsApproved() bool {
	return r.Status == ReviewStatusApproved
}
