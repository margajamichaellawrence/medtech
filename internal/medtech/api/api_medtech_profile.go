package api

import (
	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/medtechprofile"
)

// --- Request / Response types ---

type ReqCreateMedtechProfile struct {
	UserID        uint64   `json:"user_id"`
	RatePerMinute float64  `json:"rate_per_minute"`
	Specialties   []string `json:"specialties"`
	Availability  string   `json:"availability"`
}

type ReqUpdateMedtechProfile struct {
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

func toMedtechProfileResponse(mp *domainmodels.MedtechProfile) MedtechProfileResponse {
	specialties := mp.Specialties
	if specialties == nil {
		specialties = []string{}
	}
	return MedtechProfileResponse{
		ID:            mp.ID,
		UserID:        mp.UserID,
		RatePerMinute: mp.RatePerMinute,
		Specialties:   specialties,
		Availability:  string(mp.Availability),
	}
}

// --- Handlers ---

func (m *Mux) createMedtechProfile(c *fiber.Ctx) error {
	var req ReqCreateMedtechProfile
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizMedtechProfile.Create(c.Context(), medtechprofile.CreateInput{
		UserID:        req.UserID,
		RatePerMinute: req.RatePerMinute,
		Specialties:   req.Specialties,
		Availability:  domainmodels.Availability(req.Availability),
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toMedtechProfileResponse(result), nil)
}

func (m *Mux) getMedtechProfile(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizMedtechProfile.Get(c.Context(), medtechprofile.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toMedtechProfileResponse(result), nil)
}

func (m *Mux) listMedtechProfiles(c *fiber.Ctx) error {
	results, err := m.bizMedtechProfile.List(c.Context(), medtechprofile.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]MedtechProfileResponse, len(results))
	for i, mp := range results {
		response[i] = toMedtechProfileResponse(mp)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateMedtechProfile(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateMedtechProfile
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizMedtechProfile.Update(c.Context(), medtechprofile.UpdateMedtechProfile{
		IDs:           []uint64{uint64(id)},
		RatePerMinute: req.RatePerMinute,
		Specialties:   req.Specialties,
		Availability:  req.Availability,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteMedtechProfile(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizMedtechProfile.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
