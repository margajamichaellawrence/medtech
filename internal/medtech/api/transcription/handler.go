package transcription

import (
	"errors"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/transcription"
)

type Handler struct {
	svc *transcription.Service
}

func NewHandler(svc *transcription.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	JobID   uint64 `json:"job_id"`
	Content string `json:"content"`
	Version uint   `json:"version"`
}

type UpdateRequest struct {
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

func toResponse(t *domainmodels.Transcription) TranscriptionResponse {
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

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), transcription.CreateInput{
		JobID:   req.JobID,
		Content: req.Content,
		Version: req.Version,
	})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(toResponse(result))
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Get(c.Context(), transcription.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), transcription.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]TranscriptionResponse, len(results))
	for i, t := range results {
		response[i] = toResponse(t)
	}

	return c.JSON(response)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return errorResponse(c, err)
	}

	var req UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	if err := h.svc.Update(c.Context(), transcription.UpdateTranscription{
		IDs:         []uint64{uint64(id)},
		Content:     req.Content,
		Version:     req.Version,
		SubmittedAt: req.SubmittedAt,
	}); err != nil {
		return errorResponse(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return errorResponse(c, err)
	}

	if err := h.svc.Delete(c.Context(), []uint64{uint64(id)}); err != nil {
		return errorResponse(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func errorResponse(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}
	return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})
}
