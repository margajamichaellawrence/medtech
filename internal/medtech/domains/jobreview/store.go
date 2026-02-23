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

type Filter struct {
	IDs        []uint64
	JobIDs     []uint64
	ReviewerID null.Uint64
	Status     null.String
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) JobReviews(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.JobReview, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if len(filter.JobIDs) > 0 {
		ids := make([]interface{}, len(filter.JobIDs))
		for i, id := range filter.JobIDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("job_id IN ?", ids...))
	}
	if filter.ReviewerID.Valid {
		mods = append(mods, qm.Where("reviewer_id = ?", filter.ReviewerID.Uint64))
	}
	if filter.Status.Valid {
		mods = append(mods, qm.Where("status = ?", filter.Status.String))
	}

	dbReviews, err := models.JobReviews(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying job reviews: %w", err)
	}

	return mapJobReviews(dbReviews), nil
}

func (s *Store) JobReview(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.JobReview, error) {
	results, err := s.JobReviews(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no job review found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 job review, got %d", len(results))
	}

	return results[0], nil
}
