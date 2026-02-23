package message_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/message"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := message.NewService(db)

	t.Run("missing job ID", func(t *testing.T) {
		result, err := svc.Create(ctx, message.CreateInput{
			SenderID:    1,
			RecipientID: 2,
			Content:     "Hello",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "job ID is required")
	})

	t.Run("missing sender ID", func(t *testing.T) {
		result, err := svc.Create(ctx, message.CreateInput{
			JobID:       1,
			RecipientID: 2,
			Content:     "Hello",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "sender ID is required")
	})

	t.Run("missing recipient ID", func(t *testing.T) {
		result, err := svc.Create(ctx, message.CreateInput{
			JobID:    1,
			SenderID: 1,
			Content:  "Hello",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "recipient ID is required")
	})

	t.Run("empty content", func(t *testing.T) {
		result, err := svc.Create(ctx, message.CreateInput{
			JobID:       1,
			SenderID:    1,
			RecipientID: 2,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "content is required")
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := message.NewService(db)

	result, err := svc.Get(ctx, message.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdateEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := message.NewService(db)

	err := svc.Update(ctx, message.UpdateMessage{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one message ID is required")
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := message.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one message ID is required")
}
