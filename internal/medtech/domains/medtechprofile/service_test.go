package medtechprofile_test

import (
	"context"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/medtechprofile"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := medtechprofile.NewService(db)

	t.Run("missing user ID", func(t *testing.T) {
		result, err := svc.Create(ctx, medtechprofile.CreateInput{
			RatePerMinute: 1.50,
			Availability:  domainmodels.AvailabilityAvailable,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "user ID is required")
	})

	t.Run("rate per minute zero", func(t *testing.T) {
		result, err := svc.Create(ctx, medtechprofile.CreateInput{
			UserID:       1,
			Availability: domainmodels.AvailabilityAvailable,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "rate per minute must be greater than zero")
	})

	t.Run("rate per minute negative", func(t *testing.T) {
		result, err := svc.Create(ctx, medtechprofile.CreateInput{
			UserID:        1,
			RatePerMinute: -5.0,
			Availability:  domainmodels.AvailabilityAvailable,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "rate per minute must be greater than zero")
	})

	t.Run("invalid availability", func(t *testing.T) {
		result, err := svc.Create(ctx, medtechprofile.CreateInput{
			UserID:        1,
			RatePerMinute: 1.50,
			Availability:  "on-vacation",
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "invalid availability")
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := medtechprofile.NewService(db)

	result, err := svc.Get(ctx, medtechprofile.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := medtechprofile.NewService(db)

	t.Run("empty IDs", func(t *testing.T) {
		err := svc.Update(ctx, medtechprofile.UpdateMedtechProfile{})
		require.Error(t, err)
		require.ErrorContains(t, err, "at least one medtech profile ID is required")
	})

	t.Run("rate per minute zero", func(t *testing.T) {
		err := svc.Update(ctx, medtechprofile.UpdateMedtechProfile{
			IDs:           []uint64{1},
			RatePerMinute: null.Float64From(0),
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "rate per minute must be greater than zero")
	})

	t.Run("invalid availability", func(t *testing.T) {
		err := svc.Update(ctx, medtechprofile.UpdateMedtechProfile{
			IDs:          []uint64{1},
			Availability: null.StringFrom("on-vacation"),
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid availability")
	})
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := medtechprofile.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one medtech profile ID is required")
}
