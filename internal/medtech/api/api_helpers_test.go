package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/api"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/auth"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/refreshtoken"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/doctorprofile"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/job"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/jobreview"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/medtechprofile"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/message"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/organization"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/payment"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/transcription"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
	"github.com/lawrencemichaelmargaja/medtech/internal/testsuite"
)

var suite *testsuite.Suite

const testJWTSecret = "test-secret"

var testJWT = auth.NewJWT(testJWTSecret, 1*time.Hour, 7*24*time.Hour)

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

func newMux(t *testing.T) *api.Mux {
	t.Helper()

	db := suite.UseDB(t)

	jwtHelper := auth.NewJWT(testJWTSecret, 1*time.Hour, 7*24*time.Hour)

	mux, err := api.New(
		&api.Config{Port: "0"},
		jwtHelper,
		refreshtoken.NewService(db),
		user.NewService(db),
		organization.NewService(db),
		job.NewService(db),
		doctorprofile.NewService(db),
		medtechprofile.NewService(db),
		jobreview.NewService(db),
		message.NewService(db),
		payment.NewService(db),
		transcription.NewService(db),
		auditlog.NewService(db),
	)
	require.NoError(t, err)

	return mux
}

// testAuthToken generates a valid JWT token for tests.
func testAuthToken(t *testing.T) string {
	t.Helper()
	token, err := testJWT.GenerateToken(1, "admin")
	require.NoError(t, err)
	return token
}

// setAuth adds the Authorization header to a request.
func setAuth(req *http.Request, token string) {
	req.Header.Set("Authorization", "Bearer "+token)
}

// --- Seed helpers ---

func seedUser(t *testing.T, mux *api.Mux, email string) uint64 {
	t.Helper()

	body, err := json.Marshal(&api.ReqCreateUser{
		Email:     email,
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		Role:      "doctor",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, api.PathUser, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed user failed: %s", respBytes)

	var result api.UserResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}

func seedMedtechUser(t *testing.T, mux *api.Mux, email string) uint64 {
	t.Helper()

	body, err := json.Marshal(&api.ReqCreateUser{
		Email:     email,
		Password:  "password123",
		FirstName: "Med",
		LastName:  "Tech",
		Role:      "medtech",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, api.PathUser, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed medtech user failed: %s", respBytes)

	var result api.UserResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}

func seedOrganization(t *testing.T, mux *api.Mux, name string) uint64 {
	t.Helper()

	body, err := json.Marshal(&api.ReqCreateOrganization{
		Name: name,
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, api.PathOrganization, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed organization failed: %s", respBytes)

	var result api.OrganizationResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}

func seedJob(t *testing.T, mux *api.Mux, doctorID uint64) uint64 {
	t.Helper()

	body := fmt.Sprintf(`{
		"doctor_id": %d,
		"title": "Test Job",
		"priority": "normal"
	}`, doctorID)

	req := httptest.NewRequest(http.MethodPost, api.PathJob, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed job failed: %s", respBytes)

	var result api.JobResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}

func seedTranscription(t *testing.T, mux *api.Mux, jobID uint64) uint64 {
	t.Helper()

	body := fmt.Sprintf(`{
		"job_id": %d,
		"content": "Test transcription content",
		"version": 1
	}`, jobID)

	req := httptest.NewRequest(http.MethodPost, api.PathTranscription, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed transcription failed: %s", respBytes)

	var result api.TranscriptionResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID
}
