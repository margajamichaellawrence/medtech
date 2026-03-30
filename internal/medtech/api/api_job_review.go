package api

import (
	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/jobreview"
)

// --- Request / Response types ---

type ReqCreateJobReview struct {
	JobID           uint64      `json:"job_id"`
	ReviewerID      uint64      `json:"reviewer_id"`
	TranscriptionID uint64      `json:"transcription_id"`
	Status          string      `json:"status"`
	Comments        null.String `json:"comments"`
}

type ReqUpdateJobReview struct {
	Status   null.String `json:"status"`
	Comments null.String `json:"comments"`
}

type JobReviewResponse struct {
	ID              uint64 `json:"id"`
	JobID           uint64 `json:"job_id"`
	ReviewerID      uint64 `json:"reviewer_id"`
	TranscriptionID uint64 `json:"transcription_id"`
	Status          string `json:"status"`
	Comments        string `json:"comments,omitempty"`
}

func toJobReviewResponse(r *domainmodels.JobReview) JobReviewResponse {
	resp := JobReviewResponse{
		ID:              r.ID,
		JobID:           r.JobID,
		ReviewerID:      r.ReviewerID,
		TranscriptionID: r.TranscriptionID,
		Status:          string(r.Status),
	}
	if r.Comments.Valid {
		resp.Comments = r.Comments.String
	}
	return resp
}

// --- Handlers ---

func (m *Mux) createJobReview(c *fiber.Ctx) error {
	var req ReqCreateJobReview
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizJobReview.Create(c.Context(), jobreview.CreateInput{
		JobID:           req.JobID,
		ReviewerID:      req.ReviewerID,
		TranscriptionID: req.TranscriptionID,
		Status:          domainmodels.ReviewStatus(req.Status),
		Comments:        req.Comments,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toJobReviewResponse(result), nil)
}

func (m *Mux) getJobReview(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizJobReview.Get(c.Context(), jobreview.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toJobReviewResponse(result), nil)
}

func (m *Mux) listJobReviews(c *fiber.Ctx) error {
	results, err := m.bizJobReview.List(c.Context(), jobreview.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]JobReviewResponse, len(results))
	for i, r := range results {
		response[i] = toJobReviewResponse(r)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateJobReview(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateJobReview
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizJobReview.Update(c.Context(), jobreview.UpdateJobReview{
		IDs:      []uint64{uint64(id)},
		Status:   req.Status,
		Comments: req.Comments,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteJobReview(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizJobReview.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
