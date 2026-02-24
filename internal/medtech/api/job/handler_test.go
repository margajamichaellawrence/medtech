package job_test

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

func createDoctor(t *testing.T, app *fiber.App) float64 {
	t.Helper()
	resp, err := app.Test(newRequest(http.MethodPost, "/users", `{
		"email": "doctor@job-handler-test.com",
		"password": "password123",
		"first_name": "Doc",
		"last_name": "Smith",
		"role": "doctor"
	}`))
	require.NoError(t, err)
	body := decode(t, resp)
	return body["id"].(float64)
}

// --- POST /jobs ---

func TestCreateJob(t *testing.T) {
	app := setupApp(t)
	doctorID := createDoctor(t, app)

	t.Run("valid request returns 201", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
			"doctor_id": %.0f,
			"title": "Patient Visit Notes",
			"priority": "normal"
		}`, doctorID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)

		body := decode(t, resp)
		require.NotEmpty(t, body["id"])
		require.Equal(t, "Patient Visit Notes", body["title"])
		require.Equal(t, "normal", body["priority"])
		require.Equal(t, "pending", body["status"])
	})

	t.Run("missing doctor_id returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/jobs", `{"title": "No Doctor", "priority": "normal"}`)

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("missing title returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{"doctor_id": %.0f, "priority": "normal"}`, doctorID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("invalid priority returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
			"doctor_id": %.0f,
			"title": "Bad Priority",
			"priority": "critical"
		}`, doctorID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- GET /jobs ---

func TestListJobs(t *testing.T) {
	app := setupApp(t)

	t.Run("returns empty array when no jobs", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/jobs", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.Empty(t, results)
	})

	t.Run("returns created jobs", func(t *testing.T) {
		doctorID := createDoctor(t, app)
		_, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
			"doctor_id": %.0f,
			"title": "List Test Job",
			"priority": "low"
		}`, doctorID)))
		require.NoError(t, err)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/jobs", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.GreaterOrEqual(t, len(results), 1)
	})
}

// --- GET /jobs/:id ---

func TestGetJob(t *testing.T) {
	app := setupApp(t)
	doctorID := createDoctor(t, app)

	t.Run("returns job by ID", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
			"doctor_id": %.0f,
			"title": "Get Test Job",
			"priority": "high"
		}`, doctorID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/jobs/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body := decode(t, resp)
		require.Equal(t, created["id"], body["id"])
	})

	t.Run("non-numeric ID returns error", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/jobs/abc", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- PATCH /jobs/:id ---

func TestUpdateJob(t *testing.T) {
	app := setupApp(t)
	doctorID := createDoctor(t, app)

	t.Run("valid update returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
			"doctor_id": %.0f,
			"title": "Before Update",
			"priority": "normal"
		}`, doctorID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/jobs/%.0f", created["id"].(float64))
		resp, err := app.Test(newRequest(http.MethodPatch, id, `{"status": "in_progress"}`))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})

	t.Run("invalid status returns 422", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
			"doctor_id": %.0f,
			"title": "Status Test",
			"priority": "normal"
		}`, doctorID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/jobs/%.0f", created["id"].(float64))
		resp, err := app.Test(newRequest(http.MethodPatch, id, `{"status": "invalid_status"}`))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- DELETE /jobs/:id ---

func TestDeleteJob(t *testing.T) {
	app := setupApp(t)
	doctorID := createDoctor(t, app)

	t.Run("valid delete returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
			"doctor_id": %.0f,
			"title": "Delete Me",
			"priority": "low"
		}`, doctorID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/jobs/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}
