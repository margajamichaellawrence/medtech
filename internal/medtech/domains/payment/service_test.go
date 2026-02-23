package payment_test

import (
	"context"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/payment"
)

// --- Service Create ---

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := payment.NewService(db)

	t.Run("missing job ID", func(t *testing.T) {
		result, err := svc.Create(ctx, payment.CreateInput{
			MedtechID: 1,
			Amount:    100.00,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "job ID is required")
	})

	t.Run("missing medtech ID", func(t *testing.T) {
		result, err := svc.Create(ctx, payment.CreateInput{
			JobID:  1,
			Amount: 100.00,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "medtech ID is required")
	})

	t.Run("amount zero", func(t *testing.T) {
		result, err := svc.Create(ctx, payment.CreateInput{
			JobID:     1,
			MedtechID: 1,
			Amount:    0,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "amount must be greater than zero")
	})

	t.Run("amount negative", func(t *testing.T) {
		result, err := svc.Create(ctx, payment.CreateInput{
			JobID:     1,
			MedtechID: 1,
			Amount:    -50.00,
		})
		require.Error(t, err)
		require.Nil(t, result)
		require.ErrorContains(t, err, "amount must be greater than zero")
	})
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := payment.NewService(db)

	result, err := svc.Get(ctx, payment.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

func TestServiceUpdate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := payment.NewService(db)

	t.Run("empty IDs", func(t *testing.T) {
		err := svc.Update(ctx, payment.UpdatePayment{})
		require.Error(t, err)
		require.ErrorContains(t, err, "at least one payment ID is required")
	})

	t.Run("amount zero", func(t *testing.T) {
		err := svc.Update(ctx, payment.UpdatePayment{
			IDs:    []uint64{1},
			Amount: null.Float64From(0),
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "amount must be greater than zero")
	})

	t.Run("invalid status", func(t *testing.T) {
		err := svc.Update(ctx, payment.UpdatePayment{
			IDs:    []uint64{1},
			Status: null.StringFrom("bounced"),
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid status")
	})

	t.Run("valid status values are accepted", func(t *testing.T) {
		for _, status := range []domainmodels.PaymentStatus{
			domainmodels.PaymentStatusPending,
			domainmodels.PaymentStatusProcessed,
			domainmodels.PaymentStatusPaid,
			domainmodels.PaymentStatusFailed,
		} {
			err := svc.Update(ctx, payment.UpdatePayment{
				IDs:    []uint64{99999},
				Status: null.StringFrom(string(status)),
			})
			// May error on DB (no row found) but should NOT error on validation
			if err != nil {
				require.NotContains(t, err.Error(), "invalid status", "status %s should be valid", status)
			}
		}
	})
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := payment.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one payment ID is required")
}
