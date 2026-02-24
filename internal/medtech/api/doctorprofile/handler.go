package doctorprofile

import (
	"errors"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/doctorprofile"
)

type Handler struct {
	svc *doctorprofile.Service
}

func NewHandler(svc *doctorprofile.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Request / Response types ---

type CreateRequest struct {
	UserID         uint64      `json:"user_id"`
	OrganizationID null.Uint64 `json:"organization_id"`
	Specialty      null.String `json:"specialty"`
	LicenseNumber  null.String `json:"license_number"`
	NPINumber      null.String `json:"npi_number"`
}

type UpdateRequest struct {
	OrganizationID null.Uint64 `json:"organization_id"`
	Specialty      null.String `json:"specialty"`
	LicenseNumber  null.String `json:"license_number"`
	NPINumber      null.String `json:"npi_number"`
}

type DoctorProfileResponse struct {
	ID             uint64 `json:"id"`
	UserID         uint64 `json:"user_id"`
	OrganizationID uint64 `json:"organization_id,omitempty"`
	Specialty      string `json:"specialty,omitempty"`
	LicenseNumber  string `json:"license_number,omitempty"`
	NPINumber      string `json:"npi_number,omitempty"`
}

func toResponse(d *domainmodels.DoctorProfile) DoctorProfileResponse {
	r := DoctorProfileResponse{
		ID:     d.ID,
		UserID: d.UserID,
	}
	if d.OrganizationID.Valid {
		r.OrganizationID = d.OrganizationID.Uint64
	}
	if d.Specialty.Valid {
		r.Specialty = d.Specialty.String
	}
	if d.LicenseNumber.Valid {
		r.LicenseNumber = d.LicenseNumber.String
	}
	if d.NPINumber.Valid {
		r.NPINumber = d.NPINumber.String
	}
	return r
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, err)
	}

	result, err := h.svc.Create(c.Context(), doctorprofile.CreateInput{
		UserID:         req.UserID,
		OrganizationID: req.OrganizationID,
		Specialty:      req.Specialty,
		LicenseNumber:  req.LicenseNumber,
		NPINumber:      req.NPINumber,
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

	result, err := h.svc.Get(c.Context(), doctorprofile.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return errorResponse(c, err)
	}

	return c.JSON(toResponse(result))
}

func (h *Handler) List(c *fiber.Ctx) error {
	results, err := h.svc.List(c.Context(), doctorprofile.Filter{})
	if err != nil {
		return errorResponse(c, err)
	}

	response := make([]DoctorProfileResponse, len(results))
	for i, d := range results {
		response[i] = toResponse(d)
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

	if err := h.svc.Update(c.Context(), doctorprofile.UpdateDoctorProfile{
		IDs:            []uint64{uint64(id)},
		OrganizationID: req.OrganizationID,
		Specialty:      req.Specialty,
		LicenseNumber:  req.LicenseNumber,
		NPINumber:      req.NPINumber,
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
