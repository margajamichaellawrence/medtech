package organization_test

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/organization"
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

func setupTx(t *testing.T) (context.Context, *sql.Tx) {
	t.Helper()
	db := suite.UseDB(t)
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err, "begin tx")
	t.Cleanup(func() { tx.Rollback() })
	return ctx, tx
}

func newTestOrg(name string) organization.CreateOrganization {
	return organization.CreateOrganization{
		Name:    name,
		Address: null.StringFrom("123 Main St"),
		Phone:   null.StringFrom("555-0100"),
	}
}

// --- Repo Create ---

type createTestCase struct {
	name       string
	input      organization.CreateOrganization
	assertions func(t *testing.T, result *domainmodels.Organization, err error)
}

func getCreateTestCases() []createTestCase {
	return []createTestCase{
		{
			name: "create org with all fields",
			input: organization.CreateOrganization{
				Name:    "Test Hospital",
				Address: null.StringFrom("456 Oak Ave"),
				Phone:   null.StringFrom("555-0200"),
			},
			assertions: func(t *testing.T, result *domainmodels.Organization, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.Equal(t, "Test Hospital", result.Name)
				require.True(t, result.Address.Valid)
				require.Equal(t, "456 Oak Ave", result.Address.String)
				require.True(t, result.Phone.Valid)
				require.Equal(t, "555-0200", result.Phone.String)
			},
		},
		{
			name: "create org without optional fields",
			input: organization.CreateOrganization{
				Name: "Minimal Clinic",
			},
			assertions: func(t *testing.T, result *domainmodels.Organization, err error) {
				require.NoError(t, err)
				require.NotZero(t, result.ID)
				require.Equal(t, "Minimal Clinic", result.Name)
				require.False(t, result.Address.Valid)
				require.False(t, result.Phone.Valid)
			},
		},
	}
}

func TestRepoCreate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := organization.NewRepo()

	for _, tc := range getCreateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			result, err := repo.Create(ctx, tx, tc.input)
			tc.assertions(t, result, err)
		})
	}
}

// --- Store Organizations ---

type storeOrgsTestCase struct {
	name       string
	filter     organization.Filter
	assertions func(t *testing.T, results []*domainmodels.Organization, err error)
}

func getStoreOrgsTestCases() []storeOrgsTestCase {
	return []storeOrgsTestCase{
		{
			name:   "no filter returns all",
			filter: organization.Filter{},
			assertions: func(t *testing.T, results []*domainmodels.Organization, err error) {
				require.NoError(t, err)
				require.GreaterOrEqual(t, len(results), 2)
			},
		},
		{
			name:   "filter by name",
			filter: organization.Filter{Name: null.StringFrom("org-filter-test-1")},
			assertions: func(t *testing.T, results []*domainmodels.Organization, err error) {
				require.NoError(t, err)
				require.Len(t, results, 1)
				require.Equal(t, "org-filter-test-1", results[0].Name)
			},
		},
	}
}

func TestStoreOrganizations(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := organization.NewRepo()
	store := organization.NewStore()

	_, err := repo.Create(ctx, tx, newTestOrg("org-filter-test-1"))
	require.NoError(t, err, "seed org 1")
	_, err = repo.Create(ctx, tx, newTestOrg("org-filter-test-2"))
	require.NoError(t, err, "seed org 2")

	for _, tc := range getStoreOrgsTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			results, err := store.Organizations(ctx, tx, tc.filter)
			tc.assertions(t, results, err)
		})
	}
}

// --- Store Organization ---

type storeOrgTestCase struct {
	name       string
	filter     func(createdID uint64) organization.Filter
	assertions func(t *testing.T, result *domainmodels.Organization, createdID uint64, err error)
}

func getStoreOrgTestCases() []storeOrgTestCase {
	return []storeOrgTestCase{
		{
			name:   "find by ID",
			filter: func(id uint64) organization.Filter { return organization.Filter{IDs: []uint64{id}} },
			assertions: func(t *testing.T, result *domainmodels.Organization, createdID uint64, err error) {
				require.NoError(t, err)
				require.Equal(t, createdID, result.ID)
			},
		},
		{
			name:   "not found",
			filter: func(_ uint64) organization.Filter { return organization.Filter{IDs: []uint64{999999}} },
			assertions: func(t *testing.T, result *domainmodels.Organization, _ uint64, err error) {
				require.Error(t, err)
				require.Nil(t, result)
			},
		},
	}
}

func TestStoreOrganization(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := organization.NewRepo()
	store := organization.NewStore()

	created, err := repo.Create(ctx, tx, newTestOrg("single-org-test"))
	require.NoError(t, err, "seed org")

	for _, tc := range getStoreOrgTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			result, err := store.Organization(ctx, tx, tc.filter(created.ID))
			tc.assertions(t, result, created.ID, err)
		})
	}
}

// --- Repo Update ---

type updateTestCase struct {
	name       string
	input      func(id uint64) organization.UpdateOrganization
	assertions func(t *testing.T, found *domainmodels.Organization)
}

func getUpdateTestCases() []updateTestCase {
	return []updateTestCase{
		{
			name: "update name and address",
			input: func(id uint64) organization.UpdateOrganization {
				return organization.UpdateOrganization{
					IDs:     []uint64{id},
					Name:    null.StringFrom("Updated Hospital"),
					Address: null.StringFrom("789 New St"),
				}
			},
			assertions: func(t *testing.T, found *domainmodels.Organization) {
				require.Equal(t, "Updated Hospital", found.Name)
				require.Equal(t, "789 New St", found.Address.String)
			},
		},
		{
			name: "update phone only",
			input: func(id uint64) organization.UpdateOrganization {
				return organization.UpdateOrganization{
					IDs:   []uint64{id},
					Phone: null.StringFrom("555-9999"),
				}
			},
			assertions: func(t *testing.T, found *domainmodels.Organization) {
				require.Equal(t, "555-9999", found.Phone.String)
			},
		},
	}
}

func TestRepoUpdate(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := organization.NewRepo()
	store := organization.NewStore()

	for _, tc := range getUpdateTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			created, err := repo.Create(ctx, tx, newTestOrg(tc.name))
			require.NoError(t, err, "seed org")

			err = repo.Update(ctx, tx, tc.input(created.ID))
			require.NoError(t, err, "update org")

			found, err := store.Organization(ctx, tx, organization.Filter{IDs: []uint64{created.ID}})
			require.NoError(t, err, "fetch updated org")

			tc.assertions(t, found)
		})
	}
}

// --- Repo Delete ---

func TestRepoDelete(t *testing.T) {
	ctx, tx := setupTx(t)
	repo := organization.NewRepo()
	store := organization.NewStore()

	created, err := repo.Create(ctx, tx, newTestOrg("delete-org-test"))
	require.NoError(t, err, "seed org")

	err = repo.Delete(ctx, tx, []uint64{created.ID})
	require.NoError(t, err, "delete org")

	_, err = store.Organization(ctx, tx, organization.Filter{IDs: []uint64{created.ID}})
	require.Error(t, err, "org should not be found after delete")
}
