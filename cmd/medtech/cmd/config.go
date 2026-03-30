package cmd

import "os"

type config struct {
	DatabaseDSN string
	Port        string
	JWTSecret   string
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

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-me-in-production"
	}

	return config{
		DatabaseDSN: dsn,
		Port:        port,
		JWTSecret:   jwtSecret,
	}
}
