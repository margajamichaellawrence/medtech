package job_test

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
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/job"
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

func seedDoctor(t *testing.T, ctx context.Context, tx *sql.Tx, email string) *models.User {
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
	require.NoError(t, err, "seed doctor")
	return u
}

func newTestJob(doctorID uint64) job.CreateJob {
	return job.CreateJob{
		DoctorID: doctorID,
		Title:    "Test Transcription Job",
		Priority: domainmodels.JobPriorityNormal,
	}
}

// --- Repo Create ---

type createTestCase struct {
	name       string
	input      func(doctorID uint64) job.CreateJob
	assertions func(t *testing.T, result *domainmodels.Job, err error)
}

func getCreateTestCases() []createTestCase {
	return []createTestCase{
		{
			name: "create job with required fields",
			input: func(doctorID uint64) job.CreateJob {
				return job.CreateJob{
					DoctorID: doctorID,
					Title:    "Basic Job",
					Priority: domainmodels.JobPriorityNormal,
				}
			},
			assertions: func(t *testing.T, result *domainmodels.Job, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.Equal(t, "Basic Job", result.Title)
				require.Equal(t, domainmodels.JobStatusPending, result.Status)
				require.Equal(t, domainmodels.JobPriorityNormal, result.Priority)
				require.False(t, result.MedtechID.Valid)
			},
		},
		{
			name: "create urgent job with audio",
			input: func(doctorID uint64) job.CreateJob {
				return job.CreateJob{
					DoctorID:        doctorID,
					Title:           "Urgent Job",
					Priority:        domainmodels.JobPriorityUrgent,
					AudioFileURL:    null.StringFrom("https://example.com/audio.mp3"),
					DurationSeconds: null.UintFrom(300),
				}
			},
			assertions: func(t *testing.T, result *domainmodels.Job, err error) {
				require.NoError(t, err)
				require.Equal(t, domainmodels.JobPriorityUrgent, result.Priority)
				require.True(t, result.AudioFileURL.Valid)
				require.Equal(t, "https://example.com/audio.mp3", result.AudioFileURL.String)
				require.True(t, result.DurationSeconds.Valid)
				require.Equal(t, uint(300), result.DurationSeconds.Uint)
			},
		},
	}
}

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := job.NewRepo()

	for _, tc := range getCreateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			doc := seedDoctor(t, ctx, tx, tc.name+"@test.com")
			result, err := repo.Create(ctx, tx, tc.input(doc.ID))
			tc.assertions(t, result, err)
		})
	}
}

// --- Store Jobs ---

func TestStoreJobs(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := job.NewRepo()
	store := job.NewStore()

	doc := seedDoctor(t, ctx, tx, "job-store@test.com")

	_, err := repo.Create(ctx, tx, newTestJob(doc.ID))
	require.NoError(t, err, "seed job 1")

	j2 := newTestJob(doc.ID)
	j2.Priority = domainmodels.JobPriorityHigh
	_, err = repo.Create(ctx, tx, j2)
	require.NoError(t, err, "seed job 2")

	t.Run("no filter returns all", func(t *testing.T) {
		results, err := store.Jobs(ctx, tx, job.Filter{})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 2)
	})

	t.Run("filter by doctor", func(t *testing.T) {
		results, err := store.Jobs(ctx, tx, job.Filter{DoctorIDs: []uint64{doc.ID}})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 2)
		for _, j := range results {
			require.Equal(t, doc.ID, j.DoctorID)
		}
	})

	t.Run("filter by status", func(t *testing.T) {
		results, err := store.Jobs(ctx, tx, job.Filter{
			Status: null.StringFrom(string(domainmodels.JobStatusPending)),
		})
		require.NoError(t, err)
		for _, j := range results {
			require.Equal(t, domainmodels.JobStatusPending, j.Status)
		}
	})
}

// --- Store Job ---

func TestStoreJob(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := job.NewRepo()
	store := job.NewStore()

	doc := seedDoctor(t, ctx, tx, "job-single@test.com")
	created, err := repo.Create(ctx, tx, newTestJob(doc.ID))
	require.NoError(t, err, "seed job")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.Job(ctx, tx, job.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.Job(ctx, tx, job.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}

// --- Repo Update ---

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := job.NewRepo()
	store := job.NewStore()

	doc := seedDoctor(t, ctx, tx, "job-update@test.com")
	created, err := repo.Create(ctx, tx, newTestJob(doc.ID))
	require.NoError(t, err, "seed job")

	err = repo.Update(ctx, tx, job.UpdateJob{
		IDs:    []uint64{created.ID},
		Status: null.StringFrom(string(domainmodels.JobStatusAssigned)),
		Title:  null.StringFrom("Updated Title"),
	})
	require.NoError(t, err, "update job")

	found, err := store.Job(ctx, tx, job.Filter{IDs: []uint64{created.ID}})
	require.NoError(t, err, "fetch updated job")
	require.Equal(t, domainmodels.JobStatusAssigned, found.Status)
	require.Equal(t, "Updated Title", found.Title)
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := job.NewRepo()
	store := job.NewStore()

	doc := seedDoctor(t, ctx, tx, "job-delete@test.com")
	created, err := repo.Create(ctx, tx, newTestJob(doc.ID))
	require.NoError(t, err, "seed job")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete job")

	_, err = store.Job(ctx, tx, job.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "job should not be found after delete")
}
