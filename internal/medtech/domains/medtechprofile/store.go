package medtechprofile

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
	IDs          []uint64
	UserIDs      []uint64
	Availability null.String
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) MedtechProfiles(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.MedtechProfile, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if len(filter.UserIDs) > 0 {
		ids := make([]interface{}, len(filter.UserIDs))
		for i, id := range filter.UserIDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("user_id IN ?", ids...))
	}
	if filter.Availability.Valid {
		mods = append(mods, qm.Where("availability = ?", filter.Availability.String))
	}

	dbProfiles, err := models.MedtechProfiles(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying medtech profiles: %w", err)
	}

	return mapMedtechProfiles(dbProfiles), nil
}

func (s *Store) MedtechProfile(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.MedtechProfile, error) {
	results, err := s.MedtechProfiles(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no medtech profile found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 medtech profile, got %d", len(results))
	}

	return results[0], nil
}
