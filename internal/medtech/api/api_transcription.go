package api

import (
	"time"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/transcription"
)

// --- Request / Response types ---

type ReqCreateTranscription struct {
	JobID   uint64 `json:"job_id"`
	Content string `json:"content"`
	Version uint   `json:"version"`
}

type ReqUpdateTranscription struct {
	Content     null.String `json:"content"`
	Version     null.Uint   `json:"version"`
	SubmittedAt null.Time   `json:"submitted_at"`
}

type TranscriptionResponse struct {
	ID          uint64     `json:"id"`
	JobID       uint64     `json:"job_id"`
	Content     string     `json:"content"`
	Version     uint       `json:"version"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
}

func toTranscriptionResponse(t *domainmodels.Transcription) TranscriptionResponse {
	r := TranscriptionResponse{
		ID:      t.ID,
		JobID:   t.JobID,
		Content: t.Content,
		Version: t.Version,
	}
	if t.SubmittedAt.Valid {
		r.SubmittedAt = &t.SubmittedAt.Time
	}
	return r
}

// --- Handlers ---

func (m *Mux) createTranscription(c *fiber.Ctx) error {
	var req ReqCreateTranscription
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizTranscription.Create(c.Context(), transcription.CreateInput{
		JobID:   req.JobID,
		Content: req.Content,
		Version: req.Version,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toTranscriptionResponse(result), nil)
}

func (m *Mux) getTranscription(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizTranscription.Get(c.Context(), transcription.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toTranscriptionResponse(result), nil)
}

func (m *Mux) listTranscriptions(c *fiber.Ctx) error {
	results, err := m.bizTranscription.List(c.Context(), transcription.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]TranscriptionResponse, len(results))
	for i, t := range results {
		response[i] = toTranscriptionResponse(t)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateTranscription(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateTranscription
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizTranscription.Update(c.Context(), transcription.UpdateTranscription{
		IDs:         []uint64{uint64(id)},
		Content:     req.Content,
		Version:     req.Version,
		SubmittedAt: req.SubmittedAt,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteTranscription(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizTranscription.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
