package job

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/aarondl/null/v8"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	DoctorID        uint64
	MedtechID       null.Uint64
	Title           string
	AudioFileURL    null.String
	NotesFileURL    null.String
	Priority        domainmodels.JobPriority
	DueDate         null.Time
	DurationSeconds null.Uint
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.Job, error) {
	if input.DoctorID == 0 {
		return nil, fmt.Errorf("doctor ID is required")
	}
	if input.Title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if input.Priority != domainmodels.JobPriorityLow &&
		input.Priority != domainmodels.JobPriorityNormal &&
		input.Priority != domainmodels.JobPriorityHigh &&
		input.Priority != domainmodels.JobPriorityUrgent {
		return nil, fmt.Errorf("invalid priority: %s", input.Priority)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreateJob{
		DoctorID:        input.DoctorID,
		MedtechID:       input.MedtechID,
		Title:           input.Title,
		AudioFileURL:    input.AudioFileURL,
		NotesFileURL:    input.NotesFileURL,
		Priority:        input.Priority,
		DueDate:         input.DueDate,
		DurationSeconds: input.DurationSeconds,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.Job, error) {
	if len(filter.IDs) == 0 && len(filter.DoctorIDs) == 0 && !filter.MedtechID.Valid && !filter.Status.Valid && !filter.Priority.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.Job(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.Job, error) {
	return s.store.Jobs(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateJob) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one job ID is required")
	}
	if input.Status.Valid &&
		input.Status.String != string(domainmodels.JobStatusPending) &&
		input.Status.String != string(domainmodels.JobStatusAssigned) &&
		input.Status.String != string(domainmodels.JobStatusInProgress) &&
		input.Status.String != string(domainmodels.JobStatusSubmitted) &&
		input.Status.String != string(domainmodels.JobStatusInReview) &&
		input.Status.String != string(domainmodels.JobStatusRevisionRequested) &&
		input.Status.String != string(domainmodels.JobStatusApproved) &&
		input.Status.String != string(domainmodels.JobStatusCompleted) {
		return fmt.Errorf("invalid status: %s", input.Status.String)
	}
	if input.Priority.Valid &&
		input.Priority.String != string(domainmodels.JobPriorityLow) &&
		input.Priority.String != string(domainmodels.JobPriorityNormal) &&
		input.Priority.String != string(domainmodels.JobPriorityHigh) &&
		input.Priority.String != string(domainmodels.JobPriorityUrgent) {
		return fmt.Errorf("invalid priority: %s", input.Priority.String)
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
		return fmt.Errorf("at least one job ID is required")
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
