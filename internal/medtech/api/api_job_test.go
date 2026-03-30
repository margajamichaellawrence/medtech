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

// ========== POST /jobs ==========

type testCasePostJob struct {
	name        string
	requestBody *api.ReqCreateJob
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostJob)
	assertions  func(t *testing.T, tc *testCasePostJob, resp []byte, respCode int)
}

func postJobTestCases() []testCasePostJob {
	return []testCasePostJob{
		{
			name: "success",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostJob) {
				doctorID := seedUser(t, mux, "doctor@test.com")
				tc.requestBody = &api.ReqCreateJob{
					DoctorID: doctorID,
					Title:    "Test Job",
					Priority: "normal",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.JobResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.DoctorID, result.DoctorID)
				assert.Equal(t, tc.requestBody.Title, result.Title)
				assert.Equal(t, tc.requestBody.Priority, result.Priority)
				assert.Equal(t, "pending", result.Status)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-missing-title",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostJob) {
				doctorID := seedUser(t, mux, "doctor-notitle@test.com")
				tc.requestBody = &api.ReqCreateJob{
					DoctorID: doctorID,
					Title:    "",
					Priority: "normal",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-priority",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostJob) {
				doctorID := seedUser(t, mux, "doctor-badprio@test.com")
				tc.requestBody = &api.ReqCreateJob{
					DoctorID: doctorID,
					Title:    "Test Job",
					Priority: "invalid",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)

				var errResp map[string]string
				err := json.Unmarshal(resp, &errResp)
				require.NoError(t, err)
				assert.Contains(t, errResp["error"], "invalid priority")
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostJob, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestJob_Post(t *testing.T) {
	for _, tt := range postJobTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathJob, bodyReader)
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

// ========== GET /jobs/:id ==========

type testCaseGetJob struct {
	name       string
	jobID      string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseGetJob)
	assertions func(t *testing.T, tc *testCaseGetJob, resp []byte, respCode int)
}

func getJobTestCases() []testCaseGetJob {
	return []testCaseGetJob{
		{
			name: "success-returns-job",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetJob) {
				doctorID := seedUser(t, mux, "doctor-get@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.jobID = fmt.Sprintf("%d", jobID)
			},
			assertions: func(t *testing.T, tc *testCaseGetJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.JobResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "Test Job", result.Title)
				assert.Equal(t, "normal", result.Priority)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetJob) {
				tc.jobID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetJob) {
				tc.jobID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetJob, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestJob_Get(t *testing.T) {
	for _, tt := range getJobTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathJobID, ":id", tt.jobID, 1)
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

// ========== GET /jobs (list) ==========

type testCaseListJobs struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListJobs)
	assertions func(t *testing.T, tc *testCaseListJobs, resp []byte, respCode int)
}

func listJobsTestCases() []testCaseListJobs {
	return []testCaseListJobs{
		{
			name: "success-returns-jobs",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListJobs) {
				doctorID := seedUser(t, mux, "doctor-list@test.com")
				seedJob(t, mux, doctorID)
				seedJob(t, mux, doctorID)
			},
			assertions: func(t *testing.T, tc *testCaseListJobs, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.JobResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListJobs, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.JobResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestJob_List(t *testing.T) {
	for _, tt := range listJobsTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathJob, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /jobs/:id ==========

type testCasePatchJob struct {
	name        string
	jobID       string
	requestBody *api.ReqUpdateJob
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePatchJob)
	assertions  func(t *testing.T, mux *api.Mux, tc *testCasePatchJob, resp []byte, respCode int)
}

func patchJobTestCases() []testCasePatchJob {
	return []testCasePatchJob{
		{
			name: "success-update-title",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchJob) {
				doctorID := seedUser(t, mux, "doctor-patch@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.jobID = fmt.Sprintf("%d", jobID)
			},
			requestBody: &api.ReqUpdateJob{
				Title: null.StringFrom("Updated Title"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathJobID, ":id", tc.jobID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.JobResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "Updated Title", result.Title)
			},
		},
		{
			name: "error-invalid-status",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchJob) {
				doctorID := seedUser(t, mux, "doctor-patchstatus@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.jobID = fmt.Sprintf("%d", jobID)
			},
			requestBody: &api.ReqUpdateJob{
				Status: null.StringFrom("invalid"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
	}
}

func TestJob_Patch(t *testing.T) {
	for _, tt := range patchJobTestCases() {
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

			url := strings.Replace(api.PathJobID, ":id", tt.jobID, 1)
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

// ========== DELETE /jobs/:id ==========

type testCaseDeleteJob struct {
	name       string
	jobID      string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseDeleteJob)
	assertions func(t *testing.T, tc *testCaseDeleteJob, resp []byte, respCode int)
}

func deleteJobTestCases() []testCaseDeleteJob {
	return []testCaseDeleteJob{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteJob) {
				doctorID := seedUser(t, mux, "doctor-delete@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.jobID = fmt.Sprintf("%d", jobID)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteJob, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteJob) {
				tc.jobID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteJob, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestJob_Delete(t *testing.T) {
	for _, tt := range deleteJobTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathJobID, ":id", tt.jobID, 1)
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
