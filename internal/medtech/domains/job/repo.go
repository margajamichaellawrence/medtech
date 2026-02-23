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

type CreateJob struct {
	DoctorID        uint64
	MedtechID       null.Uint64
	Title           string
	AudioFileURL    null.String
	NotesFileURL    null.String
	Priority        domainmodels.JobPriority
	DueDate         null.Time
	DurationSeconds null.Uint
}

type UpdateJob struct {
	IDs             []uint64
	MedtechID       null.Uint64
	Title           null.String
	AudioFileURL    null.String
	NotesFileURL    null.String
	Status          null.String
	Priority        null.String
	DueDate         null.Time
	DurationSeconds null.Uint
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateJob) (*domainmodels.Job, error) {
	dbJob := &models.Job{
		DoctorID:        input.DoctorID,
		MedtechID:       input.MedtechID,
		Title:           input.Title,
		AudioFileURL:    input.AudioFileURL,
		NotesFileURL:    input.NotesFileURL,
		Status:          string(domainmodels.JobStatusPending),
		Priority:        string(input.Priority),
		DueDate:         input.DueDate,
		DurationSeconds: input.DurationSeconds,
	}

	if err := dbJob.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting job: %w", err)
	}

	return mapJob(dbJob), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateJob) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no job IDs provided")
	}

	cols := make(map[string]interface{})

	if input.MedtechID.Valid {
		cols["medtech_id"] = input.MedtechID.Uint64
	}
	if input.Title.Valid {
		cols["title"] = input.Title.String
	}
	if input.AudioFileURL.Valid {
		cols["audio_file_url"] = input.AudioFileURL.String
	}
	if input.NotesFileURL.Valid {
		cols["notes_file_url"] = input.NotesFileURL.String
	}
	if input.Status.Valid {
		cols["status"] = input.Status.String
	}
	if input.Priority.Valid {
		cols["priority"] = input.Priority.String
	}
	if input.DueDate.Valid {
		cols["due_date"] = input.DueDate.Time
	}
	if input.DurationSeconds.Valid {
		cols["duration_seconds"] = input.DurationSeconds.Uint
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.Jobs(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating jobs: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no job IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.Jobs(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting jobs: %w", err)
	}

	return nil
}
