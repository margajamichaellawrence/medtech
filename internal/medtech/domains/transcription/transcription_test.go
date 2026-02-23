package transcription_test

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/transcription"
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

func seedJob(t *testing.T, ctx context.Context, tx *sql.Tx) *models.Job {
	t.Helper()
	u := &models.User{
		Email:        "transcription-doc@test.com",
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "Doctor",
		Role:         "doctor",
		Status:       "active",
	}
	err := u.Insert(ctx, tx, boil.Infer())
	require.NoError(t, err, "seed user")

	j := &models.Job{
		DoctorID: u.ID,
		Title:    "Test Job",
		Status:   "pending",
		Priority: "normal",
	}
	err = j.Insert(ctx, tx, boil.Infer())
	require.NoError(t, err, "seed job")
	return j
}

func newTestTranscription(jobID uint64) transcription.CreateTranscription {
	return transcription.CreateTranscription{
		JobID:   jobID,
		Content: "Patient presents with chest pain...",
		Version: 1,
	}
}

// --- Repo Create ---

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := transcription.NewRepo()
	j := seedJob(t, ctx, tx)

	result, err := repo.Create(ctx, tx, newTestTranscription(j.ID))
	require.NoError(t, err)
	require.NotZero(t, result.ID)
	require.Equal(t, j.ID, result.JobID)
	require.Equal(t, "Patient presents with chest pain...", result.Content)
	require.Equal(t, uint(1), result.Version)
	require.False(t, result.SubmittedAt.Valid)
}

// --- Store Transcriptions ---

func TestStoreTranscriptions(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := transcription.NewRepo()
	store := transcription.NewStore()
	j := seedJob(t, ctx, tx)

	_, err := repo.Create(ctx, tx, newTestTranscription(j.ID))
	require.NoError(t, err, "seed transcription 1")

	t2 := newTestTranscription(j.ID)
	t2.Version = 2
	t2.Content = "Revised content..."
	_, err = repo.Create(ctx, tx, t2)
	require.NoError(t, err, "seed transcription 2")

	t.Run("filter by job ID", func(t *testing.T) {
		results, err := store.Transcriptions(ctx, tx, transcription.Filter{JobIDs: []uint64{j.ID}})
		require.NoError(t, err)
		require.Len(t, results, 2)
	})
}

// --- Store Transcription ---

func TestStoreTranscription(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := transcription.NewRepo()
	store := transcription.NewStore()
	j := seedJob(t, ctx, tx)

	created, err := repo.Create(ctx, tx, newTestTranscription(j.ID))
	require.NoError(t, err, "seed transcription")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.Transcription(ctx, tx, transcription.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.Transcription(ctx, tx, transcription.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}

// --- Repo Update ---

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := transcription.NewRepo()
	store := transcription.NewStore()
	j := seedJob(t, ctx, tx)

	created, err := repo.Create(ctx, tx, newTestTranscription(j.ID))
	require.NoError(t, err, "seed transcription")

	err = repo.Update(ctx, tx, transcription.UpdateTranscription{
		IDs:     []uint64{created.ID},
		Content: null.StringFrom("Updated content..."),
	})
	require.NoError(t, err, "update transcription")

	found, err := store.Transcription(ctx, tx, transcription.Filter{IDs: []uint64{created.ID}})
	require.NoError(t, err, "fetch updated transcription")
	require.Equal(t, "Updated content...", found.Content)
	require.Equal(t, uint(1), found.Version, "unchanged field should remain")
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := transcription.NewRepo()
	store := transcription.NewStore()
	j := seedJob(t, ctx, tx)

	created, err := repo.Create(ctx, tx, newTestTranscription(j.ID))
	require.NoError(t, err, "seed transcription")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete transcription")

	_, err = store.Transcription(ctx, tx, transcription.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "transcription should not be found after delete")
}
