package organization

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/aarondl/null/v8"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	Name    string
	Address null.String
	Phone   null.String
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.Organization, error) {
	if input.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreateOrganization{
		Name:    input.Name,
		Address: input.Address,
		Phone:   input.Phone,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.Organization, error) {
	if len(filter.IDs) == 0 && !filter.Name.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.Organization(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.Organization, error) {
	return s.store.Organizations(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateOrganization) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one organization ID is required")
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
		return fmt.Errorf("at least one organization ID is required")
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
