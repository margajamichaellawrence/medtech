package api

import (
	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/doctorprofile"
)

// --- Request / Response types ---

type ReqCreateDoctorProfile struct {
	UserID         uint64      `json:"user_id"`
	OrganizationID null.Uint64 `json:"organization_id"`
	Specialty      null.String `json:"specialty"`
	LicenseNumber  null.String `json:"license_number"`
	NPINumber      null.String `json:"npi_number"`
}

type ReqUpdateDoctorProfile struct {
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

func toDoctorProfileResponse(d *domainmodels.DoctorProfile) DoctorProfileResponse {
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

func (m *Mux) createDoctorProfile(c *fiber.Ctx) error {
	var req ReqCreateDoctorProfile
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizDoctorProfile.Create(c.Context(), doctorprofile.CreateInput{
		UserID:         req.UserID,
		OrganizationID: req.OrganizationID,
		Specialty:      req.Specialty,
		LicenseNumber:  req.LicenseNumber,
		NPINumber:      req.NPINumber,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toDoctorProfileResponse(result), nil)
}

func (m *Mux) getDoctorProfile(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizDoctorProfile.Get(c.Context(), doctorprofile.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toDoctorProfileResponse(result), nil)
}

func (m *Mux) listDoctorProfiles(c *fiber.Ctx) error {
	results, err := m.bizDoctorProfile.List(c.Context(), doctorprofile.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]DoctorProfileResponse, len(results))
	for i, d := range results {
		response[i] = toDoctorProfileResponse(d)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateDoctorProfile(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateDoctorProfile
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizDoctorProfile.Update(c.Context(), doctorprofile.UpdateDoctorProfile{
		IDs:            []uint64{uint64(id)},
		OrganizationID: req.OrganizationID,
		Specialty:      req.Specialty,
		LicenseNumber:  req.LicenseNumber,
		NPINumber:      req.NPINumber,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteDoctorProfile(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizDoctorProfile.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
