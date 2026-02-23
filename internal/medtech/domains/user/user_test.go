package user_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
)

func newTestUser(email string) user.CreateUser {
	return user.CreateUser{
		Email:        email,
		PasswordHash: "hashed_password",
		FirstName:    "John",
		LastName:     "Doe",
		Role:         domainmodels.UserRoleDoctor,
	}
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
	input      user.CreateUser
	assertions func(t *testing.T, result *domainmodels.User, err error)
}

func getCreateTestCases() []createTestCase {
	return []createTestCase{
		{
			name: "create user with all fields",
			input: user.CreateUser{
				Email:        "full@test.com",
				PasswordHash: "hashed",
				FirstName:    "Jane",
				LastName:     "Doe",
				Role:         domainmodels.UserRoleDoctor,
				Phone:        null.StringFrom("1234567890"),
			},
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.Equal(t, "full@test.com", result.Email)
				require.Equal(t, "Jane", result.FirstName)
				require.Equal(t, "Doe", result.LastName)
				require.Equal(t, domainmodels.UserRoleDoctor, result.Role)
				require.Equal(t, domainmodels.UserStatusActive, result.Status)
				require.True(t, result.Phone.Valid)
				require.Equal(t, "1234567890", result.Phone.String)
			},
		},
		{
			name: "create user without phone",
			input: user.CreateUser{
				Email:        "nophone@test.com",
				PasswordHash: "hashed",
				FirstName:    "John",
				LastName:     "Smith",
				Role:         domainmodels.UserRoleMedtech,
			},
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.Equal(t, "nophone@test.com", result.Email)
				require.Equal(t, domainmodels.UserRoleMedtech, result.Role)
				require.False(t, result.Phone.Valid)
			},
		},
	}
}

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := user.NewRepo()

	for _, tc := range getCreateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			result, err := repo.Create(ctx, tx, tc.input)
			tc.assertions(t, result, err)
		})
	}
}

// --- Store Users ---

type storeUsersTestCase struct {
	name       string
	filter     user.Filter
	assertions func(t *testing.T, results []*domainmodels.User, err error)
}

func getStoreUsersTestCases() []storeUsersTestCase {
	return []storeUsersTestCase{
		{
			name:   "no filter returns all",
			filter: user.Filter{},
			assertions: func(t *testing.T, results []*domainmodels.User, err error) {
				require.NoError(t, err)
				require.GreaterOrEqual(t, len(results), 2)
			},
		},
		{
			name:   "filter by role",
			filter: user.Filter{Role: null.StringFrom(string(domainmodels.UserRoleDoctor))},
			assertions: func(t *testing.T, results []*domainmodels.User, err error) {
				require.NoError(t, err)
				for _, u := range results {
					require.Equal(t, domainmodels.UserRoleDoctor, u.Role)
				}
			},
		},
		{
			name:   "filter by email",
			filter: user.Filter{Email: null.StringFrom("medtech1@test.com")},
			assertions: func(t *testing.T, results []*domainmodels.User, err error) {
				require.NoError(t, err)
				require.Len(t, results, 1)
				require.Equal(t, "medtech1@test.com", results[0].Email)
			},
		},
	}
}

func TestStoreUsers(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := user.NewRepo()
	store := user.NewStore()

	// Seed data
	_, err := repo.Create(ctx, tx, newTestUser("doctor1@test.com"))
	require.NoError(t, err, "seed doctor")

	medtechInput := newTestUser("medtech1@test.com")
	medtechInput.Role = domainmodels.UserRoleMedtech
	_, err = repo.Create(ctx, tx, medtechInput)
	require.NoError(t, err, "seed medtech")

	for _, tc := range getStoreUsersTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			results, err := store.Users(ctx, tx, tc.filter)
			tc.assertions(t, results, err)
		})
	}
}

// --- Store User ---

