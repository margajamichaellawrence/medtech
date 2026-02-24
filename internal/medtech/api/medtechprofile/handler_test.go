package medtechprofile_test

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

func createMedtechUser(t *testing.T, app *fiber.App, email string) float64 {
	t.Helper()
	resp, err := app.Test(newRequest(http.MethodPost, "/users", fmt.Sprintf(`{
		"email": "%s",
		"password": "password123",
		"first_name": "Medtech",
		"last_name": "Test",
		"role": "medtech"
	}`, email)))
	require.NoError(t, err)
	body := decode(t, resp)
	return body["id"].(float64)
}

// --- POST /medtech-profiles ---

func TestCreateMedtechProfile(t *testing.T) {
	app := setupApp(t)

	t.Run("valid request returns 201", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-create@test.com")

		req := newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 1.50,
			"specialties": ["cardiology"],
			"availability": "available"
		}`, userID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)

		body := decode(t, resp)
		require.NotEmpty(t, body["id"])
		require.Equal(t, userID, body["user_id"])
		require.Equal(t, 1.50, body["rate_per_minute"])
		require.Equal(t, "available", body["availability"])
	})

	t.Run("missing user_id returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/medtech-profiles", `{
			"rate_per_minute": 1.50,
			"availability": "available"
		}`)

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("invalid availability returns 422", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-invalid-avail@test.com")

		req := newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 1.50,
			"availability": "on_vacation"
		}`, userID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("zero rate returns 422", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-zero-rate@test.com")

		req := newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 0,
			"availability": "available"
		}`, userID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- GET /medtech-profiles ---

func TestListMedtechProfiles(t *testing.T) {
	app := setupApp(t)

	t.Run("returns empty array when no profiles", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/medtech-profiles", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.Empty(t, results)
	})

	t.Run("returns created profiles", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-list@test.com")
		_, err := app.Test(newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 2.0,
			"availability": "available"
		}`, userID)))
		require.NoError(t, err)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/medtech-profiles", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.GreaterOrEqual(t, len(results), 1)
	})
}

// --- GET /medtech-profiles/:id ---

func TestGetMedtechProfile(t *testing.T) {
	app := setupApp(t)

	t.Run("returns profile by ID", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-get@test.com")
		createResp, err := app.Test(newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 1.0,
			"availability": "available"
		}`, userID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/medtech-profiles/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body := decode(t, resp)
		require.Equal(t, created["id"], body["id"])
	})
}

// --- PATCH /medtech-profiles/:id ---

func TestUpdateMedtechProfile(t *testing.T) {
	app := setupApp(t)

	t.Run("valid update returns 204", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-update@test.com")
		createResp, err := app.Test(newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 1.0,
			"availability": "available"
		}`, userID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/medtech-profiles/%.0f", created["id"].(float64))
		resp, err := app.Test(newRequest(http.MethodPatch, id, `{"availability": "busy"}`))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})

	t.Run("invalid availability returns 422", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-update-invalid@test.com")
		createResp, err := app.Test(newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 1.0,
			"availability": "available"
		}`, userID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/medtech-profiles/%.0f", created["id"].(float64))
		resp, err := app.Test(newRequest(http.MethodPatch, id, `{"availability": "on_vacation"}`))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- DELETE /medtech-profiles/:id ---

func TestDeleteMedtechProfile(t *testing.T) {
	app := setupApp(t)

	t.Run("valid delete returns 204", func(t *testing.T) {
		userID := createMedtechUser(t, app, "mp-delete@test.com")
		createResp, err := app.Test(newRequest(http.MethodPost, "/medtech-profiles", fmt.Sprintf(`{
			"user_id": %.0f,
			"rate_per_minute": 1.0,
			"availability": "available"
		}`, userID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/medtech-profiles/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}
