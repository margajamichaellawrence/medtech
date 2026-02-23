package medtechprofile

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	UserID        uint64
	RatePerMinute float64
	Specialties   []string
	Availability  domainmodels.Availability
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.MedtechProfile, error) {
	if input.UserID == 0 {
		return nil, fmt.Errorf("user ID is required")
	}
	if input.RatePerMinute <= 0 {
		return nil, fmt.Errorf("rate per minute must be greater than zero")
	}
	if input.Availability != domainmodels.AvailabilityAvailable &&
		input.Availability != domainmodels.AvailabilityBusy &&
		input.Availability != domainmodels.AvailabilityOffline {
		return nil, fmt.Errorf("invalid availability: %s", input.Availability)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreateMedtechProfile{
		UserID:        input.UserID,
		RatePerMinute: input.RatePerMinute,
		Specialties:   input.Specialties,
		Availability:  input.Availability,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.MedtechProfile, error) {
	if len(filter.IDs) == 0 && len(filter.UserIDs) == 0 && !filter.Availability.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.MedtechProfile(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.MedtechProfile, error) {
	return s.store.MedtechProfiles(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateMedtechProfile) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one medtech profile ID is required")
	}
	if input.RatePerMinute.Valid && input.RatePerMinute.Float64 <= 0 {
		return fmt.Errorf("rate per minute must be greater than zero")
	}
	if input.Availability.Valid &&
		input.Availability.String != string(domainmodels.AvailabilityAvailable) &&
		input.Availability.String != string(domainmodels.AvailabilityBusy) &&
		input.Availability.String != string(domainmodels.AvailabilityOffline) {
		return fmt.Errorf("invalid availability: %s", input.Availability.String)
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
		return fmt.Errorf("at least one medtech profile ID is required")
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
