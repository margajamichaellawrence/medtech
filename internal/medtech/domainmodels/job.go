package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type JobStatus string

const (
	JobStatusPending           JobStatus = "pending"
	JobStatusAssigned          JobStatus = "assigned"
	JobStatusInProgress        JobStatus = "in_progress"
	JobStatusSubmitted         JobStatus = "submitted"
	JobStatusInReview          JobStatus = "in_review"
	JobStatusRevisionRequested JobStatus = "revision_requested"
	JobStatusApproved          JobStatus = "approved"
	JobStatusCompleted         JobStatus = "completed"
)

type JobPriority string

const (
	JobPriorityLow    JobPriority = "low"
	JobPriorityNormal JobPriority = "normal"
	JobPriorityHigh   JobPriority = "high"
	JobPriorityUrgent JobPriority = "urgent"
)

type Job struct {
	ID              uint64
	DoctorID        uint64
	MedtechID       null.Uint64
	Title           string
	AudioFileURL    null.String
	NotesFileURL    null.String
	Status          JobStatus
	Priority        JobPriority
	DueDate         null.Time
	DurationSeconds null.Uint
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (j *Job) IsAssigned() bool {
	return j.MedtechID.Valid
}

func (j *Job) DurationMinutes() float64 {
	if !j.DurationSeconds.Valid {
		return 0
	}
	return float64(j.DurationSeconds.Uint) / 60
}
