package cmd

import "os"

type config struct {
	DatabaseDSN string
	Port        string
}

func loadConfig() config {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "root:password@tcp(localhost:3306)/medtech?parseTime=true"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return config{
		DatabaseDSN: dsn,
		Port:        port,
	}
}
