package user

import (
	"context"
	"fmt"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domain"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type Filter struct {
	IDs    []uint64
	Email  *string
	Role   *domain.UserRole
	Status *domain.UserStatus
}

type Store struct{}

func New() *Store {
	return &Store{}
}

// Users returns 0 or more users matching the filter.
func (s *Store) Users(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domain.User, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if filter.Email != nil {
		mods = append(mods, qm.Where("email = ?", *filter.Email))
	}
	if filter.Role != nil {
		mods = append(mods, qm.Where("role = ?", string(*filter.Role)))
	}
	if filter.Status != nil {
		mods = append(mods, qm.Where("status = ?", string(*filter.Status)))
	}

	dbUsers, err := models.Users(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying users: %w", err)
	}

	return mapUsers(dbUsers), nil
}

// User returns exactly 1 user, errors if 0 or >1 found.
func (s *Store) User(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domain.User, error) {
	results, err := s.Users(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no user found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 user, got %d", len(results))
	}

	return results[0], nil
}

func mapUsers(dbUsers models.UserSlice) []*domain.User {
	result := make([]*domain.User, len(dbUsers))
	for i, db := range dbUsers {
		result[i] = mapUser(db)
	}
	return result
}

func mapUser(db *models.User) *domain.User {
	var phone *string
	if db.Phone.Valid {
		phone = &db.Phone.String
	}

	return &domain.User{
		ID:           db.ID,
		Email:        db.Email,
		PasswordHash: db.PasswordHash,
		FirstName:    db.FirstName,
		LastName:     db.LastName,
		Role:         domain.UserRole(db.Role),
		Phone:        phone,
		Status:       domain.UserStatus(db.Status),
		CreatedAt:    db.CreatedAt,
		UpdatedAt:    db.UpdatedAt,
	}
}
