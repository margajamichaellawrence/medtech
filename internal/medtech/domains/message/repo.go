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

type CreateMessage struct {
	JobID       uint64
	SenderID    uint64
	RecipientID uint64
	Content     string
}

type UpdateMessage struct {
	IDs    []uint64
	ReadAt null.Time
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateMessage) (*domainmodels.Message, error) {
	dbMessage := &models.Message{
		JobID:       input.JobID,
		SenderID:    input.SenderID,
		RecipientID: input.RecipientID,
		Content:     input.Content,
	}

	if err := dbMessage.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting message: %w", err)
	}

	return mapMessage(dbMessage), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateMessage) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no message IDs provided")
	}

	cols := make(map[string]interface{})

	if input.ReadAt.Valid {
		cols["read_at"] = input.ReadAt.Time
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.Messages(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating messages: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no message IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.Messages(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting messages: %w", err)
	}

	return nil
}
