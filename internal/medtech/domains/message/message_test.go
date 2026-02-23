package message_test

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

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/message"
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
		Email:        "msg-doc@test.com",
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "Doctor",
		Role:         "doctor",
		Status:       "active",
	}
	require.NoError(t, doc.Insert(ctx, tx, boil.Infer()), "seed doctor")

	mt := &models.User{
		Email:        "msg-mt@test.com",
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "Medtech",
		Role:         "medtech",
		Status:       "active",
	}
	require.NoError(t, mt.Insert(ctx, tx, boil.Infer()), "seed medtech")

	j := &models.Job{
		DoctorID: doc.ID,
		Title:    "Message Job",
		Status:   "assigned",
		Priority: "normal",
	}
	require.NoError(t, j.Insert(ctx, tx, boil.Infer()), "seed job")

	return seedData{doctor: doc, medtech: mt, job: j}
}

// --- Repo Create ---

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := message.NewRepo()
	s := seed(t, ctx, tx)

	result, err := repo.Create(ctx, tx, message.CreateMessage{
		JobID:       s.job.ID,
		SenderID:    s.doctor.ID,
		RecipientID: s.medtech.ID,
		Content:     "Please review section 2",
	})
	require.NoError(t, err)
	require.NotZero(t, result.ID)
	require.Equal(t, s.job.ID, result.JobID)
	require.Equal(t, s.doctor.ID, result.SenderID)
	require.Equal(t, s.medtech.ID, result.RecipientID)
	require.Equal(t, "Please review section 2", result.Content)
	require.False(t, result.ReadAt.Valid)
}

// --- Store Messages ---

func TestStoreMessages(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := message.NewRepo()
	store := message.NewStore()
	s := seed(t, ctx, tx)

	_, err := repo.Create(ctx, tx, message.CreateMessage{
		JobID:       s.job.ID,
		SenderID:    s.doctor.ID,
		RecipientID: s.medtech.ID,
		Content:     "Message 1",
	})
	require.NoError(t, err, "seed message 1")

	_, err = repo.Create(ctx, tx, message.CreateMessage{
		JobID:       s.job.ID,
		SenderID:    s.medtech.ID,
		RecipientID: s.doctor.ID,
		Content:     "Message 2",
	})
	require.NoError(t, err, "seed message 2")

	t.Run("filter by job", func(t *testing.T) {
		results, err := store.Messages(ctx, tx, message.Filter{JobIDs: []uint64{s.job.ID}})
		require.NoError(t, err)
		require.Len(t, results, 2)
	})

	t.Run("filter by sender", func(t *testing.T) {
		results, err := store.Messages(ctx, tx, message.Filter{
			SenderID: null.Uint64From(s.doctor.ID),
		})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.Equal(t, "Message 1", results[0].Content)
	})

	t.Run("filter by recipient", func(t *testing.T) {
		results, err := store.Messages(ctx, tx, message.Filter{
			RecipientID: null.Uint64From(s.doctor.ID),
		})
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.Equal(t, "Message 2", results[0].Content)
	})
}

// --- Store Message ---

func TestStoreMessage(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := message.NewRepo()
	store := message.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, message.CreateMessage{
		JobID:       s.job.ID,
		SenderID:    s.doctor.ID,
		RecipientID: s.medtech.ID,
		Content:     "Single message",
	})
	require.NoError(t, err, "seed message")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.Message(ctx, tx, message.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.Message(ctx, tx, message.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}

// --- Repo Update (mark as read) ---

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := message.NewRepo()
	store := message.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, message.CreateMessage{
		JobID:       s.job.ID,
		SenderID:    s.doctor.ID,
		RecipientID: s.medtech.ID,
		Content:     "Mark me read",
	})
	require.NoError(t, err, "seed message")

	now := time.Now().Truncate(time.Second)
	err = repo.Update(ctx, tx, message.UpdateMessage{
		IDs:    []uint64{created.ID},
		ReadAt: null.TimeFrom(now),
	})
	require.NoError(t, err, "update message")

	found, err := store.Message(ctx, tx, message.Filter{IDs: []uint64{created.ID}})
	require.NoError(t, err, "fetch updated message")
	require.True(t, found.ReadAt.Valid)
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := message.NewRepo()
	store := message.NewStore()
	s := seed(t, ctx, tx)

	created, err := repo.Create(ctx, tx, message.CreateMessage{
		JobID:       s.job.ID,
		SenderID:    s.doctor.ID,
		RecipientID: s.medtech.ID,
		Content:     "Delete me",
	})
	require.NoError(t, err, "seed message")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete message")

	_, err = store.Message(ctx, tx, message.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "message should not be found after delete")
}
