package message_test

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

type msgDeps struct {
	jobID       float64
	senderID    float64
	recipientID float64
}

func createMsgDeps(t *testing.T, app *fiber.App) msgDeps {
	t.Helper()

	doctorResp, err := app.Test(newRequest(http.MethodPost, "/users", `{
		"email": "doctor@msg-handler-test.com",
		"password": "password123",
		"first_name": "Doctor",
		"last_name": "Sender",
		"role": "doctor"
	}`))
	require.NoError(t, err)
	doctorBody := decode(t, doctorResp)
	doctorID := doctorBody["id"].(float64)

	medtechResp, err := app.Test(newRequest(http.MethodPost, "/users", `{
		"email": "medtech@msg-handler-test.com",
		"password": "password123",
		"first_name": "Medtech",
		"last_name": "Recipient",
		"role": "medtech"
	}`))
	require.NoError(t, err)
	medtechBody := decode(t, medtechResp)
	medtechID := medtechBody["id"].(float64)

	jobResp, err := app.Test(newRequest(http.MethodPost, "/jobs", fmt.Sprintf(`{
		"doctor_id": %.0f,
		"title": "Message Test Job",
		"priority": "normal"
	}`, doctorID)))
	require.NoError(t, err)
	jobBody := decode(t, jobResp)

	return msgDeps{
		jobID:       jobBody["id"].(float64),
		senderID:    doctorID,
		recipientID: medtechID,
	}
}

// --- POST /messages ---

func TestCreateMessage(t *testing.T) {
	app := setupApp(t)
	deps := createMsgDeps(t, app)

	t.Run("valid request returns 201", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/messages", fmt.Sprintf(`{
			"job_id": %.0f,
			"sender_id": %.0f,
			"recipient_id": %.0f,
			"content": "Please review the attached notes."
		}`, deps.jobID, deps.senderID, deps.recipientID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)

		body := decode(t, resp)
		require.NotEmpty(t, body["id"])
		require.Equal(t, "Please review the attached notes.", body["content"])
	})

	t.Run("missing content returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/messages", fmt.Sprintf(`{
			"job_id": %.0f,
			"sender_id": %.0f,
			"recipient_id": %.0f
		}`, deps.jobID, deps.senderID, deps.recipientID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("missing sender_id returns 422", func(t *testing.T) {
		req := newRequest(http.MethodPost, "/messages", fmt.Sprintf(`{
			"job_id": %.0f,
			"recipient_id": %.0f,
			"content": "Hello"
		}`, deps.jobID, deps.recipientID))

		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// --- GET /messages ---

func TestListMessages(t *testing.T) {
	app := setupApp(t)

	t.Run("returns empty array when no messages", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/messages", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.Empty(t, results)
	})

	t.Run("returns created messages", func(t *testing.T) {
		deps := createMsgDeps(t, app)
		_, err := app.Test(newRequest(http.MethodPost, "/messages", fmt.Sprintf(`{
			"job_id": %.0f,
			"sender_id": %.0f,
			"recipient_id": %.0f,
			"content": "List test message"
		}`, deps.jobID, deps.senderID, deps.recipientID)))
		require.NoError(t, err)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/messages", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		var results []map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&results))
		require.GreaterOrEqual(t, len(results), 1)
	})
}

// --- GET /messages/:id ---

func TestGetMessage(t *testing.T) {
	app := setupApp(t)
	deps := createMsgDeps(t, app)

	t.Run("returns message by ID", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/messages", fmt.Sprintf(`{
			"job_id": %.0f,
			"sender_id": %.0f,
			"recipient_id": %.0f,
			"content": "Get test message"
		}`, deps.jobID, deps.senderID, deps.recipientID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/messages/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body := decode(t, resp)
		require.Equal(t, created["id"], body["id"])
	})
}

// --- PATCH /messages/:id ---

func TestUpdateMessage(t *testing.T) {
	app := setupApp(t)
	deps := createMsgDeps(t, app)

	t.Run("mark as read returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/messages", fmt.Sprintf(`{
			"job_id": %.0f,
			"sender_id": %.0f,
			"recipient_id": %.0f,
			"content": "Mark me as read"
		}`, deps.jobID, deps.senderID, deps.recipientID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/messages/%.0f", created["id"].(float64))
		resp, err := app.Test(newRequest(http.MethodPatch, id, `{"read_at": "2026-02-25T10:00:00Z"}`))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}

// --- DELETE /messages/:id ---

func TestDeleteMessage(t *testing.T) {
	app := setupApp(t)
	deps := createMsgDeps(t, app)

	t.Run("valid delete returns 204", func(t *testing.T) {
		createResp, err := app.Test(newRequest(http.MethodPost, "/messages", fmt.Sprintf(`{
			"job_id": %.0f,
			"sender_id": %.0f,
			"recipient_id": %.0f,
			"content": "Delete me"
		}`, deps.jobID, deps.senderID, deps.recipientID)))
		require.NoError(t, err)
		created := decode(t, createResp)

		id := fmt.Sprintf("/messages/%.0f", created["id"].(float64))
		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, id, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	})
}
