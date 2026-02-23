package organization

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
	IDs  []uint64
	Name null.String
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Organizations(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.Organization, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if filter.Name.Valid {
		mods = append(mods, qm.Where("name = ?", filter.Name.String))
	}

	dbOrgs, err := models.Organizations(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying organizations: %w", err)
	}

	return mapOrganizations(dbOrgs), nil
}

func (s *Store) Organization(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.Organization, error) {
	results, err := s.Organizations(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no organization found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 organization, got %d", len(results))
	}

	return results[0], nil
}
