package medtechprofile_test

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/medtechprofile"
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

func seedUser(t *testing.T, ctx context.Context, tx *sql.Tx, email string) *models.User {
	t.Helper()
	u := &models.User{
		Email:        email,
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "Medtech",
		Role:         "medtech",
		Status:       "active",
	}
	err := u.Insert(ctx, tx, boil.Infer())
	require.NoError(t, err, "seed user")
	return u
}

func newTestProfile(userID uint64) medtechprofile.CreateMedtechProfile {
	return medtechprofile.CreateMedtechProfile{
		UserID:        userID,
		RatePerMinute: 1.50,
		Specialties:   []string{"cardiology", "radiology"},
		Availability:  domainmodels.AvailabilityAvailable,
	}
}

// --- Repo Create ---

type createTestCase struct {
	name       string
	input      func(userID uint64) medtechprofile.CreateMedtechProfile
	assertions func(t *testing.T, result *domainmodels.MedtechProfile, err error)
}

func getCreateTestCases() []createTestCase {
	return []createTestCase{
		{
			name: "create profile with all fields",
			input: func(userID uint64) medtechprofile.CreateMedtechProfile {
				return medtechprofile.CreateMedtechProfile{
					UserID:        userID,
					RatePerMinute: 2.50,
					Specialties:   []string{"neurology"},
					Availability:  domainmodels.AvailabilityAvailable,
				}
			},
			assertions: func(t *testing.T, result *domainmodels.MedtechProfile, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.InDelta(t, 2.50, result.RatePerMinute, 0.01)
				require.Equal(t, []string{"neurology"}, result.Specialties)
				require.Equal(t, domainmodels.AvailabilityAvailable, result.Availability)
			},
		},
	}
}

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := medtechprofile.NewRepo()

	for _, tc := range getCreateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			u := seedUser(t, ctx, tx, tc.name+"@test.com")
			result, err := repo.Create(ctx, tx, tc.input(u.ID))
			tc.assertions(t, result, err)
		})
	}
}

// --- Store MedtechProfiles ---

func TestStoreMedtechProfiles(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := medtechprofile.NewRepo()
	store := medtechprofile.NewStore()

	u1 := seedUser(t, ctx, tx, "mp-store1@test.com")
	u2 := seedUser(t, ctx, tx, "mp-store2@test.com")

	_, err := repo.Create(ctx, tx, newTestProfile(u1.ID))
	require.NoError(t, err, "seed profile 1")

	p2 := newTestProfile(u2.ID)
	p2.Availability = domainmodels.AvailabilityBusy
	_, err = repo.Create(ctx, tx, p2)
	require.NoError(t, err, "seed profile 2")

	t.Run("no filter returns all", func(t *testing.T) {
		results, err := store.MedtechProfiles(ctx, tx, medtechprofile.Filter{})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 2)
	})

	t.Run("filter by availability", func(t *testing.T) {
		results, err := store.MedtechProfiles(ctx, tx, medtechprofile.Filter{
			Availability: null.StringFrom(string(domainmodels.AvailabilityBusy)),
		})
		require.NoError(t, err)
		for _, p := range results {
			require.Equal(t, domainmodels.AvailabilityBusy, p.Availability)
		}
	})
}

// --- Store MedtechProfile ---

func TestStoreMedtechProfile(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := medtechprofile.NewRepo()
	store := medtechprofile.NewStore()

	u := seedUser(t, ctx, tx, "mp-single@test.com")
	created, err := repo.Create(ctx, tx, newTestProfile(u.ID))
	require.NoError(t, err, "seed profile")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.MedtechProfile(ctx, tx, medtechprofile.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.MedtechProfile(ctx, tx, medtechprofile.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}

// --- Repo Update ---

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := medtechprofile.NewRepo()
	store := medtechprofile.NewStore()

	u := seedUser(t, ctx, tx, "mp-update@test.com")
	created, err := repo.Create(ctx, tx, newTestProfile(u.ID))
	require.NoError(t, err, "seed profile")

	err = repo.Update(ctx, tx, medtechprofile.UpdateMedtechProfile{
		IDs:          []uint64{created.ID},
		Availability: null.StringFrom(string(domainmodels.AvailabilityOffline)),
	})
	require.NoError(t, err, "update profile")

	found, err := store.MedtechProfile(ctx, tx, medtechprofile.Filter{IDs: []uint64{created.ID}})
	require.NoError(t, err, "fetch updated profile")
	require.Equal(t, domainmodels.AvailabilityOffline, found.Availability)
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := medtechprofile.NewRepo()
	store := medtechprofile.NewStore()

	u := seedUser(t, ctx, tx, "mp-delete@test.com")
	created, err := repo.Create(ctx, tx, newTestProfile(u.ID))
	require.NoError(t, err, "seed profile")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete profile")

	_, err = store.MedtechProfile(ctx, tx, medtechprofile.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "profile should not be found after delete")
}
