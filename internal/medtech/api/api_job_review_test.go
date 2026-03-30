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

// seedJobReview creates the full dependency chain (doctor, reviewer, job,
// transcription, job review) and returns the review ID.
func seedJobReview(t *testing.T, mux *api.Mux) uint64 {
	t.Helper()

	doctorID := seedUser(t, mux, "doctor@test.com")
	reviewerID := seedUser(t, mux, "reviewer@test.com")
	jobID := seedJob(t, mux, doctorID)
	transcriptionID := seedTranscription(t, mux, jobID)

	body, err := json.Marshal(&api.ReqCreateJobReview{
		JobID:           jobID,
		ReviewerID:      reviewerID,
		TranscriptionID: transcriptionID,
		Status:          "approved",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, api.PathJobReview, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed job review failed: %s", respBytes)

	var result api.JobReviewResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}

// ========== POST /job-reviews ==========

type testCasePostJobReview struct {
	name        string
	requestBody *api.ReqCreateJobReview
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostJobReview)
	assertions  func(t *testing.T, tc *testCasePostJobReview, resp []byte, respCode int)
}

func postJobReviewTestCases() []testCasePostJobReview {
	return []testCasePostJobReview{
		{
			name: "success",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostJobReview) {
				doctorID := seedUser(t, mux, "doctor@test.com")
				reviewerID := seedUser(t, mux, "reviewer@test.com")
				jobID := seedJob(t, mux, doctorID)
				transcriptionID := seedTranscription(t, mux, jobID)
				tc.requestBody = &api.ReqCreateJobReview{
					JobID:           jobID,
					ReviewerID:      reviewerID,
					TranscriptionID: transcriptionID,
					Status:          "approved",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostJobReview, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.JobReviewResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.JobID, result.JobID)
				assert.Equal(t, tc.requestBody.ReviewerID, result.ReviewerID)
				assert.Equal(t, tc.requestBody.TranscriptionID, result.TranscriptionID)
				assert.Equal(t, "approved", result.Status)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-invalid-status",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostJobReview) {
				doctorID := seedUser(t, mux, "doctor@test.com")
				reviewerID := seedUser(t, mux, "reviewer@test.com")
				jobID := seedJob(t, mux, doctorID)
				transcriptionID := seedTranscription(t, mux, jobID)
				tc.requestBody = &api.ReqCreateJobReview{
					JobID:           jobID,
					ReviewerID:      reviewerID,
					TranscriptionID: transcriptionID,
					Status:          "invalid",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostJobReview, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostJobReview, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestJobReview_Post(t *testing.T) {
	for _, tt := range postJobReviewTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathJobReview, bodyReader)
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

// ========== GET /job-reviews/:id ==========

type testCaseGetJobReview struct {
	name       string
	reviewID   string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseGetJobReview)
	assertions func(t *testing.T, tc *testCaseGetJobReview, resp []byte, respCode int)
}

func getJobReviewTestCases() []testCaseGetJobReview {
	return []testCaseGetJobReview{
		{
			name: "success-returns-review",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetJobReview) {
				id := seedJobReview(t, mux)
				tc.reviewID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseGetJobReview, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.JobReviewResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "approved", result.Status)
				assert.NotZero(t, result.JobID)
				assert.NotZero(t, result.ReviewerID)
				assert.NotZero(t, result.TranscriptionID)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetJobReview) {
				tc.reviewID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetJobReview, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetJobReview) {
				tc.reviewID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetJobReview, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestJobReview_Get(t *testing.T) {
	for _, tt := range getJobReviewTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathJobReviewID, ":id", tt.reviewID, 1)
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

// ========== GET /job-reviews (list) ==========

type testCaseListJobReviews struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListJobReviews)
	assertions func(t *testing.T, tc *testCaseListJobReviews, resp []byte, respCode int)
}

func listJobReviewsTestCases() []testCaseListJobReviews {
	return []testCaseListJobReviews{
		{
			name: "success-returns-reviews",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListJobReviews) {
				seedJobReview(t, mux)
			},
			assertions: func(t *testing.T, tc *testCaseListJobReviews, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.JobReviewResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 1)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListJobReviews, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.JobReviewResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestJobReview_List(t *testing.T) {
	for _, tt := range listJobReviewsTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathJobReview, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /job-reviews/:id ==========

type testCasePatchJobReview struct {
	name        string
	reviewID    string
	requestBody *api.ReqUpdateJobReview
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePatchJobReview)
	assertions  func(t *testing.T, mux *api.Mux, tc *testCasePatchJobReview, resp []byte, respCode int)
}

func patchJobReviewTestCases() []testCasePatchJobReview {
	return []testCasePatchJobReview{
		{
			name: "success-update-status",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchJobReview) {
				id := seedJobReview(t, mux)
				tc.reviewID = fmt.Sprintf("%d", id)
			},
			requestBody: &api.ReqUpdateJobReview{
				Status: null.StringFrom("revision_requested"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchJobReview, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathJobReviewID, ":id", tc.reviewID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.JobReviewResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "revision_requested", result.Status)
			},
		},
		{
			name: "error-invalid-status",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchJobReview) {
				id := seedJobReview(t, mux)
				tc.reviewID = fmt.Sprintf("%d", id)
			},
			requestBody: &api.ReqUpdateJobReview{
				Status: null.StringFrom("invalid"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchJobReview, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
	}
}

func TestJobReview_Patch(t *testing.T) {
	for _, tt := range patchJobReviewTestCases() {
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

			url := strings.Replace(api.PathJobReviewID, ":id", tt.reviewID, 1)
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

// ========== DELETE /job-reviews/:id ==========

type testCaseDeleteJobReview struct {
	name       string
	reviewID   string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseDeleteJobReview)
	assertions func(t *testing.T, tc *testCaseDeleteJobReview, resp []byte, respCode int)
}

func deleteJobReviewTestCases() []testCaseDeleteJobReview {
	return []testCaseDeleteJobReview{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteJobReview) {
				id := seedJobReview(t, mux)
				tc.reviewID = fmt.Sprintf("%d", id)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteJobReview, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteJobReview) {
				tc.reviewID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteJobReview, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestJobReview_Delete(t *testing.T) {
	for _, tt := range deleteJobReviewTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathJobReviewID, ":id", tt.reviewID, 1)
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
