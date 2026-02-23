package doctorprofile_test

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
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/doctorprofile"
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
		LastName:     "Doctor",
		Role:         "doctor",
		Status:       "active",
	}
	err := u.Insert(ctx, tx, boil.Infer())
	require.NoError(t, err, "seed user")
	return u
}

func newTestProfile(userID uint64) doctorprofile.CreateDoctorProfile {
	return doctorprofile.CreateDoctorProfile{
		UserID:        userID,
		Specialty:     null.StringFrom("Cardiology"),
		LicenseNumber: null.StringFrom("LIC-12345"),
		NPINumber:     null.StringFrom("NPI-67890"),
	}
}

// --- Repo Create ---

type createTestCase struct {
	name       string
	input      func(userID uint64) doctorprofile.CreateDoctorProfile
	assertions func(t *testing.T, result *domainmodels.DoctorProfile, err error)
}

func getCreateTestCases() []createTestCase {
	return []createTestCase{
		{
			name: "create profile with all fields",
			input: func(userID uint64) doctorprofile.CreateDoctorProfile {
				return doctorprofile.CreateDoctorProfile{
					UserID:        userID,
					Specialty:     null.StringFrom("Cardiology"),
					LicenseNumber: null.StringFrom("LIC-001"),
					NPINumber:     null.StringFrom("NPI-001"),
				}
			},
			assertions: func(t *testing.T, result *domainmodels.DoctorProfile, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.Equal(t, "Cardiology", result.Specialty.String)
				require.Equal(t, "LIC-001", result.LicenseNumber.String)
				require.Equal(t, "NPI-001", result.NPINumber.String)
			},
		},
		{
			name: "create profile without optional fields",
			input: func(userID uint64) doctorprofile.CreateDoctorProfile {
				return doctorprofile.CreateDoctorProfile{
					UserID: userID,
				}
			},
			assertions: func(t *testing.T, result *domainmodels.DoctorProfile, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.False(t, result.Specialty.Valid)
				require.False(t, result.LicenseNumber.Valid)
				require.False(t, result.NPINumber.Valid)
			},
		},
	}
}

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := doctorprofile.NewRepo()

	for _, tc := range getCreateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			u := seedUser(t, ctx, tx, tc.name+"@test.com")
			result, err := repo.Create(ctx, tx, tc.input(u.ID))
			tc.assertions(t, result, err)
		})
	}
}

// --- Store DoctorProfiles ---

type storeProfilesTestCase struct {
	name       string
	filter     doctorprofile.Filter
	assertions func(t *testing.T, results []*domainmodels.DoctorProfile, err error)
}

func getStoreProfilesTestCases() []storeProfilesTestCase {
	return []storeProfilesTestCase{
		{
			name:   "no filter returns all",
			filter: doctorprofile.Filter{},
			assertions: func(t *testing.T, results []*domainmodels.DoctorProfile, err error) {
				require.NoError(t, err)
				require.GreaterOrEqual(t, len(results), 2)
			},
		},
		{
			name:   "filter by specialty",
			filter: doctorprofile.Filter{Specialty: null.StringFrom("Neurology")},
			assertions: func(t *testing.T, results []*domainmodels.DoctorProfile, err error) {
				require.NoError(t, err)
				for _, p := range results {
					require.Equal(t, "Neurology", p.Specialty.String)
				}
			},
		},
	}
}

func TestStoreDoctorProfiles(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := doctorprofile.NewRepo()
	store := doctorprofile.NewStore()

	u1 := seedUser(t, ctx, tx, "dp-store1@test.com")
	u2 := seedUser(t, ctx, tx, "dp-store2@test.com")

	_, err := repo.Create(ctx, tx, newTestProfile(u1.ID))
	require.NoError(t, err, "seed profile 1")

	p2 := newTestProfile(u2.ID)
	p2.Specialty = null.StringFrom("Neurology")
	_, err = repo.Create(ctx, tx, p2)
	require.NoError(t, err, "seed profile 2")

	for _, tc := range getStoreProfilesTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			results, err := store.DoctorProfiles(ctx, tx, tc.filter)
			tc.assertions(t, results, err)
		})
	}
}

// --- Store DoctorProfile ---

func TestStoreDoctorProfile(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := doctorprofile.NewRepo()
	store := doctorprofile.NewStore()

	u := seedUser(t, ctx, tx, "dp-single@test.com")
	created, err := repo.Create(ctx, tx, newTestProfile(u.ID))
	require.NoError(t, err, "seed profile")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.DoctorProfile(ctx, tx, doctorprofile.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
	})

	t.Run("find by user ID", func(t *testing.T) {
		found, err := store.DoctorProfile(ctx, tx, doctorprofile.Filter{UserIDs: []uint64{u.ID}})
		require.NoError(t, err)
		require.Equal(t, u.ID, found.UserID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.DoctorProfile(ctx, tx, doctorprofile.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}

// --- Repo Update ---

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := doctorprofile.NewRepo()
	store := doctorprofile.NewStore()

	u := seedUser(t, ctx, tx, "dp-update@test.com")
	created, err := repo.Create(ctx, tx, newTestProfile(u.ID))
	require.NoError(t, err, "seed profile")

	err = repo.Update(ctx, tx, doctorprofile.UpdateDoctorProfile{
		IDs:       []uint64{created.ID},
		Specialty: null.StringFrom("Oncology"),
	})
	require.NoError(t, err, "update profile")

	found, err := store.DoctorProfile(ctx, tx, doctorprofile.Filter{IDs: []uint64{created.ID}})
	require.NoError(t, err, "fetch updated profile")
	require.Equal(t, "Oncology", found.Specialty.String)
	require.Equal(t, "LIC-12345", found.LicenseNumber.String, "unchanged field should remain")
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := doctorprofile.NewRepo()
	store := doctorprofile.NewStore()

	u := seedUser(t, ctx, tx, "dp-delete@test.com")
	created, err := repo.Create(ctx, tx, newTestProfile(u.ID))
	require.NoError(t, err, "seed profile")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete profile")

	_, err = store.DoctorProfile(ctx, tx, doctorprofile.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "profile should not be found after delete")
}
