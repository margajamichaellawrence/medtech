package doctorprofile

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
	IDs            []uint64
	UserIDs        []uint64
	OrganizationID null.Uint64
	Specialty      null.String
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) DoctorProfiles(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.DoctorProfile, error) {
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
	if filter.OrganizationID.Valid {
		mods = append(mods, qm.Where("organization_id = ?", filter.OrganizationID.Uint64))
	}
	if filter.Specialty.Valid {
		mods = append(mods, qm.Where("specialty = ?", filter.Specialty.String))
	}

	dbProfiles, err := models.DoctorProfiles(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying doctor profiles: %w", err)
	}

	return mapDoctorProfiles(dbProfiles), nil
}

func (s *Store) DoctorProfile(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.DoctorProfile, error) {
	results, err := s.DoctorProfiles(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no doctor profile found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 doctor profile, got %d", len(results))
	}

	return results[0], nil
}
