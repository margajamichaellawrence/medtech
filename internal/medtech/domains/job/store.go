package job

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
	IDs       []uint64
	DoctorIDs []uint64
	MedtechID null.Uint64
	Status    null.String
	Priority  null.String
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Jobs(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.Job, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if len(filter.DoctorIDs) > 0 {
		ids := make([]interface{}, len(filter.DoctorIDs))
		for i, id := range filter.DoctorIDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("doctor_id IN ?", ids...))
	}
	if filter.MedtechID.Valid {
		mods = append(mods, qm.Where("medtech_id = ?", filter.MedtechID.Uint64))
	}
	if filter.Status.Valid {
		mods = append(mods, qm.Where("status = ?", filter.Status.String))
	}
	if filter.Priority.Valid {
		mods = append(mods, qm.Where("priority = ?", filter.Priority.String))
	}

	dbJobs, err := models.Jobs(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying jobs: %w", err)
	}

	return mapJobs(dbJobs), nil
}

func (s *Store) Job(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.Job, error) {
	results, err := s.Jobs(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no job found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 job, got %d", len(results))
	}

	return results[0], nil
}
