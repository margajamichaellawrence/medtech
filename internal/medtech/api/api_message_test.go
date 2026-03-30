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
	"time"

	"github.com/aarondl/null/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/api"
)

// --- Seed helper ---

func seedMessage(t *testing.T, mux *api.Mux) (msgID uint64, jobID uint64, senderID uint64, recipientID uint64) {
	t.Helper()

	senderID = seedUser(t, mux, "sender@test.com")
	recipientID = seedUser(t, mux, "recipient@test.com")
	jobID = seedJob(t, mux, senderID)

	body := fmt.Sprintf(`{
		"job_id": %d,
		"sender_id": %d,
		"recipient_id": %d,
		"content": "Hello"
	}`, jobID, senderID, recipientID)

	req := httptest.NewRequest(http.MethodPost, api.PathMessage, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, testAuthToken(t))

	resp, err := mux.App().Test(req)
	require.NoError(t, err)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, http.StatusCreated, resp.StatusCode, "seed message failed: %s", respBytes)

	var result api.MessageResponse
	err = json.Unmarshal(respBytes, &result)
	require.NoError(t, err)

	return result.ID, jobID, senderID, recipientID
}

// ========== POST /messages ==========

type testCasePostMessage struct {
	name        string
	requestBody *api.ReqCreateMessage
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePostMessage)
	assertions  func(t *testing.T, tc *testCasePostMessage, resp []byte, respCode int)
}

