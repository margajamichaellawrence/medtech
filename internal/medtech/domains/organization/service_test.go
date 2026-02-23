package organization_test

import (
	"context"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/organization"
)

func validOrgCreateInput() organization.CreateInput {
	return organization.CreateInput{
		Name: "General Hospital",
	}
}

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := organization.NewService(db)

	t.Run("empty name", func(t *testing.T) {
		input := validOrgCreateInput()
		input.Name = ""
		result, err := svc.Create(ctx, input)
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "name is required")
	})

	t.Run("valid input creates org", func(t *testing.T) {
		result, err := svc.Create(ctx, validOrgCreateInput())
		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotZero(t, result.ID)
		require.Equal(t, "General Hospital", result.Name)
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := organization.NewService(db)

	result, err := svc.Get(ctx, organization.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := organization.NewService(db)

	t.Run("empty IDs", func(t *testing.T) {
		err := svc.Update(ctx, organization.UpdateOrganization{})
		require.Error(t, err)
		require.ErrorContains(t, err, "at least one organization ID is required")
	})

	t.Run("valid update", func(t *testing.T) {
		created, err := svc.Create(ctx, validOrgCreateInput())
		require.NoError(t, err, "seed org")

		err = svc.Update(ctx, organization.UpdateOrganization{
			IDs:  []uint64{created.ID},
			Name: null.StringFrom("Updated Hospital"),
		})
		require.NoError(t, err)
	})
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := organization.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one organization ID is required")
}
