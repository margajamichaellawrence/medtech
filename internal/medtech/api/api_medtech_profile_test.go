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

// ========== helpers ==========

func seedMedtechProfile(t *testing.T, mux *api.Mux, email string) (userID uint64, profileID uint64) {
	t.Helper()

	userID = seedMedtechUser(t, mux, email)

	body, err := json.Marshal(&api.ReqCreateMedtechProfile{
		UserID:        userID,
		RatePerMinute: 1.50,
		Specialties:   []string{"transcription"},
		Availability:  "available",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, api.PathMedtechProfile, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed medtech profile failed: %s", respBytes)

	var result api.MedtechProfileResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return userID, result.ID
}

// ========== POST /medtech-profiles ==========

type testCasePostMedtechProfile struct {
	name        string
	requestBody *api.ReqCreateMedtechProfile
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostMedtechProfile)
	assertions  func(t *testing.T, tc *testCasePostMedtechProfile, resp []byte, respCode int)
}

func postMedtechProfileTestCases() []testCasePostMedtechProfile {
	return []testCasePostMedtechProfile{
		{
			name: "success",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostMedtechProfile) {
				userID := seedMedtechUser(t, mux, "mp-create@test.com")
				tc.requestBody = &api.ReqCreateMedtechProfile{
					UserID:        userID,
					RatePerMinute: 1.50,
					Specialties:   []string{"transcription"},
					Availability:  "available",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.MedtechProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.UserID, result.UserID)
				assert.Equal(t, tc.requestBody.RatePerMinute, result.RatePerMinute)
				assert.Equal(t, tc.requestBody.Specialties, result.Specialties)
				assert.Equal(t, tc.requestBody.Availability, result.Availability)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-missing-user-id",
			requestBody: &api.ReqCreateMedtechProfile{
				UserID:        0,
				RatePerMinute: 1.50,
				Specialties:   []string{"transcription"},
				Availability:  "available",
			},
			assertions: func(t *testing.T, tc *testCasePostMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-availability",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostMedtechProfile) {
				userID := seedMedtechUser(t, mux, "mp-badavail@test.com")
				tc.requestBody = &api.ReqCreateMedtechProfile{
					UserID:        userID,
					RatePerMinute: 1.50,
					Specialties:   []string{"transcription"},
					Availability:  "invalid",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)

				var errResp map[string]string
				err := json.Unmarshal(resp, &errResp)
				require.NoError(t, err)
				assert.Contains(t, errResp["error"], "invalid availability")
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostMedtechProfile, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestMedtechProfile_Post(t *testing.T) {
	for _, tt := range postMedtechProfileTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathMedtechProfile, bodyReader)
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

// ========== GET /medtech-profiles/:id ==========

type testCaseGetMedtechProfile struct {
	name      string
	profileID string
	setup     func(t *testing.T, mux *api.Mux, tc *testCaseGetMedtechProfile)
	assertions func(t *testing.T, tc *testCaseGetMedtechProfile, resp []byte, respCode int)
}

func getMedtechProfileTestCases() []testCaseGetMedtechProfile {
	return []testCaseGetMedtechProfile{
		{
			name: "success-returns-profile",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetMedtechProfile) {
				_, profileID := seedMedtechProfile(t, mux, "mp-get@test.com")
				tc.profileID = fmt.Sprintf("%d", profileID)
			},
			assertions: func(t *testing.T, tc *testCaseGetMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.MedtechProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, 1.50, result.RatePerMinute)
				assert.Equal(t, []string{"transcription"}, result.Specialties)
				assert.Equal(t, "available", result.Availability)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetMedtechProfile) {
				tc.profileID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetMedtechProfile) {
				tc.profileID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetMedtechProfile, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestMedtechProfile_Get(t *testing.T) {
	for _, tt := range getMedtechProfileTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathMedtechProfileID, ":id", tt.profileID, 1)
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

// ========== GET /medtech-profiles (list) ==========

type testCaseListMedtechProfiles struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListMedtechProfiles)
	assertions func(t *testing.T, tc *testCaseListMedtechProfiles, resp []byte, respCode int)
}

func listMedtechProfilesTestCases() []testCaseListMedtechProfiles {
	return []testCaseListMedtechProfiles{
		{
			name: "success-returns-profiles",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListMedtechProfiles) {
				seedMedtechProfile(t, mux, "mp-list1@test.com")
				seedMedtechProfile(t, mux, "mp-list2@test.com")
			},
			assertions: func(t *testing.T, tc *testCaseListMedtechProfiles, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.MedtechProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListMedtechProfiles, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.MedtechProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestMedtechProfile_List(t *testing.T) {
	for _, tt := range listMedtechProfilesTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathMedtechProfile, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /medtech-profiles/:id ==========

type testCasePatchMedtechProfile struct {
	name        string
	profileID   string
	requestBody *api.ReqUpdateMedtechProfile
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePatchMedtechProfile)
	assertions  func(t *testing.T, mux *api.Mux, tc *testCasePatchMedtechProfile, resp []byte, respCode int)
}

func patchMedtechProfileTestCases() []testCasePatchMedtechProfile {
	return []testCasePatchMedtechProfile{
		{
			name: "success-update-availability",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchMedtechProfile) {
				_, profileID := seedMedtechProfile(t, mux, "mp-patch@test.com")
				tc.profileID = fmt.Sprintf("%d", profileID)
			},
			requestBody: &api.ReqUpdateMedtechProfile{
				Availability: null.StringFrom("busy"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathMedtechProfileID, ":id", tc.profileID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.MedtechProfileResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "busy", result.Availability)
			},
		},
		{
			name: "error-invalid-availability",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchMedtechProfile) {
				_, profileID := seedMedtechProfile(t, mux, "mp-patch-bad@test.com")
				tc.profileID = fmt.Sprintf("%d", profileID)
			},
			requestBody: &api.ReqUpdateMedtechProfile{
				Availability: null.StringFrom("invalid"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
	}
}

func TestMedtechProfile_Patch(t *testing.T) {
	for _, tt := range patchMedtechProfileTestCases() {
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

			url := strings.Replace(api.PathMedtechProfileID, ":id", tt.profileID, 1)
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

// ========== DELETE /medtech-profiles/:id ==========

type testCaseDeleteMedtechProfile struct {
	name      string
	profileID string
	setup     func(t *testing.T, mux *api.Mux, tc *testCaseDeleteMedtechProfile)
	assertions func(t *testing.T, tc *testCaseDeleteMedtechProfile, resp []byte, respCode int)
}

func deleteMedtechProfileTestCases() []testCaseDeleteMedtechProfile {
	return []testCaseDeleteMedtechProfile{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteMedtechProfile) {
				_, profileID := seedMedtechProfile(t, mux, "mp-delete@test.com")
				tc.profileID = fmt.Sprintf("%d", profileID)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteMedtechProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteMedtechProfile) {
				tc.profileID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteMedtechProfile, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestMedtechProfile_Delete(t *testing.T) {
	for _, tt := range deleteMedtechProfileTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathMedtechProfileID, ":id", tt.profileID, 1)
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