func postMessageTestCases() []testCasePostMessage {
	return []testCasePostMessage{
		{
			name: "success",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostMessage) {
				doctorID := seedUser(t, mux, "doctor@test.com")
				recipientID := seedUser(t, mux, "recipient@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.requestBody = &api.ReqCreateMessage{
					JobID:       jobID,
					SenderID:    doctorID,
					RecipientID: recipientID,
					Content:     "Hello",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostMessage, resp []byte, respCode int) {
				require.Equalf(t, http.StatusCreated, respCode, "expected 201 Created with resp: %s", resp)

				var result api.MessageResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, tc.requestBody.JobID, result.JobID)
				assert.Equal(t, tc.requestBody.SenderID, result.SenderID)
				assert.Equal(t, tc.requestBody.RecipientID, result.RecipientID)
				assert.Equal(t, tc.requestBody.Content, result.Content)
				assert.NotZero(t, result.ID)
			},
		},
		{
			name: "error-missing-content",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePostMessage) {
				doctorID := seedUser(t, mux, "doctor-mc@test.com")
				recipientID := seedUser(t, mux, "recipient-mc@test.com")
				jobID := seedJob(t, mux, doctorID)
				tc.requestBody = &api.ReqCreateMessage{
					JobID:       jobID,
					SenderID:    doctorID,
					RecipientID: recipientID,
					Content:     "",
				}
			},
			assertions: func(t *testing.T, tc *testCasePostMessage, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			assertions: func(t *testing.T, tc *testCasePostMessage, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestMessage_Post(t *testing.T) {
	for _, tt := range postMessageTestCases() {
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

			req := httptest.NewRequest(http.MethodPost, api.PathMessage, bodyReader)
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

// ========== GET /messages/:id ==========

type testCaseGetMessage struct {
	name       string
	messageID  string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseGetMessage)
	assertions func(t *testing.T, tc *testCaseGetMessage, resp []byte, respCode int)
}

func getMessageTestCases() []testCaseGetMessage {
	return []testCaseGetMessage{
		{
			name: "success-returns-message",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetMessage) {
				msgID, _, _, _ := seedMessage(t, mux)
				tc.messageID = fmt.Sprintf("%d", msgID)
			},
			assertions: func(t *testing.T, tc *testCaseGetMessage, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result api.MessageResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Equal(t, "Hello", result.Content)
				assert.NotZero(t, result.JobID)
				assert.NotZero(t, result.SenderID)
				assert.NotZero(t, result.RecipientID)
			},
		},
		{
			name: "error-not-found",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetMessage) {
				tc.messageID = "999999"
			},
			assertions: func(t *testing.T, tc *testCaseGetMessage, resp []byte, respCode int) {
				require.Equalf(t, http.StatusUnprocessableEntity, respCode, "expected 422 with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseGetMessage) {
				tc.messageID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseGetMessage, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestMessage_Get(t *testing.T) {
	for _, tt := range getMessageTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathMessageID, ":id", tt.messageID, 1)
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

// ========== GET /messages (list) ==========

type testCaseListMessages struct {
	name       string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseListMessages)
	assertions func(t *testing.T, tc *testCaseListMessages, resp []byte, respCode int)
}

func listMessagesTestCases() []testCaseListMessages {
	return []testCaseListMessages{
		{
			name: "success-returns-messages",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseListMessages) {
				seedMessage(t, mux)
			},
			assertions: func(t *testing.T, tc *testCaseListMessages, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.MessageResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.NotEmpty(t, result)
			},
		},
		{
			name: "success-empty-list",
			assertions: func(t *testing.T, tc *testCaseListMessages, resp []byte, respCode int) {
				require.Equalf(t, http.StatusOK, respCode, "expected 200 OK with resp: %s", resp)

				var result []api.MessageResponse
				err := json.Unmarshal(resp, &result)
				require.NoError(t, err)
				assert.Empty(t, result)
			},
		},
	}
}

func TestMessage_List(t *testing.T) {
	for _, tt := range listMessagesTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			req := httptest.NewRequest(http.MethodGet, api.PathMessage, nil)
			setAuth(req, testAuthToken(t))

			resp, err := mux.App().Test(req)
			require.NoError(t, err)

			respBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			tt.assertions(t, &tt, respBytes, resp.StatusCode)
		})
	}
}

// ========== PATCH /messages/:id ==========

type testCasePatchMessage struct {
	name        string
	messageID   string
	requestBody *api.ReqUpdateMessage
	rawBody     string
	setup       func(t *testing.T, mux *api.Mux, tc *testCasePatchMessage)
	assertions  func(t *testing.T, mux *api.Mux, tc *testCasePatchMessage, resp []byte, respCode int)
}

func patchMessageTestCases() []testCasePatchMessage {
	return []testCasePatchMessage{
		{
			name: "success-update-read-at",
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchMessage) {
				msgID, _, _, _ := seedMessage(t, mux)
				tc.messageID = fmt.Sprintf("%d", msgID)
			},
			requestBody: &api.ReqUpdateMessage{
				ReadAt: null.TimeFrom(time.Now()),
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchMessage, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name:    "error-invalid-json",
			rawBody: `{"invalid json`,
			setup: func(t *testing.T, mux *api.Mux, tc *testCasePatchMessage) {
				msgID, _, _, _ := seedMessage(t, mux)
				tc.messageID = fmt.Sprintf("%d", msgID)
			},
			assertions: func(t *testing.T, mux *api.Mux, tc *testCasePatchMessage, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestMessage_Patch(t *testing.T) {
	for _, tt := range patchMessageTestCases() {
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

			url := strings.Replace(api.PathMessageID, ":id", tt.messageID, 1)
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

// ========== DELETE /messages/:id ==========

type testCaseDeleteMessage struct {
	name       string
	messageID  string
	setup      func(t *testing.T, mux *api.Mux, tc *testCaseDeleteMessage)
	assertions func(t *testing.T, tc *testCaseDeleteMessage, resp []byte, respCode int)
}

func deleteMessageTestCases() []testCaseDeleteMessage {
	return []testCaseDeleteMessage{
		{
			name: "success-delete",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteMessage) {
				msgID, _, _, _ := seedMessage(t, mux)
				tc.messageID = fmt.Sprintf("%d", msgID)
			},
			assertions: func(t *testing.T, tc *testCaseDeleteMessage, resp []byte, respCode int) {
				require.Equalf(t, http.StatusNoContent, respCode, "expected 204 No Content with resp: %s", resp)
			},
		},
		{
			name: "error-invalid-id",
			setup: func(t *testing.T, mux *api.Mux, tc *testCaseDeleteMessage) {
				tc.messageID = "abc"
			},
			assertions: func(t *testing.T, tc *testCaseDeleteMessage, resp []byte, respCode int) {
				require.Truef(t, respCode >= 400, "expected 4xx with resp: %s", resp)
			},
		},
	}
}

func TestMessage_Delete(t *testing.T) {
	for _, tt := range deleteMessageTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := newMux(t)

			if tt.setup != nil {
				tt.setup(t, mux, &tt)
			}

			url := strings.Replace(api.PathMessageID, ":id", tt.messageID, 1)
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
