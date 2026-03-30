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

// seedTranscriptionFull creates user → job → transcription and returns the transcription ID.
func seedTranscriptionFull(t *testing.T, mux *api.Mux) uint64 {
	t.Helper()

	doctorID := seedUser(t, mux, "doctor@test.com")
	jobID := seedJob(t, mux, doctorID)
	return seedTranscription(t, mux, jobID)
}

// ========== POST /transcriptions ==========

type testCasePostTranscription struct {
	name        string
	requestBody *api.ReqCreateTranscription
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostTranscription)
	assertions  func(t *testing.T, tc *testCasePostTranscription, resp []byte, respCode int)
}

func postTranscriptionTestCases() []testCasePostTranscription {
	return []testCasePostTranscription{
		{
			name: "success",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostTranscription) {
				doctorID := seedUser(t, mux, "doctor-post@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.requestBody = &api.ReqCreateTranscription{
					JobID:   jobID,
					Content: "Patient presented with symptoms of...",
					Version: 1,
				}
			},
			assertions: func(t *testing.T, tc *testCasePostTranscription, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.TranscriptionResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.JobID, result.JobID)
				assert.Equal(t, tc.requestBody.Content, result.Content)
				assert.Equal(t, tc.requestBody.Version, result.Version)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-missing-content",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostTranscription) {
				doctorID := seedUser(t, mux, "doctor-nocontent@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.requestBody = &api.ReqCreateTranscription{
					JobID:   jobID,
					Content: "",
					Version: 1,
				}
			},
			assertions: func(t *testing.T, tc *testCasePostTranscription, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-zero-version",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostTranscription) {
				doctorID := seedUser(t, mux, "doctor-zeroversion@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.requestBody = &api.ReqCreateTranscription{
					JobID:   jobID,
					Content: "Some content",
					Version: 0,
				}
			},
			assertions: func(t *testing.T, tc *testCasePostTranscription, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostTranscription, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestTranscription_Post(t *testing.T) {
	for _, tt := range postTranscriptionTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathTranscription, bodyReader)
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

// ========== GET /transcriptions/:id ==========

type testCaseGetTranscription struct {
	name             string
	transcriptionID  string
	setup            func(t *testing.T, mux *api.Mux, tc *testCaseGetTranscription)
	assertions       func(t *testing.T, tc *testCaseGetTranscription, resp []byte, respCode int)
}

func getTranscriptionTestCases() []testCaseGetTranscription {
	return []testCaseGetTranscription{
		{
			name: "success-returns-transcription",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetTranscription) {
				id := seedTranscriptionFull(t, mux)
				tc.transcriptionID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseGetTranscription, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.TranscriptionResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "Test transcription content", result.Content)
				assert.Equal(t, uint(1), result.Version)
				assert.NotZero(t, result.JobID)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetTranscription) {
				tc.transcriptionID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetTranscription, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetTranscription) {
				tc.transcriptionID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetTranscription, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestTranscription_Get(t *testing.T) {
	for _, tt := range getTranscriptionTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathTranscriptionID, ":id", tt.transcriptionID, 1)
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

// ========== GET /transcriptions (list) ==========

type testCaseListTranscriptions struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListTranscriptions)
	assertions func(t *testing.T, tc *testCaseListTranscriptions, resp []byte, respCode int)
}

func listTranscriptionsTestCases() []testCaseListTranscriptions {
	return []testCaseListTranscriptions{
		{
			name: "success-returns-transcriptions",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListTranscriptions) {
				doctorID := seedUser(t, mux, "doctor-list@test.com")
				jobID := seedJob(t, mux, doctorID)
				seedTranscription(t, mux, jobID)
				seedTranscription(t, mux, jobID)
			},
			assertions: func(t *testing.T, tc *testCaseListTranscriptions, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.TranscriptionResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListTranscriptions, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.TranscriptionResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestTranscription_List(t *testing.T) {
	for _, tt := range listTranscriptionsTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathTranscription, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /transcriptions/:id ==========

type testCasePatchTranscription struct {
	name            string
	transcriptionID string
	requestBody     *api.ReqUpdateTranscription
	rawBody         string
	setup           func(t *testing.T, mux *api.Mux, tc *testCasePatchTranscription)
	assertions      func(t *testing.T, mux *api.Mux, tc *testCasePatchTranscription, resp []byte, respCode int)
}

func patchTranscriptionTestCases() []testCasePatchTranscription {
	return []testCasePatchTranscription{
		{
			name: "success-update-content",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchTranscription) {
				id := seedTranscriptionFull(t, mux)
				tc.transcriptionID = fmt.Sprintf("%d", id)
			},
			requestBody: &api.ReqUpdateTranscription{
				Content: null.StringFrom("Updated content"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchTranscription, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathTranscriptionID, ":id", tc.transcriptionID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.TranscriptionResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "Updated content", result.Content)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchTranscription) {
				id := seedTranscriptionFull(t, mux)
				tc.transcriptionID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchTranscription, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestTranscription_Patch(t *testing.T) {
	for _, tt := range patchTranscriptionTestCases() {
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

			url := strings.Replace(api.PathTranscriptionID, ":id", tt.transcriptionID, 1)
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

// ========== DELETE /transcriptions/:id ==========

type testCaseDeleteTranscription struct {
	name            string
	transcriptionID string
	setup           func(t *testing.T, mux *api.Mux, tc *testCaseDeleteTranscription)
	assertions      func(t *testing.T, tc *testCaseDeleteTranscription, resp []byte, respCode int)
}

func deleteTranscriptionTestCases() []testCaseDeleteTranscription {
	return []testCaseDeleteTranscription{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteTranscription) {
				id := seedTranscriptionFull(t, mux)
				tc.transcriptionID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteTranscription, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteTranscription) {
				tc.transcriptionID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteTranscription, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestTranscription_Delete(t *testing.T) {
	for _, tt := range deleteTranscriptionTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathTranscriptionID, ":id", tt.transcriptionID, 1)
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
