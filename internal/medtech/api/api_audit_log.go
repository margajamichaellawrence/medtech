package api

import (
	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
)

// --- Request / Response types ---

type ReqCreateAuditLog struct {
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

func toAuditLogResponse(a *domainmodels.AuditLog) AuditLogResponse {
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

func (m *Mux) createAuditLog(c *fiber.Ctx) error {
	var req ReqCreateAuditLog
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizAuditLog.Create(c.Context(), auditlog.CreateInput{
		UserID:       req.UserID,
		Action:       req.Action,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		IPAddress:    req.IPAddress,
		Details:      req.Details,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toAuditLogResponse(result), nil)
}

func (m *Mux) getAuditLog(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizAuditLog.Get(c.Context(), auditlog.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toAuditLogResponse(result), nil)
}

func (m *Mux) listAuditLogs(c *fiber.Ctx) error {
	results, err := m.bizAuditLog.List(c.Context(), auditlog.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]AuditLogResponse, len(results))
	for i, a := range results {
		response[i] = toAuditLogResponse(a)
	}

	return m.responder.Handle(c, response, nil)
}
