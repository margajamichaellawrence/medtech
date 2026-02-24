package job

import (
	"errors"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/job"
)

type Handler struct {
	svc *job.Service
}

func NewHandler(svc *job.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	DoctorID        uint64      `json:"doctor_id"`
	MedtechID       null.Uint64 `json:"medtech_id"`
	Title           string      `json:"title"`
	AudioFileURL    null.String `json:"audio_file_url"`
	NotesFileURL    null.String `json:"notes_file_url"`
	Priority        string      `json:"priority"`
	DueDate         null.Time   `json:"due_date"`
	DurationSeconds null.Uint   `json:"duration_seconds"`
}

type UpdateRequest struct {
	MedtechID       null.Uint64 `json:"medtech_id"`
	Title           null.String `json:"title"`
	AudioFileURL    null.String `json:"audio_file_url"`
	NotesFileURL    null.String `json:"notes_file_url"`
	Status          null.String `json:"status"`
	Priority        null.String `json:"priority"`
	DueDate         null.Time   `json:"due_date"`
	DurationSeconds null.Uint   `json:"duration_seconds"`
}

type JobResponse struct {
	ID              uint64     `json:"id"`
	DoctorID        uint64     `json:"doctor_id"`
	MedtechID       uint64     `json:"medtech_id,omitempty"`
	Title           string     `json:"title"`
	AudioFileURL    string     `json:"audio_file_url,omitempty"`
	NotesFileURL    string     `json:"notes_file_url,omitempty"`
	Status          string     `json:"status"`
	Priority        string     `json:"priority"`
	DueDate         *time.Time `json:"due_date,omitempty"`
	DurationSeconds uint       `json:"duration_seconds,omitempty"`
}

func toResponse(j *domainmodels.Job) JobResponse {
	r := JobResponse{
		ID:       j.ID,
		DoctorID: j.DoctorID,
		Title:    j.Title,
		Status:   string(j.Status),
		Priority: string(j.Priority),
	}
	if j.MedtechID.Valid {
		r.MedtechID = j.MedtechID.Uint64
	}
	if j.AudioFileURL.Valid {
		r.AudioFileURL = j.AudioFileURL.String
	}
	if j.NotesFileURL.Valid {
		r.NotesFileURL = j.NotesFileURL.String
	}
	if j.DueDate.Valid {
		r.DueDate = &j.DueDate.Time
	}
	if j.DurationSeconds.Valid {
		r.DurationSeconds = j.DurationSeconds.Uint
	}
	return r
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), job.CreateInput{
		DoctorID:        req.DoctorID,
		MedtechID:       req.MedtechID,
		Title:           req.Title,
		AudioFileURL:    req.AudioFileURL,
		NotesFileURL:    req.NotesFileURL,
		Priority:        domainmodels.JobPriority(req.Priority),
		DueDate:         req.DueDate,
		DurationSeconds: req.DurationSeconds,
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

	result, err := h.svc.Get(c.Context(), job.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), job.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]JobResponse, len(results))
	for i, j := range results {
		response[i] = toResponse(j)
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

	if err := h.svc.Update(c.Context(), job.UpdateJob{
		IDs:             []uint64{uint64(id)},
		MedtechID:       req.MedtechID,
		Title:           req.Title,
		AudioFileURL:    req.AudioFileURL,
		NotesFileURL:    req.NotesFileURL,
		Status:          req.Status,
		Priority:        req.Priority,
		DueDate:         req.DueDate,
		DurationSeconds: req.DurationSeconds,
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
