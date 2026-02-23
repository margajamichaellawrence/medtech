package message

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
	IDs         []uint64
	JobIDs      []uint64
	SenderID    null.Uint64
	RecipientID null.Uint64
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Messages(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.Message, error) {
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
	if filter.SenderID.Valid {
		mods = append(mods, qm.Where("sender_id = ?", filter.SenderID.Uint64))
	}
	if filter.RecipientID.Valid {
		mods = append(mods, qm.Where("recipient_id = ?", filter.RecipientID.Uint64))
	}

	dbMessages, err := models.Messages(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying messages: %w", err)
	}

	return mapMessages(dbMessages), nil
}

func (s *Store) Message(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.Message, error) {
	results, err := s.Messages(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no message found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 message, got %d", len(results))
	}

	return results[0], nil
}
