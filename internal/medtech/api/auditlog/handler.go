package auditlog

import (
	"errors"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
)

type Handler struct {
	svc *auditlog.Service
}

func NewHandler(svc *auditlog.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	UserID       null.Uint64    `json:"user_id"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   null.Uint64    `json:"resource_id"`
	IPAddress    null.String    `json:"ip_address"`
	Details      map[string]any `json:"details"`
}

type AuditLogResponse struct {
	ID           uint64         `json:"id"`
	UserID       uint64         `json:"user_id,omitempty"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   uint64         `json:"resource_id,omitempty"`
	IPAddress    string         `json:"ip_address,omitempty"`
	Details      map[string]any `json:"details,omitempty"`
}

func toResponse(a *domainmodels.AuditLog) AuditLogResponse {
	r := AuditLogResponse{
		ID:           a.ID,
		Action:       a.Action,
		ResourceType: a.ResourceType,
		Details:      a.Details,
	}
	if a.UserID.Valid {
		r.UserID = a.UserID.Uint64
	}
	if a.ResourceID.Valid {
		r.ResourceID = a.ResourceID.Uint64
	}
	if a.IPAddress.Valid {
		r.IPAddress = a.IPAddress.String
	}
	return r
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), auditlog.CreateInput{
		UserID:       req.UserID,
		Action:       req.Action,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		IPAddress:    req.IPAddress,
		Details:      req.Details,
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

	result, err := h.svc.Get(c.Context(), auditlog.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), auditlog.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]AuditLogResponse, len(results))
	for i, a := range results {
		response[i] = toResponse(a)
	}

	return c.JSON(response)
}

func errorResponse(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}
	return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})
}
