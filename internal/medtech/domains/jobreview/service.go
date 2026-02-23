package jobreview

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/aarondl/null/v8"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	JobID           uint64
	ReviewerID      uint64
	TranscriptionID uint64
	Status          domainmodels.ReviewStatus
	Comments        null.String
}

type Service struct {
	db    *sql.DB
	store *Store
	repo  *Repo
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db:    db,
		store: NewStore(),
		repo:  NewRepo(),
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.JobReview, error) {
	if input.JobID == 0 {
		return nil, fmt.Errorf("job ID is required")
	}
	if input.ReviewerID == 0 {
		return nil, fmt.Errorf("reviewer ID is required")
	}
	if input.TranscriptionID == 0 {
		return nil, fmt.Errorf("transcription ID is required")
	}
	if input.Status != domainmodels.ReviewStatusApproved &&
		input.Status != domainmodels.ReviewStatusRevisionRequested {
		return nil, fmt.Errorf("invalid status: %s", input.Status)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreateJobReview{
		JobID:           input.JobID,
		ReviewerID:      input.ReviewerID,
		TranscriptionID: input.TranscriptionID,
		Status:          input.Status,
		Comments:        input.Comments,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.JobReview, error) {
	if len(filter.IDs) == 0 && len(filter.JobIDs) == 0 && !filter.ReviewerID.Valid && !filter.Status.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.JobReview(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.JobReview, error) {
	return s.store.JobReviews(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateJobReview) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one job review ID is required")
	}
	if input.Status.Valid &&
		input.Status.String != string(domainmodels.ReviewStatusApproved) &&
		input.Status.String != string(domainmodels.ReviewStatusRevisionRequested) {
		return fmt.Errorf("invalid status: %s", input.Status.String)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	if err := s.repo.Update(ctx, tx, input); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Service) Delete(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("at least one job review ID is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	if err := s.repo.Delete(ctx, tx, ids); err != nil {
		return err
	}

	return tx.Commit()
}
