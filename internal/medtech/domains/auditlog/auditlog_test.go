package auditlog_test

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
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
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

// --- Repo Create ---

type createTestCase struct {
	name       string
	input      auditlog.CreateAuditLog
	assertions func(t *testing.T, result *domainmodels.AuditLog, err error)
}

func getCreateTestCases(userID uint64) []createTestCase {
	return []createTestCase{
		{
			name: "create log with all fields",
			input: auditlog.CreateAuditLog{
				UserID:       null.Uint64From(userID),
				Action:       "user.created",
				ResourceType: "user",
				ResourceID:   null.Uint64From(42),
				IPAddress:    null.StringFrom("192.168.1.1"),
				Details:      map[string]any{"email": "test@test.com"},
			},
			assertions: func(t *testing.T, result *domainmodels.AuditLog, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.True(t, result.UserID.Valid)
				require.Equal(t, userID, result.UserID.Uint64)
				require.Equal(t, "user.created", result.Action)
				require.Equal(t, "user", result.ResourceType)
				require.True(t, result.ResourceID.Valid)
				require.Equal(t, uint64(42), result.ResourceID.Uint64)
				require.Equal(t, "192.168.1.1", result.IPAddress.String)
				require.Equal(t, "test@test.com", result.Details["email"])
			},
		},
		{
			name: "create log without optional fields",
			input: auditlog.CreateAuditLog{
				Action:       "system.startup",
				ResourceType: "system",
			},
			assertions: func(t *testing.T, result *domainmodels.AuditLog, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.False(t, result.UserID.Valid)
				require.Equal(t, "system.startup", result.Action)
				require.False(t, result.ResourceID.Valid)
				require.False(t, result.IPAddress.Valid)
				require.Nil(t, result.Details)
			},
		},
	}
}

func seedUser(t *testing.T, ctx context.Context, tx *sql.Tx) *models.User {
	t.Helper()
	u := &models.User{
		Email:        "auditlog-user@test.com",
		PasswordHash: "hashed",
		FirstName:    "Test",
		LastName:     "User",
		Role:         "admin",
		Status:       "active",
	}
	err := u.Insert(ctx, tx, boil.Infer())
	require.NoError(t, err, "seed user")
	return u
}

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := auditlog.NewRepo()
	u := seedUser(t, ctx, tx)

	for _, tc := range getCreateTestCases(u.ID) {
		t.Run(tc.name, func(t *testing.T) {
			result, err := repo.Create(ctx, tx, tc.input)
			tc.assertions(t, result, err)
		})
	}
}

// --- Store AuditLogs ---

func TestStoreAuditLogs(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := auditlog.NewRepo()
	store := auditlog.NewStore()

	_, err := repo.Create(ctx, tx, auditlog.CreateAuditLog{
		Action:       "user.created",
		ResourceType: "user",
	})
	require.NoError(t, err, "seed log 1")

	_, err = repo.Create(ctx, tx, auditlog.CreateAuditLog{
		Action:       "job.created",
		ResourceType: "job",
	})
	require.NoError(t, err, "seed log 2")

	t.Run("no filter returns all", func(t *testing.T) {
		results, err := store.AuditLogs(ctx, tx, auditlog.Filter{})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 2)
	})

	t.Run("filter by action", func(t *testing.T) {
		results, err := store.AuditLogs(ctx, tx, auditlog.Filter{
			Action: null.StringFrom("user.created"),
		})
		require.NoError(t, err)
		for _, l := range results {
			require.Equal(t, "user.created", l.Action)
		}
	})

	t.Run("filter by resource type", func(t *testing.T) {
		results, err := store.AuditLogs(ctx, tx, auditlog.Filter{
			ResourceType: null.StringFrom("job"),
		})
		require.NoError(t, err)
		for _, l := range results {
			require.Equal(t, "job", l.ResourceType)
		}
	})
}

// --- Store AuditLog ---

func TestStoreAuditLog(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := auditlog.NewRepo()
	store := auditlog.NewStore()

	created, err := repo.Create(ctx, tx, auditlog.CreateAuditLog{
		Action:       "test.action",
		ResourceType: "test",
	})
	require.NoError(t, err, "seed log")

	t.Run("find by ID", func(t *testing.T) {
		found, err := store.AuditLog(ctx, tx, auditlog.Filter{IDs: []uint64{created.ID}})
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := store.AuditLog(ctx, tx, auditlog.Filter{IDs: []uint64{999999}})
		require.Error(t, err)
	})
}
