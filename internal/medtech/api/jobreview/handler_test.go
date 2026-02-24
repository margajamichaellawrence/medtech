package jobreview_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/api"
	apial "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/auditlog"
	apidp "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/doctorprofile"
	apijob "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/job"
	apijr "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/jobreview"
	apimp "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/medtechprofile"
	apimsg "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/message"
	apiorg "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/organization"
	apipay "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/payment"
	apitx "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/transcription"
	apiuser "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/user"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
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

func setupApp(t *testing.T) *fiber.App {
	t.Helper()
	db := suite.UseDB(t)

	app := fiber.New()
	api.RegisterRoutes(app,
		apiuser.NewHandler(user.NewService(db)),
		apiorg.NewHandler(organization.NewService(db)),
		apijob.NewHandler(job.NewService(db)),
		apidp.NewHandler(doctorprofile.NewService(db)),
		apimp.NewHandler(medtechprofile.NewService(db)),
		apijr.NewHandler(jobreview.NewService(db)),
		apimsg.NewHandler(message.NewService(db)),
		apipay.NewHandler(payment.NewService(db)),
		apitx.NewHandler(transcription.NewService(db)),
		apial.NewHandler(auditlog.NewService(db)),
	)

	return app
}

func jsonBody(s string) *strings.Reader {
	return strings.NewReader(s)
}

func newRequest(method, url, body string) *http.Request {
	req := httptest.NewRequest(method, url, jsonBody(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func decode(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	var result map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	return result
}

type reviewDeps struct {
	jobID           float64
	reviewerID      float64
	transcriptionID float64
}

func createReviewDeps(t *testing.T, app *fiber.App) reviewDeps {
	t.Helper()

	userResp, err := app.Test(newRequest(http.MethodPost, "/users", `{
		"email": "doctor@jr-handler-test.com",
		"password": "password123",
		"first_name": "Doc",
		"last_name": "Smith",
		"role": "doctor"
	}`))
	require.NoError(t, err)
	userBody := decode(t, userResp)
	doctorID := userBody["id"].(float64)

	jobResp, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
		"doctor_id": %.0f,
		"title": "Review Test Job",
		"priority": "normal"
	}`, doctorID)))
	require.NoError(t, err)
	jobBody := decode(t, jobResp)
	jobID := jobBody["id"].(float64)

	txResp, err := app.Test(newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{
		"job_id": %.0f,
		"content": "Transcription for review",
		"version": 1
	}`, jobID)))
	require.NoError(t, err)
	txBody := decode(t, txResp)

	return reviewDeps{
		jobID:           jobID,
		reviewerID:      doctorID,
		transcriptionID: txBody["id"].(float64),
	}
}

// --- POST /job-reviews ---

func TestCreateJobReview(t *testing.T) {
	app := setupApp(t)
	deps := createReviewDeps(t, app)

	t.Run("valid request returns 201", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/job-reviews", fmt.Sprintf(`{
			"job_id": %.0f,
			"reviewer_id": %.0f,
			"transcription_id": %.0f,
			"status": "approved",
			"comments": "Looks good"
		}`, deps.jobID, deps.reviewerID, deps.transcriptionID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)

		body := decode(t, resp)
		require.NotEmpty(t, body["id"])
		require.Equal(t, "approved", body["status"])
		require.Equal(t, "Looks good", body["comments"])
	})

	t.Run("invalid status returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/job-reviews", fmt.Sprintf(`{
			"job_id": %.0f,
			"reviewer_id": %.0f,
			"transcription_id": %.0f,
			"status": "pending"
		}`, deps.jobID, deps.reviewerID, deps.transcriptionID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("missing job_id returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/job-reviews", fmt.Sprintf(`{
			"reviewer_id": %.0f,
			"transcription_id": %.0f,
			"status": "approved"
		}`, deps.reviewerID, deps.transcriptionID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- GET /job-reviews ---

func TestListJobReviews(t *testing.T) {
	app := setupApp(t)

	t.Run("returns empty array when no reviews", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/job-reviews", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.Empty(t, results)
	})

	t.Run("returns created reviews", func(t *testing.T) {
		deps := createReviewDeps(t, app)
		_, err := app.Test(newRequest(http.MethodPost, "/job-reviews", fmt.Sprintf(`{
			"job_id": %.0f,
			"reviewer_id": %.0f,
			"transcription_id": %.0f,
			"status": "approved"
		}`, deps.jobID, deps.reviewerID, deps.transcriptionID)))
		require.NoError(t, err)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/job-reviews", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.GreaterOrEqual(t, len(results), 1)
	})
}

// --- GET /job-reviews/:id ---

func TestGetJobReview(t *testing.T) {
	app := setupApp(t)
	deps := createReviewDeps(t, app)

	t.Run("returns review by ID", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/job-reviews", fmt.Sprintf(`{
			"job_id": %.0f,
			"reviewer_id": %.0f,
			"transcription_id": %.0f,
			"status": "approved"
		}`, deps.jobID, deps.reviewerID, deps.transcriptionID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/job-reviews/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body := decode(t, resp)
		require.Equal(t, created["id"], body["id"])
	})
}

// --- PATCH /job-reviews/:id ---

func TestUpdateJobReview(t *testing.T) {
	app := setupApp(t)
	deps := createReviewDeps(t, app)

	t.Run("valid update returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/job-reviews", fmt.Sprintf(`{
			"job_id": %.0f,
			"reviewer_id": %.0f,
			"transcription_id": %.0f,
			"status": "approved"
		}`, deps.jobID, deps.reviewerID, deps.transcriptionID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/job-reviews/%.0f", created["id"].(float64))
		resp, err := app.Test(newRequest(http.MethodPatch, id, `{"status": "revision_requested", "comments": "Fix timestamp"}`))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}

// --- DELETE /job-reviews/:id ---

func TestDeleteJobReview(t *testing.T) {
	app := setupApp(t)
	deps := createReviewDeps(t, app)

	t.Run("valid delete returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/job-reviews", fmt.Sprintf(`{
			"job_id": %.0f,
			"reviewer_id": %.0f,
			"transcription_id": %.0f,
			"status": "approved"
		}`, deps.jobID, deps.reviewerID, deps.transcriptionID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/job-reviews/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}
