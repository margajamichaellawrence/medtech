package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/api"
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

func init() {
	rootCmd.AddCommand(serveCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := loadConfig()

		db, err := openDB(cfg.DatabaseDSN)
		if err != nil {
			return fmt.Errorf("connecting to database: %w", err)
		}
		defer db.Close()

		jwtHelper := auth.NewJWT(cfg.JWTSecret, 15*time.Minute, 7*24*time.Hour)

		mux, err := api.New(
			&api.Config{Port: cfg.Port},
			jwtHelper,
			refreshtoken.NewService(db),
			user.NewService(db),
			organization.NewService(db),
			job.NewService(db),
			doctorprofile.NewService(db),
			medtechprofile.NewService(db),
			jobreview.NewService(db),
			message.NewService(db),
			payment.NewService(db),
			transcription.NewService(db),
			auditlog.NewService(db),
		)
		if err != nil {
			return fmt.Errorf("creating api mux: %w", err)
		}

		return mux.Listen()
	},
}
