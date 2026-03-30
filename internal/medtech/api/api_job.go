package api

import (
	"time"

	"github.com/aarondl/null/v8"
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/job"
)

// --- Request / Response types ---

type ReqCreateJob struct {
	DoctorID        uint64      `json:"doctor_id"`
	MedtechID       null.Uint64 `json:"medtech_id"`
	Title           string      `json:"title"`
	AudioFileURL    null.String `json:"audio_file_url"`
	NotesFileURL    null.String `json:"notes_file_url"`
	Priority        string      `json:"priority"`
	DueDate         null.Time   `json:"due_date"`
	DurationSeconds null.Uint   `json:"duration_seconds"`
}

type ReqUpdateJob struct {
	MedtechID       null.Uint64 `json:"medtech_id"`
	Title           null.String `json:"title"`
	AudioFileURL    null.String `json:"audio_file_url"`
	NotesFileURL    null.String `json:"notes_file_url"`
	Status          null.String `json:"status"`
	Priority        null.String `json:"priority"`
	DueDate         null.Time   `json:"due_date"`
	DurationSeconds null.Uint   `json:"duration_seconds"`
}

type JobResponse struct {
	ID              uint64     `json:"id"`
	DoctorID        uint64     `json:"doctor_id"`
	MedtechID       uint64     `json:"medtech_id,omitempty"`
	Title           string     `json:"title"`
	AudioFileURL    string     `json:"audio_file_url,omitempty"`
	NotesFileURL    string     `json:"notes_file_url,omitempty"`
	Status          string     `json:"status"`
	Priority        string     `json:"priority"`
	DueDate         *time.Time `json:"due_date,omitempty"`
	DurationSeconds uint       `json:"duration_seconds,omitempty"`
}

func toJobResponse(j *domainmodels.Job) JobResponse {
	r := JobResponse{
		ID:       j.ID,
		DoctorID: j.DoctorID,
		Title:    j.Title,
		Status:   string(j.Status),
		Priority: string(j.Priority),
	}
	if j.MedtechID.Valid {
		r.MedtechID = j.MedtechID.Uint64
	}
	if j.AudioFileURL.Valid {
		r.AudioFileURL = j.AudioFileURL.String
	}
	if j.NotesFileURL.Valid {
		r.NotesFileURL = j.NotesFileURL.String
	}
	if j.DueDate.Valid {
		r.DueDate = &j.DueDate.Time
	}
	if j.DurationSeconds.Valid {
		r.DurationSeconds = j.DurationSeconds.Uint
	}
	return r
}

// --- Handlers ---

func (m *Mux) createJob(c *fiber.Ctx) error {
	var req ReqCreateJob
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	result, err := m.bizJob.Create(c.Context(), job.CreateInput{
		DoctorID:        req.DoctorID,
		MedtechID:       req.MedtechID,
		Title:           req.Title,
		AudioFileURL:    req.AudioFileURL,
		NotesFileURL:    req.NotesFileURL,
		Priority:        domainmodels.JobPriority(req.Priority),
		DueDate:         req.DueDate,
		DurationSeconds: req.DurationSeconds,
	})
	if err != nil {
		return m.responder.HandleCreated(c, nil, err)
	}

	return m.responder.HandleCreated(c, toJobResponse(result), nil)
}

func (m *Mux) getJob(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	result, err := m.bizJob.Get(c.Context(), job.Filter{IDs: []uint64{uint64(id)}})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	return m.responder.Handle(c, toJobResponse(result), nil)
}

func (m *Mux) listJobs(c *fiber.Ctx) error {
	results, err := m.bizJob.List(c.Context(), job.Filter{})
	if err != nil {
		return m.responder.Handle(c, nil, err)
	}

	response := make([]JobResponse, len(results))
	for i, j := range results {
		response[i] = toJobResponse(j)
	}

	return m.responder.Handle(c, response, nil)
}

func (m *Mux) updateJob(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	var req ReqUpdateJob
	if err := c.BodyParser(&req); err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizJob.Update(c.Context(), job.UpdateJob{
		IDs:             []uint64{uint64(id)},
		MedtechID:       req.MedtechID,
		Title:           req.Title,
		AudioFileURL:    req.AudioFileURL,
		NotesFileURL:    req.NotesFileURL,
		Status:          req.Status,
		Priority:        req.Priority,
		DueDate:         req.DueDate,
		DurationSeconds: req.DurationSeconds,
	})

	return m.responder.HandleNoContent(c, err)
}

func (m *Mux) deleteJob(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return m.responder.HandleNoContent(c, err)
	}

	err = m.bizJob.Delete(c.Context(), []uint64{uint64(id)})

	return m.responder.HandleNoContent(c, err)
}