type storeUserTestCase struct {
	name       string
	filter     func(createdID uint64) user.Filter
	assertions func(t *testing.T, result *domainmodels.User, createdID uint64, err error)
}

func getStoreUserTestCases() []storeUserTestCase {
	return []storeUserTestCase{
		{
			name:   "find by ID",
			filter: func(id uint64) user.Filter { return user.Filter{IDs: []uint64{id}} },
			assertions: func(t *testing.T, result *domainmodels.User, createdID uint64, err error) {
				require.NoError(t, err)
				require.Equal(t, createdID, result.ID)
			},
		},
		{
			name:   "not found",
			filter: func(_ uint64) user.Filter { return user.Filter{IDs: []uint64{999999}} },
			assertions: func(t *testing.T, result *domainmodels.User, _ uint64, err error) {
				require.Error(t, err)
				require.Nil(t, result)
			},
		},
	}
}

func TestStoreUser(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := user.NewRepo()
	store := user.NewStore()

	created, err := repo.Create(ctx, tx, newTestUser("single@test.com"))
	require.NoError(t, err, "seed user")

	for _, tc := range getStoreUserTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			result, err := store.User(ctx, tx, tc.filter(created.ID))
			tc.assertions(t, result, created.ID, err)
		})
	}
}

// --- Repo Update ---

type updateTestCase struct {
	name       string
	input      func(id uint64) user.UpdateUser
	assertions func(t *testing.T, found *domainmodels.User)
}

func getUpdateTestCases() []updateTestCase {
	return []updateTestCase{
		{
			name: "update name and status",
			input: func(id uint64) user.UpdateUser {
				return user.UpdateUser{
					IDs:       []uint64{id},
					FirstName: null.StringFrom("Updated"),
					Status:    null.StringFrom(string(domainmodels.UserStatusSuspended)),
				}
			},
			assertions: func(t *testing.T, found *domainmodels.User) {
				require.Equal(t, "Updated", found.FirstName)
				require.Equal(t, domainmodels.UserStatusSuspended, found.Status)
				require.Equal(t, "Doe", found.LastName, "unchanged field should remain")
			},
		},
		{
			name: "update role only",
			input: func(id uint64) user.UpdateUser {
				return user.UpdateUser{
					IDs:  []uint64{id},
					Role: null.StringFrom(string(domainmodels.UserRoleAdmin)),
				}
			},
			assertions: func(t *testing.T, found *domainmodels.User) {
				require.Equal(t, domainmodels.UserRoleAdmin, found.Role)
			},
		},
	}
}

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := user.NewRepo()
	store := user.NewStore()

	for _, tc := range getUpdateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			created, err := repo.Create(ctx, tx, newTestUser(tc.name+"@test.com"))
			require.NoError(t, err, "seed user")

			err = repo.Update(ctx, tx, tc.input(created.ID))
			require.NoError(t, err, "update user")

			found, err := store.User(ctx, tx, user.Filter{IDs: []uint64{created.ID}})
			require.NoError(t, err, "fetch updated user")

			tc.assertions(t, found)
		})
	}
}

// --- Repo Delete ---

type deleteTestCase struct {
	name       string
	assertions func(t *testing.T, err error)
}

func getDeleteTestCases() []deleteTestCase {
	return []deleteTestCase{
		{
			name: "delete existing user",
			assertions: func(t *testing.T, err error) {
				require.Error(t, err, "user should not be found after delete")
			},
		},
	}
}

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := user.NewRepo()
	store := user.NewStore()

	for _, tc := range getDeleteTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			created, err := repo.Create(ctx, tx, newTestUser(tc.name+"@test.com"))
			require.NoError(t, err, "seed user")

			err = repo.Delete(ctx, tx, []uint64{created.ID})
			require.NoError(t, err, "delete user")

			_, err = store.User(ctx, tx, user.Filter{IDs: []uint64{created.ID}})
			tc.assertions(t, err)
		})
	}
}
