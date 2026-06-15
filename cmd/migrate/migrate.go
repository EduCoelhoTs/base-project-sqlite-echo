// Package main implements the migrate CLI for database migration management.
package main

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// migrationRunner describes the migration operations the command needs.
type migrationRunner interface {
	Up() error
	Down() error
	Version() (uint, bool, error)
	Force(int) error
}

var (
	loadEnvFn            = loadEnv
	getwdFn              = os.Getwd
	newMigrationRunnerFn = func(cfg Config, cwd string) (migrationRunner, func(), error) {
		db, err := sql.Open("sqlite3", cfg.DSN())
		if err != nil {
			return nil, nil, err
		}

		driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
		if err != nil {
			_ = db.Close()
			return nil, nil, err
		}

		migrationsPath := fmt.Sprintf("file://%s/migrations", cwd)

		m, err := migrate.NewWithDatabaseInstance(migrationsPath, "postgres", driver)
		if err != nil {
			_ = db.Close()
			return nil, nil, err
		}

		cleanup := func() {
			_ = db.Close()
		}

		return m, cleanup, nil
	}
	runCreateMigrationCommandFn = func(name, path string) error {
		cmd := exec.Command(
			"migrate",
			"create",
			"-ext", "sql",
			"-dir", path,
			"-seq",
			name,
		)

		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("Error creating migration: %v\n", err)
			return err
		}
		return nil
	}
	createMigrationFn = create
)

// Config stores the database connection settings loaded from the environment.
type Config struct {
	DBName string
}

// DSN builds the SQLite connection string for the configured database.
func (c Config) DSN() string {
	return c.DBName
}

// Validate ensures all required database fields are present.
func (c Config) Validate() error {
	if c.DBName == "" {
		return fmt.Errorf("missing required database configuration")
	}
	return nil
}

// main executes the migrate command using the process arguments.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		panic(err)
	}
}

// run dispatches the CLI command and writes user-facing output to out.
func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		help(out)
		return nil
	}

	switch args[0] {
	case "create":
		if len(args) < 2 {
			fmt.Fprintln(out, "Error: Missing name argument for create command")
			return nil
		}

		cwd, err := getwdFn()
		if err != nil {
			fmt.Fprintf(out, "Error getting working directory: %v\n", err)
			return err
		}

		name := args[1]
		fmt.Fprintf(out, "Creating new migration with name '%s'...\n", name)
		path := fmt.Sprintf("%s/migrations", cwd)
		if err := createMigrationFn(name, path); err != nil {
			fmt.Fprintf(out, "Error: %v\n", err)
			return err
		}
		return nil
	case "up", "down", "status", "force":
		if args[0] == "force" && len(args) < 2 {
			fmt.Fprintln(out, "Error: Missing version argument for force command")
			return nil
		}

		cfg, err := loadEnvFn()
		if err != nil {
			fmt.Fprintf(out, "Error: %v\n", err)
			return err
		}

		cwd, err := getwdFn()
		if err != nil {
			fmt.Fprintf(out, "Error getting working directory: %v\n", err)
			return err
		}

		m, cleanup, err := newMigrationRunnerFn(cfg, cwd)
		if err != nil {
			fmt.Fprintf(out, "Error creating migration instance: %v\n", err)
			return err
		}
		if cleanup != nil {
			defer cleanup()
		}

		switch args[0] {
		case "up":
			fmt.Fprintln(out, "Migrating up...")
			if err := up(out, m); err != nil {
				fmt.Fprintf(out, "Error: %v\n", err)
			}
		case "down":
			fmt.Fprintln(out, "Migrating down...")
			if err := down(out, m); err != nil {
				fmt.Fprintf(out, "Error: %v\n", err)
			}
		case "status":
			fmt.Fprintln(out, "Current migration status:")
			if err := status(out, m); err != nil {
				fmt.Fprintf(out, "Error: %v\n", err)
			}
		case "force":
			fmt.Fprintf(out, "Forcing migration to version %s...\n", args[1])
			if err := force(out, m, args[1]); err != nil {
				fmt.Fprintf(out, "Error: %v\n", err)
			}
		}
		return nil
	default:
		fmt.Fprintf(out, "Unknown command: %s\n", args[0])
		help(out)
		return nil
	}
}

// up applies pending migrations to the latest version.
func up(out io.Writer, m migrationRunner) error {
	err := m.Up()
	if err != nil && err != migrate.ErrNoChange {
		fmt.Fprintf(out, "Error migrating up: %v\n", err)
		return err
	}
	return nil
}

// down rolls back the most recent migration.
func down(out io.Writer, m migrationRunner) error {
	err := m.Down()
	if err != nil && err != migrate.ErrNoChange {
		fmt.Fprintf(out, "Error migrating down: %v\n", err)
		return err
	}
	return nil
}

// status prints the current migration version and dirty state.
func status(out io.Writer, m migrationRunner) error {
	version, dirty, err := m.Version()
	if err != nil {
		fmt.Fprintf(out, "Error getting migration status: %v\n", err)
		return err
	}

	fmt.Fprintf(out, "Current version: %d, Dirty: %t\n", version, dirty)
	return nil
}

// force sets the migration state to the provided version.
func force(out io.Writer, m migrationRunner, version string) error {

	s, err := strconv.Atoi(version)
	if err != nil {
		fmt.Fprintf(out, "Error parsing version: %v\n", err)
		return err
	}

	if err := m.Force(s); err != nil {
		fmt.Fprintf(out, "Error forcing migration version: %v\n", err)
		return err
	}
	return nil
}

// create invokes the external migrate CLI to scaffold a new migration file.
func create(name, path string) error {
	return runCreateMigrationCommandFn(name, path)
}

// help prints the command usage and supported subcommands.
func help(out io.Writer) {
	fmt.Fprintln(out, "Usage: migrate [command]")
	fmt.Fprintln(out, "Commands:")
	fmt.Fprintln(out, "  up       Migrate the database to the latest version")
	fmt.Fprintln(out, "  down     Rollback the last migration")
	fmt.Fprintln(out, "  status   Show the current migration status")
	fmt.Fprintln(out, "  force <version>   Force the migration to a specific version")
}

// loadEnv reads the database configuration from environment variables.
func loadEnv() (Config, error) {
	godotenv.Load()

	cfg := Config{
		DBName: os.Getenv("DB_NAME"),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("Error loading configuration: %v", err)
	}

	return cfg, nil
}
