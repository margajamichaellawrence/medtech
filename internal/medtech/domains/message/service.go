package message

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	JobID       uint64
	SenderID    uint64
	RecipientID uint64
	Content     string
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.Message, error) {
	if input.JobID == 0 {
		return nil, fmt.Errorf("job ID is required")
	}
	if input.SenderID == 0 {
		return nil, fmt.Errorf("sender ID is required")
	}
	if input.RecipientID == 0 {
		return nil, fmt.Errorf("recipient ID is required")
	}
	if input.Content == "" {
		return nil, fmt.Errorf("content is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreateMessage{
		JobID:       input.JobID,
		SenderID:    input.SenderID,
		RecipientID: input.RecipientID,
		Content:     input.Content,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.Message, error) {
	if len(filter.IDs) == 0 && len(filter.JobIDs) == 0 && !filter.SenderID.Valid && !filter.RecipientID.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.Message(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.Message, error) {
	return s.store.Messages(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateMessage) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one message ID is required")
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
		return fmt.Errorf("at least one message ID is required")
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
