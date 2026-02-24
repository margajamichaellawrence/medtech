package jobreview

import (
	"errors"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/jobreview"
)

type Handler struct {
	svc *jobreview.Service
}

func NewHandler(svc *jobreview.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	JobID           uint64      `json:"job_id"`
	ReviewerID      uint64      `json:"reviewer_id"`
	TranscriptionID uint64      `json:"transcription_id"`
	Status          string      `json:"status"`
	Comments        null.String `json:"comments"`
}

type UpdateRequest struct {
	Status   null.String `json:"status"`
	Comments null.String `json:"comments"`
}

type JobReviewResponse struct {
	ID              uint64 `json:"id"`
	JobID           uint64 `json:"job_id"`
	ReviewerID      uint64 `json:"reviewer_id"`
	TranscriptionID uint64 `json:"transcription_id"`
	Status          string `json:"status"`
	Comments        string `json:"comments,omitempty"`
}

func toResponse(r *domainmodels.JobReview) JobReviewResponse {
	resp := JobReviewResponse{
		ID:              r.ID,
		JobID:           r.JobID,
		ReviewerID:      r.ReviewerID,
		TranscriptionID: r.TranscriptionID,
		Status:          string(r.Status),
	}
	if r.Comments.Valid {
		resp.Comments = r.Comments.String
	}
	return resp
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), jobreview.CreateInput{
		JobID:           req.JobID,
		ReviewerID:      req.ReviewerID,
		TranscriptionID: req.TranscriptionID,
		Status:          domainmodels.ReviewStatus(req.Status),
		Comments:        req.Comments,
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

	result, err := h.svc.Get(c.Context(), jobreview.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), jobreview.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]JobReviewResponse, len(results))
	for i, r := range results {
		response[i] = toResponse(r)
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

	if err := h.svc.Update(c.Context(), jobreview.UpdateJobReview{
		IDs:      []uint64{uint64(id)},
		Status:   req.Status,
		Comments: req.Comments,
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
