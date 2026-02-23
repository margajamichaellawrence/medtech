package transcription_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/transcription"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := transcription.NewService(db)

	t.Run("missing job ID", func(t *testing.T) {
		result, err := svc.Create(ctx, transcription.CreateInput{
			Content: "Patient notes...",
			Version: 1,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "job ID is required")
	})

	t.Run("empty content", func(t *testing.T) {
		result, err := svc.Create(ctx, transcription.CreateInput{
			JobID:   1,
			Version: 1,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "content is required")
	})

	t.Run("version zero", func(t *testing.T) {
		result, err := svc.Create(ctx, transcription.CreateInput{
			JobID:   1,
			Content: "Patient notes...",
			Version: 0,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "version must be greater than zero")
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := transcription.NewService(db)

	result, err := svc.Get(ctx, transcription.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdateEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := transcription.NewService(db)

	err := svc.Update(ctx, transcription.UpdateTranscription{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one transcription ID is required")
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := transcription.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one transcription ID is required")
}
