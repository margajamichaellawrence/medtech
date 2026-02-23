package user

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
	IDs    []uint64
	Email  null.String
	Role   null.String
	Status null.String
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

// Users returns 0 or more users matching the filter.
func (s *Store) Users(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.User, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if filter.Email.Valid {
		mods = append(mods, qm.Where("email = ?", filter.Email.String))
	}
	if filter.Role.Valid {
		mods = append(mods, qm.Where("role = ?", filter.Role.String))
	}
	if filter.Status.Valid {
		mods = append(mods, qm.Where("status = ?", filter.Status.String))
	}

	dbUsers, err := models.Users(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying users: %w", err)
	}

	return mapUsers(dbUsers), nil
}

// User returns exactly 1 user, errors if 0 or >1 found.
func (s *Store) User(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.User, error) {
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
