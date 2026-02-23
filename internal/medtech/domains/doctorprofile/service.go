package doctorprofile

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/aarondl/null/v8"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	UserID         uint64
	OrganizationID null.Uint64
	Specialty      null.String
	LicenseNumber  null.String
	NPINumber      null.String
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.DoctorProfile, error) {
	if input.UserID == 0 {
		return nil, fmt.Errorf("user ID is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreateDoctorProfile{
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
		Specialty:      input.Specialty,
		LicenseNumber:  input.LicenseNumber,
		NPINumber:      input.NPINumber,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.DoctorProfile, error) {
	if len(filter.IDs) == 0 && len(filter.UserIDs) == 0 && !filter.OrganizationID.Valid && !filter.Specialty.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.DoctorProfile(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.DoctorProfile, error) {
	return s.store.DoctorProfiles(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateDoctorProfile) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one doctor profile ID is required")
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
		return fmt.Errorf("at least one doctor profile ID is required")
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
