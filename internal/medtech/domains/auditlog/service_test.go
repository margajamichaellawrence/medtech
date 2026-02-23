package auditlog_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := auditlog.NewService(db)

	t.Run("empty action", func(t *testing.T) {
		result, err := svc.Create(ctx, auditlog.CreateInput{
			ResourceType: "user",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "action is required")
	})

	t.Run("empty resource type", func(t *testing.T) {
		result, err := svc.Create(ctx, auditlog.CreateInput{
			Action: "user.created",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "resource type is required")
	})

	t.Run("valid input creates log", func(t *testing.T) {
		result, err := svc.Create(ctx, auditlog.CreateInput{
			Action:       "user.created",
			ResourceType: "user",
		})
		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotZero(t, result.ID)
		require.Equal(t, "user.created", result.Action)
		require.Equal(t, "user", result.ResourceType)
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := auditlog.NewService(db)

	result, err := svc.Get(ctx, auditlog.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}
