package job

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapJobs(dbJobs models.JobSlice) []*domainmodels.Job {
	result := make([]*domainmodels.Job, len(dbJobs))
	for i, db := range dbJobs {
		result[i] = mapJob(db)
	}
	return result
}

func mapJob(db *models.Job) *domainmodels.Job {
	return &domainmodels.Job{
		ID:              db.ID,
		DoctorID:        db.DoctorID,
		MedtechID:       db.MedtechID,
		Title:           db.Title,
		AudioFileURL:    db.AudioFileURL,
		NotesFileURL:    db.NotesFileURL,
		Status:          domainmodels.JobStatus(db.Status),
		Priority:        domainmodels.JobPriority(db.Priority),
		DueDate:         db.DueDate,
		DurationSeconds: db.DurationSeconds,
		CreatedAt:       db.CreatedAt,
		UpdatedAt:       db.UpdatedAt,
	}
}
