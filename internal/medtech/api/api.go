package api

import (
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/auth"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/refreshtoken"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/doctorprofile"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/job"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/jobreview"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/medtechprofile"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/message"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/organization"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/payment"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/transcription"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
)

type Mux struct {
	app       *fiber.App
	responder *Responder
	cfg       *Config
	jwt       *auth.JWT

	bizRefreshToken   *refreshtoken.Service
	bizUser           *user.Service
	bizOrganization   *organization.Service
	bizJob            *job.Service
	bizDoctorProfile  *doctorprofile.Service
	bizMedtechProfile *medtechprofile.Service
	bizJobReview      *jobreview.Service
	bizMessage        *message.Service
	bizPayment        *payment.Service
	bizTranscription  *transcription.Service
	bizAuditLog       *auditlog.Service
}

func New(
	cfg *Config,
	jwtHelper *auth.JWT,
	bizRefreshToken *refreshtoken.Service,
	bizUser *user.Service,
	bizOrganization *organization.Service,
	bizJob *job.Service,
	bizDoctorProfile *doctorprofile.Service,
	bizMedtechProfile *medtechprofile.Service,
	bizJobReview *jobreview.Service,
	bizMessage *message.Service,
	bizPayment *payment.Service,
	bizTranscription *transcription.Service,
	bizAuditLog *auditlog.Service,
) (*Mux, error) {
	app := fiber.New()

	m := &Mux{
		app:               app,
		responder:         NewResponder(),
		cfg:               cfg,
		jwt:               jwtHelper,
		bizRefreshToken:   bizRefreshToken,
		bizUser:           bizUser,
		bizOrganization:   bizOrganization,
		bizJob:            bizJob,
		bizDoctorProfile:  bizDoctorProfile,
		bizMedtechProfile: bizMedtechProfile,
		bizJobReview:      bizJobReview,
		bizMessage:        bizMessage,
		bizPayment:        bizPayment,
		bizTranscription:  bizTranscription,
		bizAuditLog:       bizAuditLog,
	}

	if err := m.routes(); err != nil {
		return nil, err
	}

	return m, nil
}

func (m *Mux) App() *fiber.App {
	return m.app
}

func (m *Mux) Listen() error {
	return m.app.Listen(":" + m.cfg.Port)
}
