package transcription

import (
	"context"
	"fmt"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type Filter struct {
	IDs    []uint64
	JobIDs []uint64
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Transcriptions(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.Transcription, error) {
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

	dbTranscriptions, err := models.Transcriptions(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying transcriptions: %w", err)
	}

	return mapTranscriptions(dbTranscriptions), nil
}

func (s *Store) Transcription(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.Transcription, error) {
	results, err := s.Transcriptions(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no transcription found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 transcription, got %d", len(results))
	}

	return results[0], nil
}
