package jobreview

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapJobReviews(dbReviews models.JobReviewSlice) []*domainmodels.JobReview {
	result := make([]*domainmodels.JobReview, len(dbReviews))
	for i, db := range dbReviews {
		result[i] = mapJobReview(db)
	}
	return result
}

func mapJobReview(db *models.JobReview) *domainmodels.JobReview {
	return &domainmodels.JobReview{
		ID:              db.ID,
		JobID:           db.JobID,
		ReviewerID:      db.ReviewerID,
		TranscriptionID: db.TranscriptionID,
		Status:          domainmodels.ReviewStatus(db.Status),
		Comments:        db.Comments,
		CreatedAt:       db.CreatedAt,
	}
}
