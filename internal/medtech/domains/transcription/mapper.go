package transcription

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapTranscriptions(dbTranscriptions models.TranscriptionSlice) []*domainmodels.Transcription {
	result := make([]*domainmodels.Transcription, len(dbTranscriptions))
	for i, db := range dbTranscriptions {
		result[i] = mapTranscription(db)
	}
	return result
}

func mapTranscription(db *models.Transcription) *domainmodels.Transcription {
	return &domainmodels.Transcription{
		ID:          db.ID,
		JobID:       db.JobID,
		Content:     db.Content,
		Version:     db.Version,
		SubmittedAt: db.SubmittedAt,
		CreatedAt:   db.CreatedAt,
		UpdatedAt:   db.UpdatedAt,
	}
}
