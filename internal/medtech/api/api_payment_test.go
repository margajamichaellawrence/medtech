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

// --- Local seed helper ---

func seedPayment(t *testing.T, mux *api.Mux, jobID, medtechID uint64, amount float64) uint64 {
	t.Helper()

	body, err := json.Marshal(&api.ReqCreatePayment{
		JobID:     jobID,
		MedtechID: medtechID,
		Amount:    amount,
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, api.PathPayment, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed payment failed: %s", respBytes)

	var result api.PaymentResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}

// ========== POST /payments ==========

type testCasePostPayment struct {
	name        string
	requestBody *api.ReqCreatePayment
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostPayment)
	assertions  func(t *testing.T, tc *testCasePostPayment, resp []byte, respCode int)
}

func postPaymentTestCases() []testCasePostPayment {
	return []testCasePostPayment{
		{
			name: "success",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostPayment) {
				doctorID := seedUser(t, mux, "doctor@test.com")
				medtechID := seedMedtechUser(t, mux, "medtech@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.requestBody = &api.ReqCreatePayment{
					JobID:     jobID,
					MedtechID: medtechID,
					Amount:    100.00,
				}
			},
			assertions: func(t *testing.T, tc *testCasePostPayment, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.PaymentResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.JobID, result.JobID)
				assert.Equal(t, tc.requestBody.MedtechID, result.MedtechID)
				assert.Equal(t, tc.requestBody.Amount, result.Amount)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-zero-amount",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostPayment) {
				doctorID := seedUser(t, mux, "doctor-zero@test.com")
				medtechID := seedMedtechUser(t, mux, "medtech-zero@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.requestBody = &api.ReqCreatePayment{
					JobID:     jobID,
					MedtechID: medtechID,
					Amount:    0,
				}
			},
			assertions: func(t *testing.T, tc *testCasePostPayment, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostPayment, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestPayment_Post(t *testing.T) {
	for _, tt := range postPaymentTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathPayment, bodyReader)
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

// ========== GET /payments/:id ==========

type testCaseGetPayment struct {
	name       string
	paymentID  string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseGetPayment)
	assertions func(t *testing.T, tc *testCaseGetPayment, resp []byte, respCode int)
}

func getPaymentTestCases() []testCaseGetPayment {
	return []testCaseGetPayment{
		{
			name: "success-returns-payment",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetPayment) {
				doctorID := seedUser(t, mux, "doctor-get@test.com")
				medtechID := seedMedtechUser(t, mux, "medtech-get@test.com")
				jobID := seedJob(t, mux, doctorID)
				paymentID := seedPayment(t, mux, jobID, medtechID, 100.00)
				tc.paymentID = fmt.Sprintf("%d", paymentID)
			},
			assertions: func(t *testing.T, tc *testCaseGetPayment, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.PaymentResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, 100.00, result.Amount)
				assert.NotZero(t, result.ID)
				assert.NotZero(t, result.JobID)
				assert.NotZero(t, result.MedtechID)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetPayment) {
				tc.paymentID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetPayment, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetPayment) {
				tc.paymentID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetPayment, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestPayment_Get(t *testing.T) {
	for _, tt := range getPaymentTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathPaymentID, ":id", tt.paymentID, 1)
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

// ========== GET /payments (list) ==========

type testCaseListPayments struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListPayments)
	assertions func(t *testing.T, tc *testCaseListPayments, resp []byte, respCode int)
}

func listPaymentsTestCases() []testCaseListPayments {
	return []testCaseListPayments{
		{
			name: "success-returns-payments",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListPayments) {
				doctorID := seedUser(t, mux, "doctor-list@test.com")
				medtechID := seedMedtechUser(t, mux, "medtech-list@test.com")
				jobID := seedJob(t, mux, doctorID)
				seedPayment(t, mux, jobID, medtechID, 100.00)
				seedPayment(t, mux, jobID, medtechID, 200.00)
			},
			assertions: func(t *testing.T, tc *testCaseListPayments, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.PaymentResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Len(t, result, 2)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListPayments, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.PaymentResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestPayment_List(t *testing.T) {
	for _, tt := range listPaymentsTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathPayment, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /payments/:id ==========

type testCasePatchPayment struct {
	name        string
	paymentID   string
	requestBody *api.ReqUpdatePayment
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePatchPayment)
	assertions  func(t *testing.T, mux *api.Mux, tc *testCasePatchPayment, resp []byte, respCode int)
}

func patchPaymentTestCases() []testCasePatchPayment {
	return []testCasePatchPayment{
		{
			name: "success-update-status",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchPayment) {
				doctorID := seedUser(t, mux, "doctor-patch@test.com")
				medtechID := seedMedtechUser(t, mux, "medtech-patch@test.com")
				jobID := seedJob(t, mux, doctorID)
				paymentID := seedPayment(t, mux, jobID, medtechID, 100.00)
				tc.paymentID = fmt.Sprintf("%d", paymentID)
			},
			requestBody: &api.ReqUpdatePayment{
				Status: null.StringFrom("processed"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchPayment, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)

				url := strings.Replace(api.PathPaymentID, ":id", tc.paymentID, 1)
				getReq := httptest.NewRequest(http.MethodGet, url, nil)
				setAuth(getReq, testAuthToken(t))
				getResp, err := mux.App().Test(getReq)
				require.NoError(t, err)

				getBytes, err := io.ReadAll(getResp.Body)
				require.NoError(t, err)

				var result api.PaymentResponse
				err = json.Unmarshal(getBytes, &result)
				require.NoError(t, err)
				assert.Equal(t, "processed", result.Status)
			},
		},
		{
			name: "error-invalid-status",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchPayment) {
				doctorID := seedUser(t, mux, "doctor-patch-inv@test.com")
				medtechID := seedMedtechUser(t, mux, "medtech-patch-inv@test.com")
				jobID := seedJob(t, mux, doctorID)
				paymentID := seedPayment(t, mux, jobID, medtechID, 100.00)
				tc.paymentID = fmt.Sprintf("%d", paymentID)
			},
			requestBody: &api.ReqUpdatePayment{
				Status: null.StringFrom("invalid"),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchPayment, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
	}
}

func TestPayment_Patch(t *testing.T) {
	for _, tt := range patchPaymentTestCases() {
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

			url := strings.Replace(api.PathPaymentID, ":id", tt.paymentID, 1)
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

// ========== DELETE /payments/:id ==========

type testCaseDeletePayment struct {
	name       string
	paymentID  string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseDeletePayment)
	assertions func(t *testing.T, tc *testCaseDeletePayment, resp []byte, respCode int)
}

func deletePaymentTestCases() []testCaseDeletePayment {
	return []testCaseDeletePayment{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeletePayment) {
				doctorID := seedUser(t, mux, "doctor-del@test.com")
				medtechID := seedMedtechUser(t, mux, "medtech-del@test.com")
				jobID := seedJob(t, mux, doctorID)
				paymentID := seedPayment(t, mux, jobID, medtechID, 100.00)
				tc.paymentID = fmt.Sprintf("%d", paymentID)
			},
			assertions: func(t *testing.T, tc *testCaseDeletePayment, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeletePayment) {
				tc.paymentID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeletePayment, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestPayment_Delete(t *testing.T) {
	for _, tt := range deletePaymentTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathPaymentID, ":id", tt.paymentID, 1)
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
