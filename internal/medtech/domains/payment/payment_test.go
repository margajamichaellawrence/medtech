package payment_test

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/payment"
	"github.com/lawrencemichaelmargaja/medtech/internal/testsuite"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

var suite *testsuite.Suite

func TestMain(m *testing.M) {
	ctx := context.Background()
	s, cleanup, err := testsuite.New(ctx)
	if err != nil {
		log.Fatalf("setting up test suite: %v", err)
	}
	defer cleanup()
	suite = s
	os.Exit(m.Run())
}

func setupTx(t *testing.T) (context.Context, *sql.Tx) {
	t.Helper()
	db := suite.UseDB(t)
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err, "begin tx")
	t.Cleanup(func() { tx.Rollback() })
	return ctx, tx
}

type seedData struct {
	doctor  *models.User
	medtech *models.User
	job     *models.Job
}

func seed(t *testing.T, ctx context.Context, tx *sql.Tx) seedData {
	t.Helper()

	doc := &models.User{
		Email:        "pay-doc@test.com",
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "Doctor",
		Role:         "doctor",
		Status:       "active",
	}
	require.NoError(t, doc.Insert(ctx, tx, boil.Infer()), "seed doctor")

	mt := &models.User{
		Email:        "pay-mt@test.com",
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "Medtech",
		Role:         "medtech",
		Status:       "active",
	}
	require.NoError(t, mt.Insert(ctx, tx, boil.Infer()), "seed medtech")

	j := &models.Job{
		DoctorID: doc.ID,
		Title:    "Payment Job",
		Status:   "completed",
		Priority: "normal",
	}
	require.NoError(t, j.Insert(ctx, tx, boil.Infer()), "seed job")

	return seedData{doctor: doc, medtech: mt, job: j}
}

// --- Repo Create ---

type createTestCase struct {
	name       string
	input      func(s seedData) payment.CreatePayment
	assertions func(t *testing.T, result *domainmodels.Payment, s seedData, err error)
}

func getCreateTestCases() []createTestCase {
	return []createTestCase{
		{
			name: "create payment with amount",
			input: func(s seedData) payment.CreatePayment {
				return payment.CreatePayment{
					JobID:     s.job.ID,
					MedtechID: s.medtech.ID,
					Amount:    150.75,
				}
			},
			assertions: func(t *testing.T, result *domainmodels.Payment, s seedData, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.Equal(t, s.job.ID, result.JobID)
				require.Equal(t, s.medtech.ID, result.MedtechID)
				require.InDelta(t, 150.75, result.Amount, 0.01)
				require.Equal(t, domainmodels.PaymentStatusPending, result.Status)
				require.False(t, result.PaidAt.Valid)
			},
		},
		{
			name: "create payment with zero amount",
			input: func(s seedData) payment.CreatePayment {
				return payment.CreatePayment{
					JobID:     s.job.ID,
					MedtechID: s.medtech.ID,
					Amount:    0,
				}
			},
			assertions: func(t *testing.T, result *domainmodels.Payment, s seedData, err error) {
				require.NoError(t, err)
				require.InDelta(t, 0, result.Amount, 0.01)
				require.Equal(t, domainmodels.PaymentStatusPending, result.Status)
			},
		},
	}
}

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := payment.NewRepo()
	s := seed(t, ctx, tx)

	for _, tc := range getCreateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			result, err := repo.Create(ctx, tx, tc.input(s))
			tc.assertions(t, result, s, err)
		})
	}
}

// --- Store Payments ---

func TestStorePayments(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := payment.NewRepo()
	store := payment.NewStore()
	s := seed(t, ctx, tx)

	_, err := repo.Create(ctx, tx, payment.CreatePayment{
		JobID:     s.job.ID,
		MedtechID: s.medtech.ID,
		Amount:    100.00,
	})
	require.NoError(t, err, "seed payment 1")

	_, err = repo.Create(ctx, tx, payment.CreatePayment{
		JobID:     s.job.ID,
		MedtechID: s.medtech.ID,
		Amount:    200.00,
	})
	require.NoError(t, err, "seed payment 2")

	t.Run("no filter returns all", func(t *testing.T) {
		results, err := store.Payments(ctx, tx, payment.Filter{})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 2)
	})

	t.Run("filter by medtech", func(t *testing.T) {
		results, err := store.Payments(ctx, tx, payment.Filter{
			MedtechID: null.Uint64From(s.medtech.ID),
		})
		require.NoError(t, err)
		for _, p := range results {
			require.Equal(t, s.medtech.ID, p.MedtechID)
		}
	})

	t.Run("filter by status", func(t *testing.T) {
		results, err := store.Payments(ctx, tx, payment.Filter{
			Status: null.StringFrom(string(domainmodels.PaymentStatusPending)),
		})
		require.NoError(t, err)
		for _, p := range results {
			require.Equal(t, domainmodels.PaymentStatusPending, p.Status)
		}
	})
}

// --- Store Payment ---

func TestStorePayment(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := payment.NewRepo()
	store := payment.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, payment.CreatePayment{
		JobID:     s.job.ID,
		MedtechID: s.medtech.ID,
		Amount:    99.99,
	})
	require.NoError(t, err, "seed payment")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.Payment(ctx, tx, payment.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
		require.InDelta(t, 99.99, found.Amount, 0.01)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.Payment(ctx, tx, payment.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}

// --- Repo Update ---

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := payment.NewRepo()
	store := payment.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, payment.CreatePayment{
		JobID:     s.job.ID,
		MedtechID: s.medtech.ID,
		Amount:    50.00,
	})
	require.NoError(t, err, "seed payment")

	t.Run("update status to paid", func(t *testing.T) {
		now := time.Now().Truncate(time.Second)
		err := repo.Update(ctx, tx, payment.UpdatePayment{
			IDs:    []uint64{created.ID},
			Status: null.StringFrom(string(domainmodels.PaymentStatusPaid)),
			PaidAt: null.TimeFrom(now),
		})
		require.NoError(t, err, "update payment")

		found, err := store.Payment(ctx, tx, payment.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err, "fetch updated payment")
		require.Equal(t, domainmodels.PaymentStatusPaid, found.Status)
		require.True(t, found.PaidAt.Valid)
	})

	t.Run("update amount only", func(t *testing.T) {
		err := repo.Update(ctx, tx, payment.UpdatePayment{
			IDs:    []uint64{created.ID},
			Amount: null.Float64From(75.50),
		})
		require.NoError(t, err, "update amount")

		found, err := store.Payment(ctx, tx, payment.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err, "fetch updated payment")
		require.InDelta(t, 75.50, found.Amount, 0.01)
	})
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := payment.NewRepo()
	store := payment.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, payment.CreatePayment{
		JobID:     s.job.ID,
		MedtechID: s.medtech.ID,
		Amount:    25.00,
	})
	require.NoError(t, err, "seed payment")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete payment")

	_, err = store.Payment(ctx, tx, payment.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "payment should not be found after delete")
}
