package api

import (
	"time"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/message"
)

// --- Request / Response types ---

type ReqCreateMessage struct {
	JobID       uint64 `json:"job_id"`
	SenderID    uint64 `json:"sender_id"`
	RecipientID uint64 `json:"recipient_id"`
	Content     string `json:"content"`
}

type ReqUpdateMessage struct {
	ReadAt null.Time `json:"read_at"`
}

type MessageResponse struct {
	ID          uint64     `json:"id"`
	JobID       uint64     `json:"job_id"`
	SenderID    uint64     `json:"sender_id"`
	RecipientID uint64     `json:"recipient_id"`
	Content     string     `json:"content"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
}

func toMessageResponse(msg *domainmodels.Message) MessageResponse {
	r := MessageResponse{
		ID:          msg.ID,
		JobID:       msg.JobID,
		SenderID:    msg.SenderID,
		RecipientID: msg.RecipientID,
		Content:     msg.Content,
	}
	if msg.ReadAt.Valid {
		r.ReadAt = &msg.ReadAt.Time
	}
	return r
}

// --- Handlers ---

func (m *Mux) createMessage(c *fiber.Ctx) error {
	var req ReqCreateMessage
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizMessage.Create(c.Context(), message.CreateInput{
		JobID:       req.JobID,
		SenderID:    req.SenderID,
		RecipientID: req.RecipientID,
		Content:     req.Content,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toMessageResponse(result), nil)
}

func (m *Mux) getMessage(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizMessage.Get(c.Context(), message.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toMessageResponse(result), nil)
}

func (m *Mux) listMessages(c *fiber.Ctx) error {
	results, err := m.bizMessage.List(c.Context(), message.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]MessageResponse, len(results))
	for i, msg := range results {
		response[i] = toMessageResponse(msg)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateMessage(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateMessage
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizMessage.Update(c.Context(), message.UpdateMessage{
		IDs:    []uint64{uint64(id)},
		ReadAt: req.ReadAt,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteMessage(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizMessage.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
