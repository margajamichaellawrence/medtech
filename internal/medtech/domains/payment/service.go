package payment

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	JobID     uint64
	MedtechID uint64
	Amount    float64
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.Payment, error) {
	if input.JobID == 0 {
		return nil, fmt.Errorf("job ID is required")
	}
	if input.MedtechID == 0 {
		return nil, fmt.Errorf("medtech ID is required")
	}
	if input.Amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than zero")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreatePayment{
		JobID:     input.JobID,
		MedtechID: input.MedtechID,
		Amount:    input.Amount,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.Payment, error) {
	if len(filter.IDs) == 0 && len(filter.JobIDs) == 0 && !filter.MedtechID.Valid && !filter.Status.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.Payment(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.Payment, error) {
	return s.store.Payments(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdatePayment) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one payment ID is required")
	}
	if input.Amount.Valid && input.Amount.Float64 <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}
	if input.Status.Valid &&
		input.Status.String != string(domainmodels.PaymentStatusPending) &&
		input.Status.String != string(domainmodels.PaymentStatusProcessed) &&
		input.Status.String != string(domainmodels.PaymentStatusPaid) &&
		input.Status.String != string(domainmodels.PaymentStatusFailed) {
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
		return fmt.Errorf("at least one payment ID is required")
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
