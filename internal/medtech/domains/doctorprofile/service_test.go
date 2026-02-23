package doctorprofile_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/doctorprofile"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := doctorprofile.NewService(db)

	t.Run("missing user ID", func(t *testing.T) {
		result, err := svc.Create(ctx, doctorprofile.CreateInput{})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "user ID is required")
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := doctorprofile.NewService(db)

	result, err := svc.Get(ctx, doctorprofile.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := doctorprofile.NewService(db)

	t.Run("empty IDs", func(t *testing.T) {
		err := svc.Update(ctx, doctorprofile.UpdateDoctorProfile{})
		require.Error(t, err)
		require.ErrorContains(t, err, "at least one doctor profile ID is required")
	})
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := doctorprofile.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one doctor profile ID is required")
}
