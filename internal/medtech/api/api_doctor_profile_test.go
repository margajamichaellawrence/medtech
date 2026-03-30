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

// ========== POST /doctor-profiles ==========

type testCasePostDoctorProfile struct {
	name        string
	requestBody *api.ReqCreateDoctorProfile
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostDoctorProfile)
	assertions  func(t *testing.T, tc *testCasePostDoctorProfile, resp []byte, respCode int)
}

func postDoctorProfileTestCases() []testCasePostDoctorProfile {
	return []testCasePostDoctorProfile{
		{
			name: "success",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostDoctorProfile) {
				userID := seedUser(t, mux, "dp@test.com")
				tc.requestBody = &api.ReqCreateDoctorProfile{
					UserID:    userID,
					Specialty: null.StringFrom("Cardiology"),
				}
			},
			assertions: func(t *testing.T, tc *testCasePostDoctorProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.DoctorProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.UserID, result.UserID)
				assert.Equal(t, "Cardiology", result.Specialty)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-missing-user-id",
			requestBody: &api.ReqCreateDoctorProfile{
				UserID:    0,
				Specialty: null.StringFrom("Cardiology"),
			},
			assertions: func(t *testing.T, tc *testCasePostDoctorProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)

				var errResp map[string]string
				err := json.Unmarshal(resp, &errResp)
				require.NoError(t, err)
				assert.Contains(t, errResp["error"], "user ID is required")
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostDoctorProfile, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestDoctorProfile_Post(t *testing.T) {
	for _, tt := range postDoctorProfileTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathDoctorProfile, bodyReader)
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

// ========== GET /doctor-profiles/:id ==========

type testCaseGetDoctorProfile struct {
	name       string
	profileID  string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseGetDoctorProfile)
	assertions func(t *testing.T, tc *testCaseGetDoctorProfile, resp []byte, respCode int)
}

func getDoctorProfileTestCases() []testCaseGetDoctorProfile {
	return []testCaseGetDoctorProfile{
		{
			name: "success-returns-profile",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetDoctorProfile) {
				userID := seedUser(t, mux, "dp-get@test.com")

				body, err := json.Marshal(&api.ReqCreateDoctorProfile{
					UserID:    userID,
					Specialty: null.StringFrom("Cardiology"),
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPost, api.PathDoctorProfile, bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				setAuth(req, testAuthToken(t))

				resp, err := mux.App().Test(req)
				require.NoError(t, err)

				respBytes, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed doctor profile failed: %s", respBytes)

				var result api.DoctorProfileResponse
				err = json.Unmarshal(respBytes, &result)
				require.NoError(t, err)

				tc.profileID = fmt.Sprintf("%d", result.ID)
			},
			assertions: func(t *testing.T, tc *testCaseGetDoctorProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.DoctorProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "Cardiology", result.Specialty)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetDoctorProfile) {
				tc.profileID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetDoctorProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetDoctorProfile) {
				tc.profileID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetDoctorProfile, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestDoctorProfile_Get(t *testing.T) {
	for _, tt := range getDoctorProfileTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathDoctorProfileID, ":id", tt.profileID, 1)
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

// ========== GET /doctor-profiles (list) ==========

type testCaseListDoctorProfiles struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListDoctorProfiles)
	assertions func(t *testing.T, tc *testCaseListDoctorProfiles, resp []byte, respCode int)
}

func listDoctorProfilesTestCases() []testCaseListDoctorProfiles {
	return []testCaseListDoctorProfiles{
		{
			name: "success-returns-profiles",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListDoctorProfiles) {
				userID1 := seedUser(t, mux, "dp-list1@test.com")
				userID2 := seedUser(t, mux, "dp-list2@test.com")

				for _, uid := range []uint64{userID1, userID2} {
					body, err := json.Marshal(&api.ReqCreateDoctorProfile{
						UserID:    uid,
						Specialty: null.StringFrom("Cardiology"),
					})
					require.NoError(t, err)

					req := httptest.NewRequest(http.MethodPost, api.PathDoctorProfile, bytes.NewBuffer(body))
					req.Header.Set("Content-Type", "application/json")
					setAuth(req, testAuthToken(t))

					resp, err := mux.App().Test(req)
					require.NoError(t, err)

					respBytes, err := io.ReadAll(resp.Body)
					require.NoError(t, err)
					require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed doctor profile failed: %s", respBytes)
				}
			},
			assertions: func(t *testing.T, tc *testCaseListDoctorProfiles, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.DoctorProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListDoctorProfiles, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.DoctorProfileResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestDoctorProfile_List(t *testing.T) {
	for _, tt := range listDoctorProfilesTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathDoctorProfile, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /doctor-profiles/:id ==========

type testCasePatchDoctorProfile struct {
	name        string
	profileID   string
	requestBody *api.ReqUpdateDoctorProfile
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePatchDoctorProfile)
	assertions  func(t *testing.T, mux *api.Mux, tc *testCasePatchDoctorProfile, resp []byte, respCode int)
}

func patchDoctorProfileTestCases() []testCasePatchDoctorProfile {
	return []testCasePatchDoctorProfile{
		{
			name: "success-update-specialty",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchDoctorProfile) {
				userID := seedUser(t, mux, "dp-patch@test.com")

				body, err := json.Marshal(&api.ReqCreateDoctorProfile{
					UserID:    userID,
					Specialty: null.StringFrom("Cardiology"),
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPost, api.PathDoctorProfile, bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				setAuth(req, testAuthToken(t))

				resp, err := mux.App().Test(req)
				require.NoError(t, err)

				respBytes, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed doctor profile failed: %s", respBytes)

				var result api.DoctorProfileResponse
				err = json.Unmarshal(respBytes, &result)
				require.NoError(t, err)

				tc.profileID = fmt.Sprintf("%d", result.ID)
			},
			requestBody: &api.ReqUpdateDoctorProfile{
				Specialty: null.StringFrom("Neurology"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchDoctorProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathDoctorProfileID, ":id", tc.profileID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.DoctorProfileResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "Neurology", result.Specialty)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchDoctorProfile) {
				userID := seedUser(t, mux, "dp-patch-json@test.com")

				body, err := json.Marshal(&api.ReqCreateDoctorProfile{
					UserID:    userID,
					Specialty: null.StringFrom("Cardiology"),
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPost, api.PathDoctorProfile, bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				setAuth(req, testAuthToken(t))

				resp, err := mux.App().Test(req)
				require.NoError(t, err)

				respBytes, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed doctor profile failed: %s", respBytes)

				var result api.DoctorProfileResponse
				err = json.Unmarshal(respBytes, &result)
				require.NoError(t, err)

				tc.profileID = fmt.Sprintf("%d", result.ID)
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchDoctorProfile, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestDoctorProfile_Patch(t *testing.T) {
	for _, tt := range patchDoctorProfileTestCases() {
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

			url := strings.Replace(api.PathDoctorProfileID, ":id", tt.profileID, 1)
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

// ========== DELETE /doctor-profiles/:id ==========

type testCaseDeleteDoctorProfile struct {
	name       string
	profileID  string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseDeleteDoctorProfile)
	assertions func(t *testing.T, tc *testCaseDeleteDoctorProfile, resp []byte, respCode int)
}

func deleteDoctorProfileTestCases() []testCaseDeleteDoctorProfile {
	return []testCaseDeleteDoctorProfile{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteDoctorProfile) {
				userID := seedUser(t, mux, "dp-delete@test.com")

				body, err := json.Marshal(&api.ReqCreateDoctorProfile{
					UserID:    userID,
					Specialty: null.StringFrom("Cardiology"),
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPost, api.PathDoctorProfile, bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				setAuth(req, testAuthToken(t))

				resp, err := mux.App().Test(req)
				require.NoError(t, err)

				respBytes, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed doctor profile failed: %s", respBytes)

				var result api.DoctorProfileResponse
				err = json.Unmarshal(respBytes, &result)
				require.NoError(t, err)

				tc.profileID = fmt.Sprintf("%d", result.ID)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteDoctorProfile, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteDoctorProfile) {
				tc.profileID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteDoctorProfile, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestDoctorProfile_Delete(t *testing.T) {
	for _, tt := range deleteDoctorProfileTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathDoctorProfileID, ":id", tt.profileID, 1)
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
