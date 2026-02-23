package user

import (
	"errors"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
)

type Handler struct {
	svc *user.Service
}

func NewHandler(svc *user.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	Email     string      `json:"email"`
	Password  string      `json:"password"`
	FirstName string      `json:"first_name"`
	LastName  string      `json:"last_name"`
	Role      string      `json:"role"`
	Phone     null.String `json:"phone"`
}

type UpdateRequest struct {
	FirstName null.String `json:"first_name"`
	LastName  null.String `json:"last_name"`
	Role      null.String `json:"role"`
	Status    null.String `json:"status"`
	Phone     null.String `json:"phone"`
}

type UserResponse struct {
	ID        uint64 `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	Phone     string `json:"phone,omitempty"`
}

func toResponse(u *domainmodels.User) UserResponse {
	r := UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Role:      string(u.Role),
		Status:    string(u.Status),
	}
	if u.Phone.Valid {
		r.Phone = u.Phone.String
	}
	return r
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), user.CreateInput{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      domainmodels.UserRole(req.Role),
		Phone:     req.Phone,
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

	result, err := h.svc.Get(c.Context(), user.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), user.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]UserResponse, len(results))
	for i, u := range results {
		response[i] = toResponse(u)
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

	if err := h.svc.Update(c.Context(), user.UpdateUser{
		IDs:       []uint64{uint64(id)},
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      req.Role,
		Status:    req.Status,
		Phone:     req.Phone,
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
