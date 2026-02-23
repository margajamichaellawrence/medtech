package jobreview

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateJobReview struct {
	JobID           uint64
	ReviewerID      uint64
	TranscriptionID uint64
	Status          domainmodels.ReviewStatus
	Comments        null.String
}

type UpdateJobReview struct {
	IDs      []uint64
	Status   null.String
	Comments null.String
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateJobReview) (*domainmodels.JobReview, error) {
	dbReview := &models.JobReview{
		JobID:           input.JobID,
		ReviewerID:      input.ReviewerID,
		TranscriptionID: input.TranscriptionID,
		Status:          string(input.Status),
		Comments:        input.Comments,
	}

	if err := dbReview.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting job review: %w", err)
	}

	return mapJobReview(dbReview), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateJobReview) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no job review IDs provided")
	}

	cols := make(map[string]interface{})

	if input.Status.Valid {
		cols["status"] = input.Status.String
	}
	if input.Comments.Valid {
		cols["comments"] = input.Comments.String
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.JobReviews(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating job reviews: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no job review IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.JobReviews(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting job reviews: %w", err)
	}

	return nil
}
