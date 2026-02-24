package cmd

import (
	"database/sql"

	apial "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/auditlog"
	apidp "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/doctorprofile"
	apijob "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/job"
	apijr "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/jobreview"
	apimsg "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/message"
	apimp "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/medtechprofile"
	apiorg "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/organization"
	apipay "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/payment"
	apitx "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/transcription"
	apiuser "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/user"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/auditlog"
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

type container struct {
	userHandler *apiuser.Handler
	orgHandler  *apiorg.Handler
	jobHandler  *apijob.Handler
	dpHandler   *apidp.Handler
	mpHandler   *apimp.Handler
	jrHandler   *apijr.Handler
	msgHandler  *apimsg.Handler
	payHandler  *apipay.Handler
	txHandler   *apitx.Handler
	alHandler   *apial.Handler
}

func newContainer(db *sql.DB) *container {
	return &container{
		userHandler: apiuser.NewHandler(user.NewService(db)),
		orgHandler:  apiorg.NewHandler(organization.NewService(db)),
		jobHandler:  apijob.NewHandler(job.NewService(db)),
		dpHandler:   apidp.NewHandler(doctorprofile.NewService(db)),
		mpHandler:   apimp.NewHandler(medtechprofile.NewService(db)),
		jrHandler:   apijr.NewHandler(jobreview.NewService(db)),
		msgHandler:  apimsg.NewHandler(message.NewService(db)),
		payHandler:  apipay.NewHandler(payment.NewService(db)),
		txHandler:   apitx.NewHandler(transcription.NewService(db)),
		alHandler:   apial.NewHandler(auditlog.NewService(db)),
	}
}
