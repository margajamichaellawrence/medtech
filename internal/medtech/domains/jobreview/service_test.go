package jobreview_test

import (
	"context"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/jobreview"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := jobreview.NewService(db)

	t.Run("missing job ID", func(t *testing.T) {
		result, err := svc.Create(ctx, jobreview.CreateInput{
			ReviewerID:      1,
			TranscriptionID: 1,
			Status:          domainmodels.ReviewStatusApproved,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "job ID is required")
	})

	t.Run("missing reviewer ID", func(t *testing.T) {
		result, err := svc.Create(ctx, jobreview.CreateInput{
			JobID:           1,
			TranscriptionID: 1,
			Status:          domainmodels.ReviewStatusApproved,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "reviewer ID is required")
	})

	t.Run("missing transcription ID", func(t *testing.T) {
		result, err := svc.Create(ctx, jobreview.CreateInput{
			JobID:      1,
			ReviewerID: 1,
			Status:     domainmodels.ReviewStatusApproved,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "transcription ID is required")
	})

	t.Run("invalid status", func(t *testing.T) {
		result, err := svc.Create(ctx, jobreview.CreateInput{
			JobID:           1,
			ReviewerID:      1,
			TranscriptionID: 1,
			Status:          "maybe",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "invalid status")
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := jobreview.NewService(db)

	result, err := svc.Get(ctx, jobreview.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := jobreview.NewService(db)

	t.Run("empty IDs", func(t *testing.T) {
		err := svc.Update(ctx, jobreview.UpdateJobReview{})
		require.Error(t, err)
		require.ErrorContains(t, err, "at least one job review ID is required")
	})

	t.Run("invalid status", func(t *testing.T) {
		err := svc.Update(ctx, jobreview.UpdateJobReview{
			IDs:    []uint64{1},
			Status: null.StringFrom("maybe"),
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid status")
	})
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := jobreview.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one job review ID is required")
}
