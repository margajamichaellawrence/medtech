package api

import (
	"time"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/payment"
)

// --- Request / Response types ---

type ReqCreatePayment struct {
	JobID     uint64  `json:"job_id"`
	MedtechID uint64  `json:"medtech_id"`
	Amount    float64 `json:"amount"`
}

type ReqUpdatePayment struct {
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

func toPaymentResponse(p *domainmodels.Payment) PaymentResponse {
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

func (m *Mux) createPayment(c *fiber.Ctx) error {
	var req ReqCreatePayment
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizPayment.Create(c.Context(), payment.CreateInput{
		JobID:     req.JobID,
		MedtechID: req.MedtechID,
		Amount:    req.Amount,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toPaymentResponse(result), nil)
}

func (m *Mux) getPayment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizPayment.Get(c.Context(), payment.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toPaymentResponse(result), nil)
}

func (m *Mux) listPayments(c *fiber.Ctx) error {
	results, err := m.bizPayment.List(c.Context(), payment.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]PaymentResponse, len(results))
	for i, p := range results {
		response[i] = toPaymentResponse(p)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updatePayment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdatePayment
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizPayment.Update(c.Context(), payment.UpdatePayment{
		IDs:    []uint64{uint64(id)},
		Amount: req.Amount,
		Status: req.Status,
		PaidAt: req.PaidAt,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deletePayment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizPayment.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
