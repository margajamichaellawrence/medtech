package testsuite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
)

const (
	dbUser = "root"
	dbPass = "password"
)

// Suite holds the testcontainers MySQL container connection info.
// Start it once in TestMain and share across all tests in the package.
type Suite struct {
	host string
	port string
}

// New spins up a MySQL container and returns a Suite and a cleanup func.
// Call cleanup in TestMain via defer.
func New(ctx context.Context) (*Suite, func(), error) {
	container, err := tcmysql.Run(ctx, "mysql:8.0",
		tcmysql.WithDatabase("test"),
		tcmysql.WithUsername(dbUser),
		tcmysql.WithPassword(dbPass),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("starting mysql container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("getting container host: %w", err)
	}

	port, err := container.MappedPort(ctx, "3306")
	if err != nil {
		return nil, nil, fmt.Errorf("getting container port: %w", err)
	}

	cleanup := func() {
		container.Terminate(ctx)
	}

	return &Suite{
		host: host,
		port: port.Port(),
	}, cleanup, nil
}

// UseDB creates a fresh ephemeral database, runs all migrations on it,
// and returns a *sql.DB pointed at it. The database is dropped when the test ends.
func (s *Suite) UseDB(t *testing.T) *sql.DB {
	t.Helper()

	dbName := "db_" + strings.ReplaceAll(uuid.New().String(), "-", "")
	adminDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?parseTime=true&multiStatements=true", dbUser, dbPass, s.host, s.port)

	adminDB, err := sql.Open("mysql", adminDSN)
	if err != nil {
		t.Fatalf("opening admin connection: %v", err)
	}
	defer adminDB.Close()

	if _, err := adminDB.Exec("CREATE DATABASE " + dbName); err != nil {
		t.Fatalf("creating test database: %v", err)
	}

	if err := runMigrations(s.host, s.port, dbName, t); err != nil {
		t.Fatalf("running migrations: %v", err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", dbUser, dbPass, s.host, s.port, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("opening test db: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Fatalf("pinging test db: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
		dropDB, err := sql.Open("mysql", adminDSN)
		if err == nil {
			defer dropDB.Close()
			dropDB.Exec("DROP DATABASE " + dbName)
		}
	})

	return db
}

func runMigrations(host, port, dbName string, t *testing.T) error {
	t.Helper()

	root := findProjectRoot(t)
	migrationDir := filepath.Join(root, "migration")

	entries, err := os.ReadDir(migrationDir)
	if err != nil {
		return fmt.Errorf("reading migration dir: %w", err)
	}

	var upFiles []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".up.sql") {
			upFiles = append(upFiles, filepath.Join(migrationDir, entry.Name()))
		}
	}
	sort.Strings(upFiles)

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true", dbUser, dbPass, host, port, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("opening migration connection: %w", err)
	}
	defer db.Close()

	for _, f := range upFiles {
		content, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("reading %s: %w", f, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("running %s: %w", f, err)
		}
	}

	return nil
}

func findProjectRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getting working directory: %v", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find project root")
		}
		dir = parent
	}
}
