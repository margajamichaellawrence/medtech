package payment

import (
	"errors"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/payment"
)

type Handler struct {
	svc *payment.Service
}

func NewHandler(svc *payment.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	JobID     uint64  `json:"job_id"`
	MedtechID uint64  `json:"medtech_id"`
	Amount    float64 `json:"amount"`
}

type UpdateRequest struct {
	Amount null.Float64 `json:"amount"`
	Status null.String  `json:"status"`
	PaidAt null.Time    `json:"paid_at"`
}

type PaymentResponse struct {
	ID        uint64     `json:"id"`
	JobID     uint64     `json:"job_id"`
	MedtechID uint64     `json:"medtech_id"`
	Amount    float64    `json:"amount"`
	Status    string     `json:"status"`
	PaidAt    *time.Time `json:"paid_at,omitempty"`
}

func toResponse(p *domainmodels.Payment) PaymentResponse {
	r := PaymentResponse{
		ID:        p.ID,
		JobID:     p.JobID,
		MedtechID: p.MedtechID,
		Amount:    p.Amount,
		Status:    string(p.Status),
	}
	if p.PaidAt.Valid {
		r.PaidAt = &p.PaidAt.Time
	}
	return r
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), payment.CreateInput{
		JobID:     req.JobID,
		MedtechID: req.MedtechID,
		Amount:    req.Amount,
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

	result, err := h.svc.Get(c.Context(), payment.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), payment.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]PaymentResponse, len(results))
	for i, p := range results {
		response[i] = toResponse(p)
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

	if err := h.svc.Update(c.Context(), payment.UpdatePayment{
		IDs:    []uint64{uint64(id)},
		Amount: req.Amount,
		Status: req.Status,
		PaidAt: req.PaidAt,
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
