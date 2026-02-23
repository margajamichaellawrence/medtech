package message

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapMessages(dbMessages models.MessageSlice) []*domainmodels.Message {
	result := make([]*domainmodels.Message, len(dbMessages))
	for i, db := range dbMessages {
		result[i] = mapMessage(db)
	}
	return result
}

func mapMessage(db *models.Message) *domainmodels.Message {
	return &domainmodels.Message{
		ID:          db.ID,
		JobID:       db.JobID,
		SenderID:    db.SenderID,
		RecipientID: db.RecipientID,
		Content:     db.Content,
		ReadAt:      db.ReadAt,
		CreatedAt:   db.CreatedAt,
	}
}
