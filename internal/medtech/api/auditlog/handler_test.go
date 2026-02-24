package auditlog_test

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

// --- POST /audit-logs ---

func TestCreateAuditLog(t *testing.T) {
	app := setupApp(t)

	t.Run("valid request without optional fields returns 201", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/audit-logs", `{
			"action": "created",
			"resource_type": "job"
		}`)

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)

		body := decode(t, resp)
		require.NotEmpty(t, body["id"])
		require.Equal(t, "created", body["action"])
		require.Equal(t, "job", body["resource_type"])
	})

	t.Run("valid request with all fields returns 201", func(t *testing.T) {
		userResp, err := app.Test(newRequest(http.MethodPost, "/users", `{
			"email": "al-user@test.com",
			"password": "password123",
			"first_name": "Audit",
			"last_name": "User",
			"role": "admin"
		}`))
		require.NoError(t, err)
		userBody := decode(t, userResp)
		userID := userBody["id"].(float64)

		req := newRequest(http.MethodPost, "/audit-logs", fmt.Sprintf(`{
			"user_id": %.0f,
			"action": "updated",
			"resource_type": "user",
			"resource_id": %.0f,
			"ip_address": "127.0.0.1",
			"details": {"reason": "profile update"}
		}`, userID, userID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)

		body := decode(t, resp)
		require.NotEmpty(t, body["id"])
		require.Equal(t, userID, body["user_id"])
		require.Equal(t, "updated", body["action"])
		require.Equal(t, "127.0.0.1", body["ip_address"])
	})

	t.Run("missing action returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/audit-logs", `{"resource_type": "job"}`)

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("missing resource_type returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/audit-logs", `{"action": "created"}`)

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- GET /audit-logs ---

func TestListAuditLogs(t *testing.T) {
	app := setupApp(t)

	t.Run("returns empty array when no logs", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/audit-logs", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.Empty(t, results)
	})

	t.Run("returns created logs", func(t *testing.T) {
		_, err := app.Test(newRequest(http.MethodPost, "/audit-logs", `{
			"action": "deleted",
			"resource_type": "payment"
		}`))
		require.NoError(t, err)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/audit-logs", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.GreaterOrEqual(t, len(results), 1)
	})
}

// --- GET /audit-logs/:id ---

func TestGetAuditLog(t *testing.T) {
	app := setupApp(t)

	t.Run("returns log by ID", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/audit-logs", `{
			"action": "viewed",
			"resource_type": "transcription"
		}`))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/audit-logs/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body := decode(t, resp)
		require.Equal(t, created["id"], body["id"])
	})

	t.Run("non-numeric ID returns error", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/audit-logs/abc", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}
