package user

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/aarondl/null/v8"
	"golang.org/x/crypto/bcrypt"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type LoginInput struct {
	Email    string
	Password string
}

type CreateInput struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
	Role      domainmodels.UserRole
	Phone     null.String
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

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.User, error) {
	if input.Email == "" {
		return nil, fmt.Errorf("email is required")
	}
	if input.Password == "" {
		return nil, fmt.Errorf("password is required")
	}
	if input.FirstName == "" {
		return nil, fmt.Errorf("first name is required")
	}
	if input.LastName == "" {
		return nil, fmt.Errorf("last name is required")
	}
	if input.Role != domainmodels.UserRoleDoctor &&
		input.Role != domainmodels.UserRoleMedtech &&
		input.Role != domainmodels.UserRoleAdmin {
		return nil, fmt.Errorf("invalid role: %s", input.Role)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	existing, err := s.store.Users(ctx, tx, Filter{Email: null.StringFrom(input.Email)})
	if err != nil {
		return nil, fmt.Errorf("checking email: %w", err)
	}
	if len(existing) > 0 {
		return nil, fmt.Errorf("email already in use")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	result, err := s.repo.Create(ctx, tx, CreateUser{
		Email:        input.Email,
		PasswordHash: string(hash),
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Role:         input.Role,
		Phone:        input.Phone,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Login(ctx context.Context, input LoginInput) (*domainmodels.User, error) {
	if input.Email == "" {
		return nil, fmt.Errorf("email is required")
	}
	if input.Password == "" {
		return nil, fmt.Errorf("password is required")
	}

	u, err := s.store.User(ctx, s.db, Filter{Email: null.StringFrom(input.Email)})
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(input.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	return u, nil
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.User, error) {
	if len(filter.IDs) == 0 && !filter.Email.Valid && !filter.Role.Valid && !filter.Status.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.User(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.User, error) {
	return s.store.Users(ctx, s.db, filter)
}

func (s *Service) Update(ctx context.Context, input UpdateUser) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("at least one user ID is required")
	}
	if input.Role.Valid &&
		input.Role.String != string(domainmodels.UserRoleDoctor) &&
		input.Role.String != string(domainmodels.UserRoleMedtech) &&
		input.Role.String != string(domainmodels.UserRoleAdmin) {
		return fmt.Errorf("invalid role: %s", input.Role.String)
	}
	if input.Status.Valid &&
		input.Status.String != string(domainmodels.UserStatusActive) &&
		input.Status.String != string(domainmodels.UserStatusInactive) &&
		input.Status.String != string(domainmodels.UserStatusSuspended) {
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
		return fmt.Errorf("at least one user ID is required")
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

