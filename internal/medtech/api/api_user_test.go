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

// ========== POST /users ==========

type testCasePostUser struct {
	name        string
	requestBody *api.ReqCreateUser
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostUser)
	assertions  func(t *testing.T, tc *testCasePostUser, resp []byte, respCode int)
}

func postUserTestCases() []testCasePostUser {
	return []testCasePostUser{
		{
			name: "success",
			requestBody: &api.ReqCreateUser{
				Email:     "create@test.com",
				Password:  "password123",
				FirstName: "John",
				LastName:  "Doe",
				Role:      "doctor",
			},
			assertions: func(t *testing.T, tc *testCasePostUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.UserResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.Email, result.Email)
				assert.Equal(t, tc.requestBody.FirstName, result.FirstName)
				assert.Equal(t, tc.requestBody.LastName, result.LastName)
				assert.Equal(t, tc.requestBody.Role, result.Role)
				assert.Equal(t, "active", result.Status)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-duplicate-email",
			requestBody: &api.ReqCreateUser{
				Email:     "dup@test.com",
				Password:  "password123",
				FirstName: "Jane",
				LastName:  "Doe",
				Role:      "doctor",
			},
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostUser) {
				seedUser(t, mux, "dup@test.com")
			},
			assertions: func(t *testing.T, tc *testCasePostUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)

				var errResp map[string]string
				err := json.Unmarshal(resp, &errResp)
				require.NoError(t, err)
				assert.Contains(t, errResp["error"], "email already in use")
			},
		},
		{
			name: "error-missing-required-fields",
			requestBody: &api.ReqCreateUser{
				Email:     "",
				Password:  "password123",
				FirstName: "John",
				LastName:  "Doe",
				Role:      "doctor",
			},
			assertions: func(t *testing.T, tc *testCasePostUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-role",
			requestBody: &api.ReqCreateUser{
				Email:     "role@test.com",
				Password:  "password123",
				FirstName: "John",
				LastName:  "Doe",
				Role:      "invalid",
			},
			assertions: func(t *testing.T, tc *testCasePostUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)

				var errResp map[string]string
				err := json.Unmarshal(resp, &errResp)
				require.NoError(t, err)
				assert.Contains(t, errResp["error"], "invalid role")
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostUser, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestUser_Post(t *testing.T) {
	for _, tt := range postUserTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathUser, bodyReader)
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

// ========== GET /users/:id ==========

type testCaseGetUser struct {
	name       string
	userID     string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseGetUser)
	assertions func(t *testing.T, tc *testCaseGetUser, resp []byte, respCode int)
}

func getUserTestCases() []testCaseGetUser {
	return []testCaseGetUser{
		{
			name: "success-returns-user",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetUser) {
				id := seedUser(t, mux, "get@test.com")
				tc.userID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseGetUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.UserResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "get@test.com", result.Email)
				assert.Equal(t, "John", result.FirstName)
				assert.Equal(t, "doctor", result.Role)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetUser) {
				tc.userID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetUser) {
				tc.userID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetUser, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestUser_Get(t *testing.T) {
	for _, tt := range getUserTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathUserID, ":id", tt.userID, 1)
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

// ========== GET /users (list) ==========

type testCaseListUsers struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListUsers)
	assertions func(t *testing.T, tc *testCaseListUsers, resp []byte, respCode int)
}

func listUsersTestCases() []testCaseListUsers {
	return []testCaseListUsers{
		{
			name: "success-returns-users",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListUsers) {
				seedUser(t, mux, "list1@test.com")
				seedUser(t, mux, "list2@test.com")
			},
			assertions: func(t *testing.T, tc *testCaseListUsers, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.UserResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListUsers, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.UserResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestUser_List(t *testing.T) {
	for _, tt := range listUsersTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathUser, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /users/:id ==========

type testCasePatchUser struct {
	name        string
	userID      string
	requestBody *api.ReqUpdateUser
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePatchUser)
	assertions  func(t *testing.T, mux *api.Mux, tc *testCasePatchUser, resp []byte, respCode int)
}

func patchUserTestCases() []testCasePatchUser {
	return []testCasePatchUser{
		{
			name: "success-update-first-name",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchUser) {
				id := seedUser(t, mux, "patch@test.com")
				tc.userID = fmt.Sprintf("%d", id)
			},
			requestBody: &api.ReqUpdateUser{
				FirstName: null.StringFrom("Updated"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathUserID, ":id", tc.userID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.UserResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "Updated", result.FirstName)
			},
		},
		{
			name: "error-invalid-role",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchUser) {
				id := seedUser(t, mux, "patch-role@test.com")
				tc.userID = fmt.Sprintf("%d", id)
			},
			requestBody: &api.ReqUpdateUser{
				Role: null.StringFrom("invalid"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchUser) {
				id := seedUser(t, mux, "patch-json@test.com")
				tc.userID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchUser, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestUser_Patch(t *testing.T) {
	for _, tt := range patchUserTestCases() {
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

			url := strings.Replace(api.PathUserID, ":id", tt.userID, 1)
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

// ========== DELETE /users/:id ==========

type testCaseDeleteUser struct {
	name       string
	userID     string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseDeleteUser)
	assertions func(t *testing.T, tc *testCaseDeleteUser, resp []byte, respCode int)
}

func deleteUserTestCases() []testCaseDeleteUser {
	return []testCaseDeleteUser{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteUser) {
				id := seedUser(t, mux, "delete@test.com")
				tc.userID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteUser) {
				tc.userID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteUser, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteUser) {
				tc.userID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteUser, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestUser_Delete(t *testing.T) {
	for _, tt := range deleteUserTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathUserID, ":id", tt.userID, 1)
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
