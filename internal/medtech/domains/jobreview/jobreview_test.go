package jobreview_test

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
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/jobreview"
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
	doctor        *models.User
	job           *models.Job
	transcription *models.Transcription
}

func seed(t *testing.T, ctx context.Context, tx *sql.Tx) seedData {
	t.Helper()

	doc := &models.User{
		Email:        "jr-doc@test.com",
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "Doctor",
		Role:         "doctor",
		Status:       "active",
	}
	require.NoError(t, doc.Insert(ctx, tx, boil.Infer()), "seed doctor")

	j := &models.Job{
		DoctorID: doc.ID,
		Title:    "Review Job",
		Status:   "submitted",
		Priority: "normal",
	}
	require.NoError(t, j.Insert(ctx, tx, boil.Infer()), "seed job")

	tr := &models.Transcription{
		JobID:   j.ID,
		Content: "Transcription content...",
		Version: 1,
	}
	require.NoError(t, tr.Insert(ctx, tx, boil.Infer()), "seed transcription")

	return seedData{doctor: doc, job: j, transcription: tr}
}

// --- Repo Create ---

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := jobreview.NewRepo()
	s := seed(t, ctx, tx)

	t.Run("create review with comments", func(t *testing.T) {
		result, err := repo.Create(ctx, tx, jobreview.CreateJobReview{
			JobID:           s.job.ID,
			ReviewerID:      s.doctor.ID,
			TranscriptionID: s.transcription.ID,
			Status:          domainmodels.ReviewStatusApproved,
			Comments:        null.StringFrom("Looks good"),
		})
		require.NoError(t, err)
		require.NotZero(t, result.ID)
		require.Equal(t, domainmodels.ReviewStatusApproved, result.Status)
		require.True(t, result.Comments.Valid)
		require.Equal(t, "Looks good", result.Comments.String)
	})

	t.Run("create review without comments", func(t *testing.T) {
		result, err := repo.Create(ctx, tx, jobreview.CreateJobReview{
			JobID:           s.job.ID,
			ReviewerID:      s.doctor.ID,
			TranscriptionID: s.transcription.ID,
			Status:          domainmodels.ReviewStatusRevisionRequested,
		})
		require.NoError(t, err)
		require.Equal(t, domainmodels.ReviewStatusRevisionRequested, result.Status)
		require.False(t, result.Comments.Valid)
	})
}

// --- Store JobReviews ---

func TestStoreJobReviews(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := jobreview.NewRepo()
	store := jobreview.NewStore()
	s := seed(t, ctx, tx)

	_, err := repo.Create(ctx, tx, jobreview.CreateJobReview{
		JobID:           s.job.ID,
		ReviewerID:      s.doctor.ID,
		TranscriptionID: s.transcription.ID,
		Status:          domainmodels.ReviewStatusApproved,
	})
	require.NoError(t, err, "seed review")

	t.Run("filter by job ID", func(t *testing.T) {
		results, err := store.JobReviews(ctx, tx, jobreview.Filter{JobIDs: []uint64{s.job.ID}})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 1)
	})

	t.Run("filter by status", func(t *testing.T) {
		results, err := store.JobReviews(ctx, tx, jobreview.Filter{
			Status: null.StringFrom(string(domainmodels.ReviewStatusApproved)),
		})
		require.NoError(t, err)
		for _, r := range results {
			require.Equal(t, domainmodels.ReviewStatusApproved, r.Status)
		}
	})
}

// --- Store JobReview ---

func TestStoreJobReview(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := jobreview.NewRepo()
	store := jobreview.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, jobreview.CreateJobReview{
		JobID:           s.job.ID,
		ReviewerID:      s.doctor.ID,
		TranscriptionID: s.transcription.ID,
		Status:          domainmodels.ReviewStatusApproved,
	})
	require.NoError(t, err, "seed review")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.JobReview(ctx, tx, jobreview.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.JobReview(ctx, tx, jobreview.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}

// --- Repo Update ---

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := jobreview.NewRepo()
	store := jobreview.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, jobreview.CreateJobReview{
		JobID:           s.job.ID,
		ReviewerID:      s.doctor.ID,
		TranscriptionID: s.transcription.ID,
		Status:          domainmodels.ReviewStatusApproved,
	})
	require.NoError(t, err, "seed review")

	err = repo.Update(ctx, tx, jobreview.UpdateJobReview{
		IDs:      []uint64{created.ID},
		Status:   null.StringFrom(string(domainmodels.ReviewStatusRevisionRequested)),
		Comments: null.StringFrom("Please fix section 3"),
	})
	require.NoError(t, err, "update review")

	found, err := store.JobReview(ctx, tx, jobreview.Filter{IDs: []uint64{created.ID}})
	require.NoError(t, err, "fetch updated review")
	require.Equal(t, domainmodels.ReviewStatusRevisionRequested, found.Status)
	require.Equal(t, "Please fix section 3", found.Comments.String)
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := jobreview.NewRepo()
	store := jobreview.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, jobreview.CreateJobReview{
		JobID:           s.job.ID,
		ReviewerID:      s.doctor.ID,
		TranscriptionID: s.transcription.ID,
		Status:          domainmodels.ReviewStatusApproved,
	})
	require.NoError(t, err, "seed review")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete review")

	_, err = store.JobReview(ctx, tx, jobreview.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "review should not be found after delete")
}
