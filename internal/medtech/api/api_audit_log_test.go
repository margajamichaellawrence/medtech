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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/api"
)

// --- Seed helper ---

func seedAuditLog(t *testing.T, mux *api.Mux) uint64 {
	t.Helper()

	body, err := json.Marshal(&api.ReqCreateAuditLog{
		Action:       "user.created",
		ResourceType: "user",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, api.PathAuditLog, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed audit log failed: %s", respBytes)

	var result api.AuditLogResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}

// ========== POST /audit-logs ==========

type testCasePostAuditLog struct {
	name        string
	requestBody *api.ReqCreateAuditLog
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostAuditLog)
	assertions  func(t *testing.T, tc *testCasePostAuditLog, resp []byte, respCode int)
}

func postAuditLogTestCases() []testCasePostAuditLog {
	return []testCasePostAuditLog{
		{
			name: "success",
			requestBody: &api.ReqCreateAuditLog{
				Action:       "user.created",
				ResourceType: "user",
			},
			assertions: func(t *testing.T, tc *testCasePostAuditLog, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.AuditLogResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.Action, result.Action)
				assert.Equal(t, tc.requestBody.ResourceType, result.ResourceType)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-missing-action",
			requestBody: &api.ReqCreateAuditLog{
				Action:       "",
				ResourceType: "user",
			},
			assertions: func(t *testing.T, tc *testCasePostAuditLog, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-missing-resource-type",
			requestBody: &api.ReqCreateAuditLog{
				Action:       "user.created",
				ResourceType: "",
			},
			assertions: func(t *testing.T, tc *testCasePostAuditLog, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostAuditLog, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestAuditLog_Post(t *testing.T) {
	for _, tt := range postAuditLogTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathAuditLog, bodyReader)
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

// ========== GET /audit-logs/:id ==========

type testCaseGetAuditLog struct {
	name       string
	auditLogID string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseGetAuditLog)
	assertions func(t *testing.T, tc *testCaseGetAuditLog, resp []byte, respCode int)
}

func getAuditLogTestCases() []testCaseGetAuditLog {
	return []testCaseGetAuditLog{
		{
			name: "success-returns-audit-log",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetAuditLog) {
				id := seedAuditLog(t, mux)
				tc.auditLogID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseGetAuditLog, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.AuditLogResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "user.created", result.Action)
				assert.Equal(t, "user", result.ResourceType)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetAuditLog) {
				tc.auditLogID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetAuditLog, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetAuditLog) {
				tc.auditLogID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetAuditLog, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestAuditLog_Get(t *testing.T) {
	for _, tt := range getAuditLogTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathAuditLogID, ":id", tt.auditLogID, 1)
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

// ========== GET /audit-logs (list) ==========

type testCaseListAuditLogs struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListAuditLogs)
	assertions func(t *testing.T, tc *testCaseListAuditLogs, resp []byte, respCode int)
}

func listAuditLogsTestCases() []testCaseListAuditLogs {
	return []testCaseListAuditLogs{
		{
			name: "success-returns-audit-logs",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListAuditLogs) {
				seedAuditLog(t, mux)
				seedAuditLog(t, mux)
			},
			assertions: func(t *testing.T, tc *testCaseListAuditLogs, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.AuditLogResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListAuditLogs, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.AuditLogResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestAuditLog_List(t *testing.T) {
	for _, tt := range listAuditLogsTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathAuditLog, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}
