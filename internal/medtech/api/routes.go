package api

import (
	"github.com/gofiber/fiber/v2"

	apial "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/auditlog"
	apidp "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/doctorprofile"
	apijob "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/job"
	apijr "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/jobreview"
	apimp "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/medtechprofile"
	apimsg "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/message"
	apiorg "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/organization"
	apipay "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/payment"
	apitx "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/transcription"
	apiuser "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/user"
)

func RegisterRoutes(
	app *fiber.App,
	userHandler *apiuser.Handler,
	orgHandler *apiorg.Handler,
	jobHandler *apijob.Handler,
	dpHandler *apidp.Handler,
	mpHandler *apimp.Handler,
	jrHandler *apijr.Handler,
	msgHandler *apimsg.Handler,
	payHandler *apipay.Handler,
	txHandler *apitx.Handler,
	alHandler *apial.Handler,
) {
	users := app.Group("/users")
	users.Post("/", userHandler.Create)
	users.Get("/", userHandler.List)
	users.Get("/:id", userHandler.Get)
	users.Patch("/:id", userHandler.Update)
	users.Delete("/:id", userHandler.Delete)

	orgs := app.Group("/organizations")
	orgs.Post("/", orgHandler.Create)
	orgs.Get("/", orgHandler.List)
	orgs.Get("/:id", orgHandler.Get)
	orgs.Patch("/:id", orgHandler.Update)
	orgs.Delete("/:id", orgHandler.Delete)

	jobs := app.Group("/jobs")
	jobs.Post("/", jobHandler.Create)
	jobs.Get("/", jobHandler.List)
	jobs.Get("/:id", jobHandler.Get)
	jobs.Patch("/:id", jobHandler.Update)
	jobs.Delete("/:id", jobHandler.Delete)

	dp := app.Group("/doctor-profiles")
	dp.Post("/", dpHandler.Create)
	dp.Get("/", dpHandler.List)
	dp.Get("/:id", dpHandler.Get)
	dp.Patch("/:id", dpHandler.Update)
	dp.Delete("/:id", dpHandler.Delete)

	mp := app.Group("/medtech-profiles")
	mp.Post("/", mpHandler.Create)
	mp.Get("/", mpHandler.List)
	mp.Get("/:id", mpHandler.Get)
	mp.Patch("/:id", mpHandler.Update)
	mp.Delete("/:id", mpHandler.Delete)

	jr := app.Group("/job-reviews")
	jr.Post("/", jrHandler.Create)
	jr.Get("/", jrHandler.List)
	jr.Get("/:id", jrHandler.Get)
	jr.Patch("/:id", jrHandler.Update)
	jr.Delete("/:id", jrHandler.Delete)

	msgs := app.Group("/messages")
	msgs.Post("/", msgHandler.Create)
	msgs.Get("/", msgHandler.List)
	msgs.Get("/:id", msgHandler.Get)
	msgs.Patch("/:id", msgHandler.Update)
	msgs.Delete("/:id", msgHandler.Delete)

	pays := app.Group("/payments")
	pays.Post("/", payHandler.Create)
	pays.Get("/", payHandler.List)
	pays.Get("/:id", payHandler.Get)
	pays.Patch("/:id", payHandler.Update)
	pays.Delete("/:id", payHandler.Delete)

	txs := app.Group("/transcriptions")
	txs.Post("/", txHandler.Create)
	txs.Get("/", txHandler.List)
	txs.Get("/:id", txHandler.Get)
	txs.Patch("/:id", txHandler.Update)
	txs.Delete("/:id", txHandler.Delete)

	// audit logs are append-only — no update or delete
	als := app.Group("/audit-logs")
	als.Post("/", alHandler.Create)
	als.Get("/", alHandler.List)
	als.Get("/:id", alHandler.Get)
}
