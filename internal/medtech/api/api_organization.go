package api

import (
	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/organization"
)

// --- Request / Response types ---

type ReqCreateOrganization struct {
	Name    string      `json:"name"`
	Address null.String `json:"address"`
	Phone   null.String `json:"phone"`
}

type ReqUpdateOrganization struct {
	Name    null.String `json:"name"`
	Address null.String `json:"address"`
	Phone   null.String `json:"phone"`
}

type OrganizationResponse struct {
	ID      uint64 `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address,omitempty"`
	Phone   string `json:"phone,omitempty"`
}

func toOrganizationResponse(o *domainmodels.Organization) OrganizationResponse {
	r := OrganizationResponse{
		ID:   o.ID,
		Name: o.Name,
	}
	if o.Address.Valid {
		r.Address = o.Address.String
	}
	if o.Phone.Valid {
		r.Phone = o.Phone.String
	}
	return r
}

// --- Handlers ---

func (m *Mux) createOrganization(c *fiber.Ctx) error {
	var req ReqCreateOrganization
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizOrganization.Create(c.Context(), organization.CreateInput{
		Name:    req.Name,
		Address: req.Address,
		Phone:   req.Phone,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toOrganizationResponse(result), nil)
}

func (m *Mux) getOrganization(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizOrganization.Get(c.Context(), organization.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toOrganizationResponse(result), nil)
}

func (m *Mux) listOrganizations(c *fiber.Ctx) error {
	results, err := m.bizOrganization.List(c.Context(), organization.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]OrganizationResponse, len(results))
	for i, o := range results {
		response[i] = toOrganizationResponse(o)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateOrganization(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateOrganization
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizOrganization.Update(c.Context(), organization.UpdateOrganization{
		IDs:     []uint64{uint64(id)},
		Name:    req.Name,
		Address: req.Address,
		Phone:   req.Phone,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteOrganization(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizOrganization.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
