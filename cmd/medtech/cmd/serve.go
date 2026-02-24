package cmd

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/spf13/cobra"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/api"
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

		c := newContainer(db)

		app := fiber.New()

		api.RegisterRoutes(app,
			c.userHandler,
			c.orgHandler,
			c.jobHandler,
			c.dpHandler,
			c.mpHandler,
			c.jrHandler,
			c.msgHandler,
			c.payHandler,
			c.txHandler,
			c.alHandler,
		)

		return app.Listen(":" + cfg.Port)
	},
}
