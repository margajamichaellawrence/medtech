package payment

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
	JobIDs    []uint64
	MedtechID null.Uint64
	Status    null.String
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Payments(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.Payment, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if len(filter.JobIDs) > 0 {
		ids := make([]interface{}, len(filter.JobIDs))
		for i, id := range filter.JobIDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("job_id IN ?", ids...))
	}
	if filter.MedtechID.Valid {
		mods = append(mods, qm.Where("medtech_id = ?", filter.MedtechID.Uint64))
	}
	if filter.Status.Valid {
		mods = append(mods, qm.Where("status = ?", filter.Status.String))
	}

	dbPayments, err := models.Payments(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying payments: %w", err)
	}

	return mapPayments(dbPayments), nil
}

func (s *Store) Payment(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.Payment, error) {
	results, err := s.Payments(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no payment found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 payment, got %d", len(results))
	}

	return results[0], nil
}
