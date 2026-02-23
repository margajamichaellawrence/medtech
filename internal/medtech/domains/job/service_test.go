package job_test

import (
	"context"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/job"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := job.NewService(db)

	t.Run("missing doctor ID", func(t *testing.T) {
		result, err := svc.Create(ctx, job.CreateInput{
			Title:    "Test",
			Priority: domainmodels.JobPriorityNormal,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "doctor ID is required")
	})

	t.Run("empty title", func(t *testing.T) {
		result, err := svc.Create(ctx, job.CreateInput{
			DoctorID: 1,
			Priority: domainmodels.JobPriorityNormal,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "title is required")
	})

	t.Run("invalid priority", func(t *testing.T) {
		result, err := svc.Create(ctx, job.CreateInput{
			DoctorID: 1,
			Title:    "Test",
			Priority: "super-urgent",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "invalid priority")
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := job.NewService(db)

	result, err := svc.Get(ctx, job.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := job.NewService(db)

	t.Run("empty IDs", func(t *testing.T) {
		err := svc.Update(ctx, job.UpdateJob{})
		require.Error(t, err)
		require.ErrorContains(t, err, "at least one job ID is required")
	})

	t.Run("invalid status", func(t *testing.T) {
		err := svc.Update(ctx, job.UpdateJob{
			IDs:    []uint64{1},
			Status: null.StringFrom("flying"),
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid status")
	})

	t.Run("invalid priority", func(t *testing.T) {
		err := svc.Update(ctx, job.UpdateJob{
			IDs:      []uint64{1},
			Priority: null.StringFrom("mega-high"),
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid priority")
	})
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := job.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one job ID is required")
}
