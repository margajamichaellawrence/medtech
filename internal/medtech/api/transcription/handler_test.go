package transcription_test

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

func createJob(t *testing.T, app *fiber.App) float64 {
	t.Helper()
	userResp, err := app.Test(newRequest(http.MethodPost, "/users", `{
		"email": "doctor@tx-handler-test.com",
		"password": "password123",
		"first_name": "Doc",
		"last_name": "Smith",
		"role": "doctor"
	}`))
	require.NoError(t, err)
	userBody := decode(t, userResp)

	jobResp, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
		"doctor_id": %.0f,
		"title": "Test Job",
		"priority": "normal"
	}`, userBody["id"].(float64))))
	require.NoError(t, err)
	jobBody := decode(t, jobResp)
	return jobBody["id"].(float64)
}

// --- POST /transcriptions ---

func TestCreateTranscription(t *testing.T) {
	app := setupApp(t)
	jobID := createJob(t, app)

	t.Run("valid request returns 201", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{
			"job_id": %.0f,
			"content": "Patient presented with chest pain.",
			"version": 1
		}`, jobID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)

		body := decode(t, resp)
		require.NotEmpty(t, body["id"])
		require.Equal(t, jobID, body["job_id"])
		require.Equal(t, "Patient presented with chest pain.", body["content"])
		require.Equal(t, float64(1), body["version"])
	})

	t.Run("missing job_id returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/transcriptions", `{"content": "Some text", "version": 1}`)

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("missing content returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{"job_id": %.0f, "version": 1}`, jobID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("zero version returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{
			"job_id": %.0f,
			"content": "Some text",
			"version": 0
		}`, jobID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- GET /transcriptions ---

func TestListTranscriptions(t *testing.T) {
	app := setupApp(t)

	t.Run("returns empty array when no transcriptions", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/transcriptions", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.Empty(t, results)
	})

	t.Run("returns created transcriptions", func(t *testing.T) {
		jobID := createJob(t, app)
		_, err := app.Test(newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{
			"job_id": %.0f,
			"content": "List test content",
			"version": 1
		}`, jobID)))
		require.NoError(t, err)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/transcriptions", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.GreaterOrEqual(t, len(results), 1)
	})
}

// --- GET /transcriptions/:id ---

func TestGetTranscription(t *testing.T) {
	app := setupApp(t)
	jobID := createJob(t, app)

	t.Run("returns transcription by ID", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{
			"job_id": %.0f,
			"content": "Get test content",
			"version": 1
		}`, jobID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/transcriptions/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body := decode(t, resp)
		require.Equal(t, created["id"], body["id"])
	})
}

// --- PATCH /transcriptions/:id ---

func TestUpdateTranscription(t *testing.T) {
	app := setupApp(t)
	jobID := createJob(t, app)

	t.Run("valid update returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{
			"job_id": %.0f,
			"content": "Original content",
			"version": 1
		}`, jobID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/transcriptions/%.0f", created["id"].(float64))
		resp, err := app.Test(newRequest(http.MethodPatch, id, `{"content": "Revised content", "version": 2}`))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}

// --- DELETE /transcriptions/:id ---

func TestDeleteTranscription(t *testing.T) {
	app := setupApp(t)
	jobID := createJob(t, app)

	t.Run("valid delete returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/transcriptions", fmt.Sprintf(`{
			"job_id": %.0f,
			"content": "Delete me",
			"version": 1
		}`, jobID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/transcriptions/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}
