package domain

import "time"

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
	MedtechID       *uint64
	Title           string
	AudioFileURL    *string
	NotesFileURL    *string
	Status          JobStatus
	Priority        JobPriority
	DueDate         *time.Time
	DurationSeconds *uint32
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (j *Job) IsAssigned() bool {
	return j.MedtechID != nil
}

func (j *Job) DurationMinutes() float64 {
	if j.DurationSeconds == nil {
		return 0
	}
	return float64(*j.DurationSeconds) / 60
}
