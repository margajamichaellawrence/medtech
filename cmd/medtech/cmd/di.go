package cmd

import (
	"database/sql"

	apiuser "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/user"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
)

type container struct {
	userHandler *apiuser.Handler
}

func newContainer(db *sql.DB) *container {
	userSvc := user.NewService(db)

	return &container{
		userHandler: apiuser.NewHandler(userSvc),
	}
}
