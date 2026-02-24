package medtechprofile

import (
	"errors"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/medtechprofile"
)

type Handler struct {
	svc *medtechprofile.Service
}

func NewHandler(svc *medtechprofile.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	UserID        uint64   `json:"user_id"`
	RatePerMinute float64  `json:"rate_per_minute"`
	Specialties   []string `json:"specialties"`
	Availability  string   `json:"availability"`
}

type UpdateRequest struct {
	RatePerMinute null.Float64 `json:"rate_per_minute"`
	Specialties   []string     `json:"specialties"`
	Availability  null.String  `json:"availability"`
}

type MedtechProfileResponse struct {
	ID            uint64   `json:"id"`
	UserID        uint64   `json:"user_id"`
	RatePerMinute float64  `json:"rate_per_minute"`
	Specialties   []string `json:"specialties"`
	Availability  string   `json:"availability"`
}

func toResponse(m *domainmodels.MedtechProfile) MedtechProfileResponse {
	specialties := m.Specialties
	if specialties == nil {
		specialties = []string{}
	}
	return MedtechProfileResponse{
		ID:            m.ID,
		UserID:        m.UserID,
		RatePerMinute: m.RatePerMinute,
		Specialties:   specialties,
		Availability:  string(m.Availability),
	}
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), medtechprofile.CreateInput{
		UserID:        req.UserID,
		RatePerMinute: req.RatePerMinute,
		Specialties:   req.Specialties,
		Availability:  domainmodels.Availability(req.Availability),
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

	result, err := h.svc.Get(c.Context(), medtechprofile.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), medtechprofile.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]MedtechProfileResponse, len(results))
	for i, m := range results {
		response[i] = toResponse(m)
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

	if err := h.svc.Update(c.Context(), medtechprofile.UpdateMedtechProfile{
		IDs:           []uint64{uint64(id)},
		RatePerMinute: req.RatePerMinute,
		Specialties:   req.Specialties,
		Availability:  req.Availability,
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
