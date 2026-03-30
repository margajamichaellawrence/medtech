package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/api"
)

// ========== POST /organizations ==========

type testCasePostOrganization struct {
	name        string
	requestBody *api.ReqCreateOrganization
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostOrganization)
	assertions  func(t *testing.T, tc *testCasePostOrganization, resp []byte, respCode int)
}

func postOrganizationTestCases() []testCasePostOrganization {
	return []testCasePostOrganization{
		{
			name: "success",
			requestBody: &api.ReqCreateOrganization{
				Name:    "Test Organization",
				Address: null.StringFrom("123 Main St"),
				Phone:   null.StringFrom("555-1234"),
			},
			assertions: func(t *testing.T, tc *testCasePostOrganization, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.OrganizationResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.Name, result.Name)
				assert.Equal(t, tc.requestBody.Address.String, result.Address)
				assert.Equal(t, tc.requestBody.Phone.String, result.Phone)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-missing-name",
			requestBody: &api.ReqCreateOrganization{
				Name: "",
			},
			assertions: func(t *testing.T, tc *testCasePostOrganization, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)

				var errResp map[string]string
				err := json.Unmarshal(resp, &errResp)
				require.NoError(t, err)
				assert.Contains(t, errResp["error"], "name is required")
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostOrganization, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestOrganization_Post(t *testing.T) {
	for _, tt := range postOrganizationTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			var bodyReader io.Reader
			if tt.rawBody != "" {
				bodyReader = bytes.NewBufferString(tt.rawBody)
			} else if tt.requestBody != nil {
				bodyBytes, err := json.Marshal(tt.requestBody)
				require.NoError(t, err)
				bodyReader = bytes.NewBuffer(bodyBytes)
			}

			req := httptest.NewRequest(http.MethodPost, api.PathOrganization, bodyReader)
			req.Header.Set("Content-Type", "application/json")
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== GET /organizations/:id ==========

type testCaseGetOrganization struct {
	name           string
	organizationID string
	setup          func(t *testing.T, mux *api.Mux, tc *testCaseGetOrganization)
	assertions     func(t *testing.T, tc *testCaseGetOrganization, resp []byte, respCode int)
}

func getOrganizationTestCases() []testCaseGetOrganization {
	return []testCaseGetOrganization{
		{
			name: "success-returns-org",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetOrganization) {
				id := seedOrganization(t, mux, "Get Org")
				tc.organizationID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseGetOrganization, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.OrganizationResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "Get Org", result.Name)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetOrganization) {
				tc.organizationID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetOrganization, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetOrganization) {
				tc.organizationID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetOrganization, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestOrganization_Get(t *testing.T) {
	for _, tt := range getOrganizationTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathOrganizationID, ":id", tt.organizationID, 1)
			req := httptest.NewRequest(http.MethodGet, url, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== GET /organizations (list) ==========

type testCaseListOrganizations struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListOrganizations)
	assertions func(t *testing.T, tc *testCaseListOrganizations, resp []byte, respCode int)
}

func listOrganizationsTestCases() []testCaseListOrganizations {
	return []testCaseListOrganizations{
		{
			name: "success-returns-orgs",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListOrganizations) {
				seedOrganization(t, mux, "List Org 1")
				seedOrganization(t, mux, "List Org 2")
			},
			assertions: func(t *testing.T, tc *testCaseListOrganizations, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.OrganizationResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListOrganizations, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.OrganizationResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestOrganization_List(t *testing.T) {
	for _, tt := range listOrganizationsTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathOrganization, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /organizations/:id ==========

type testCasePatchOrganization struct {
	name           string
	organizationID string
	requestBody    *api.ReqUpdateOrganization
	rawBody        string
	setup          func(t *testing.T, mux *api.Mux, tc *testCasePatchOrganization)
	assertions     func(t *testing.T, mux *api.Mux, tc *testCasePatchOrganization, resp []byte, respCode int)
}

func patchOrganizationTestCases() []testCasePatchOrganization {
	return []testCasePatchOrganization{
		{
			name: "success-update-name",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchOrganization) {
				id := seedOrganization(t, mux, "Patch Org")
				tc.organizationID = fmt.Sprintf("%d", id)
			},
			requestBody: &api.ReqUpdateOrganization{
				Name: null.StringFrom("Updated Org"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchOrganization, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathOrganizationID, ":id", tc.organizationID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.OrganizationResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "Updated Org", result.Name)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchOrganization) {
				id := seedOrganization(t, mux, "Patch JSON Org")
				tc.organizationID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchOrganization, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestOrganization_Patch(t *testing.T) {
	for _, tt := range patchOrganizationTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			var bodyReader io.Reader
			if tt.rawBody != "" {
				bodyReader = bytes.NewBufferString(tt.rawBody)
			} else if tt.requestBody != nil {
				bodyBytes, err := json.Marshal(tt.requestBody)
				require.NoError(t, err)
				bodyReader = bytes.NewBuffer(bodyBytes)
			}

			url := strings.Replace(api.PathOrganizationID, ":id", tt.organizationID, 1)
			req := httptest.NewRequest(http.MethodPatch, url, bodyReader)
			req.Header.Set("Content-Type", "application/json")
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, mux, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== DELETE /organizations/:id ==========

type testCaseDeleteOrganization struct {
	name           string
	organizationID string
	setup          func(t *testing.T, mux *api.Mux, tc *testCaseDeleteOrganization)
	assertions     func(t *testing.T, tc *testCaseDeleteOrganization, resp []byte, respCode int)
}

func deleteOrganizationTestCases() []testCaseDeleteOrganization {
	return []testCaseDeleteOrganization{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteOrganization) {
				id := seedOrganization(t, mux, "Delete Org")
				tc.organizationID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteOrganization, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteOrganization) {
				tc.organizationID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteOrganization, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteOrganization) {
				tc.organizationID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteOrganization, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestOrganization_Delete(t *testing.T) {
	for _, tt := range deleteOrganizationTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathOrganizationID, ":id", tt.organizationID, 1)
			req := httptest.NewRequest(http.MethodDelete, url, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}
