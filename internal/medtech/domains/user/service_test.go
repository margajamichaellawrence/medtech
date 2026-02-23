package user_test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
	"github.com/lawrencemichaelmargaja/medtech/internal/testsuite"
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

func validCreateInput(email string) user.CreateInput {
	return user.CreateInput{
		Email:     email,
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		Role:      domainmodels.UserRoleDoctor,
	}
}

// --- Service Create ---

type serviceCreateTestCase struct {
	name       string
	input      user.CreateInput
	assertions func(t *testing.T, result *domainmodels.User, err error)
}

func getServiceCreateTestCases() []serviceCreateTestCase {
	return []serviceCreateTestCase{
		{
			name:  "empty email",
			input: func() user.CreateInput { i := validCreateInput(""); return i }(),
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.Error(t, err)
				require.Nil(t, result)
				require.ErrorContains(t, err, "email is required")
			},
		},
		{
			name:  "empty password",
			input: func() user.CreateInput { i := validCreateInput("test@test.com"); i.Password = ""; return i }(),
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.Error(t, err)
				require.Nil(t, result)
				require.ErrorContains(t, err, "password is required")
			},
		},
		{
			name:  "empty first name",
			input: func() user.CreateInput { i := validCreateInput("test@test.com"); i.FirstName = ""; return i }(),
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.Error(t, err)
				require.Nil(t, result)
				require.ErrorContains(t, err, "first name is required")
			},
		},
		{
			name:  "empty last name",
			input: func() user.CreateInput { i := validCreateInput("test@test.com"); i.LastName = ""; return i }(),
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.Error(t, err)
				require.Nil(t, result)
				require.ErrorContains(t, err, "last name is required")
			},
		},
		{
			name:  "invalid role",
			input: func() user.CreateInput { i := validCreateInput("test@test.com"); i.Role = "invalid"; return i }(),
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.Error(t, err)
				require.Nil(t, result)
				require.ErrorContains(t, err, "invalid role")
			},
		},
		{
			name:  "password is hashed",
			input: validCreateInput("valid@service-test.com"),
			assertions: func(t *testing.T, result *domainmodels.User, err error) {
				require.NoError(t, err)
				require.NotEqual(t, "password123", result.PasswordHash)
			},
		},
	}
}

func TestServiceCreate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := user.NewService(db)

	for _, tc := range getServiceCreateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			result, err := svc.Create(ctx, tc.input)
			tc.assertions(t, result, err)
		})
	}
}

// --- Service Create Duplicate Email ---

func TestServiceCreateDuplicateEmail(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := user.NewService(db)

	_, err := svc.Create(ctx, validCreateInput("duplicate@service-test.com"))
	require.NoError(t, err, "first create should succeed")

	_, err = svc.Create(ctx, validCreateInput("duplicate@service-test.com"))
	require.Error(t, err)
	require.ErrorContains(t, err, "email already in use")
}

// --- Service Get ---

func TestServiceGetEmptyFilter(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := user.NewService(db)

	result, err := svc.Get(ctx, user.Filter{})
	require.Error(t, err)
	require.Nil(t, result)
	require.ErrorContains(t, err, "at least one filter field is required")
}

// --- Service Update ---

type serviceUpdateTestCase struct {
	name       string
	input      func(id uint64) user.UpdateUser
	assertions func(t *testing.T, err error)
}

func getServiceUpdateTestCases() []serviceUpdateTestCase {
	return []serviceUpdateTestCase{
		{
			name:  "empty IDs",
			input: func(_ uint64) user.UpdateUser { return user.UpdateUser{} },
			assertions: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "at least one user ID is required")
			},
		},
		{
			name: "invalid role",
			input: func(id uint64) user.UpdateUser {
				return user.UpdateUser{IDs: []uint64{id}, Role: null.StringFrom("invalid")}
			},
			assertions: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "invalid role")
			},
		},
		{
			name: "invalid status",
			input: func(id uint64) user.UpdateUser {
				return user.UpdateUser{IDs: []uint64{id}, Status: null.StringFrom("invalid")}
			},
			assertions: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "invalid status")
			},
		},
	}
}

func TestServiceUpdate(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := user.NewService(db)

	created, err := svc.Create(ctx, validCreateInput("update@service-test.com"))
	require.NoError(t, err, "seed user")

	for _, tc := range getServiceUpdateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			err := svc.Update(ctx, tc.input(created.ID))
			tc.assertions(t, err)
		})
	}
}

// --- Service Delete ---

func TestServiceDeleteEmptyIDs(t *testing.T) {
	db := suite.UseDB(t)
	ctx := context.Background()
	svc := user.NewService(db)

	err := svc.Delete(ctx, []uint64{})
	require.Error(t, err)
	require.ErrorContains(t, err, "at least one user ID is required")
}
