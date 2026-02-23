package transcription

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateTranscription struct {
	JobID   uint64
	Content string
	Version uint
}

type UpdateTranscription struct {
	IDs         []uint64
	Content     null.String
	Version     null.Uint
	SubmittedAt null.Time
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateTranscription) (*domainmodels.Transcription, error) {
	dbTranscription := &models.Transcription{
		JobID:   input.JobID,
		Content: input.Content,
		Version: input.Version,
	}

	if err := dbTranscription.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting transcription: %w", err)
	}

	return mapTranscription(dbTranscription), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateTranscription) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no transcription IDs provided")
	}

	cols := make(map[string]interface{})

	if input.Content.Valid {
		cols["content"] = input.Content.String
	}
	if input.Version.Valid {
		cols["version"] = input.Version.Uint
	}
	if input.SubmittedAt.Valid {
		cols["submitted_at"] = input.SubmittedAt.Time
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.Transcriptions(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating transcriptions: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no transcription IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.Transcriptions(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting transcriptions: %w", err)
	}

	return nil
}
