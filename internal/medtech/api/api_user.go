package api

import (
	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
)

// --- Request / Response types ---

type ReqCreateUser struct {
	Email     string      `json:"email"`
	Password  string      `json:"password"`
	FirstName string      `json:"first_name"`
	LastName  string      `json:"last_name"`
	Role      string      `json:"role"`
	Phone     null.String `json:"phone"`
}

type ReqUpdateUser struct {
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

func toUserResponse(u *domainmodels.User) UserResponse {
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

func (m *Mux) createUser(c *fiber.Ctx) error {
	var req ReqCreateUser
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizUser.Create(c.Context(), user.CreateInput{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      domainmodels.UserRole(req.Role),
		Phone:     req.Phone,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toUserResponse(result), nil)
}

func (m *Mux) getUser(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizUser.Get(c.Context(), user.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toUserResponse(result), nil)
}

func (m *Mux) listUsers(c *fiber.Ctx) error {
	results, err := m.bizUser.List(c.Context(), user.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]UserResponse, len(results))
	for i, u := range results {
		response[i] = toUserResponse(u)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateUser(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateUser
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizUser.Update(c.Context(), user.UpdateUser{
		IDs:       []uint64{uint64(id)},
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      req.Role,
		Status:    req.Status,
		Phone:     req.Phone,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteUser(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizUser.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
