package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeMigrationRunner struct {
	upErr        error
	downErr      error
	versionErr   error
	forceErr     error
	version      uint
	dirty        bool
	upCalls      int
	downCalls    int
	versionCalls int
	forceCalls   int
	forcedValue  int
}

func (f *fakeMigrationRunner) Up() error {
	f.upCalls++
	return f.upErr
}

func (f *fakeMigrationRunner) Down() error {
	f.downCalls++
	return f.downErr
}

func (f *fakeMigrationRunner) Version() (uint, bool, error) {
	f.versionCalls++
	return f.version, f.dirty, f.versionErr
}

func (f *fakeMigrationRunner) Force(version int) error {
	f.forceCalls++
	f.forcedValue = version
	return f.forceErr
}

func withTestDependencies(t *testing.T) {
	t.Helper()

	originalLoadEnvFn := loadEnvFn
	originalGetwdFn := getwdFn
	originalNewMigrationRunnerFn := newMigrationRunnerFn
	originalCreateMigrationFn := createMigrationFn
	originalRunCreateMigrationCommandFn := runCreateMigrationCommandFn

	t.Cleanup(func() {
		loadEnvFn = originalLoadEnvFn
		getwdFn = originalGetwdFn
		newMigrationRunnerFn = originalNewMigrationRunnerFn
		createMigrationFn = originalCreateMigrationFn
		runCreateMigrationCommandFn = originalRunCreateMigrationCommandFn
	})
}

func TestConfigDSN(t *testing.T) {
	cfg := Config{
		DBName: "finances",
	}

	require.Equal(t, "finances", cfg.DSN())
}

func TestConfigValidate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		cfg := Config{
			DBName: "finances",
		}

		require.NoError(t, cfg.Validate())
	})

	t.Run("missing field", func(t *testing.T) {
		cfg := Config{}

		require.Error(t, cfg.Validate())
	})
}

func TestLoadEnv(t *testing.T) {
	t.Setenv("DB_NAME", "budget")

	cfg, err := loadEnv()
	require.NoError(t, err)
	require.Equal(t, Config{
		DBName: "budget",
	}, cfg)
}

func TestRunNoArgsPrintsHelp(t *testing.T) {
	withTestDependencies(t)

	var out bytes.Buffer

	require.NoError(t, run(nil, &out))
	require.Contains(t, out.String(), "Usage: migrate [command]")
	require.Contains(t, out.String(), "force <version>")
}

func TestRunCreateCommandDelegates(t *testing.T) {
	withTestDependencies(t)

	getwdFn = func() (string, error) {
		return "/workspace", nil
	}

	var (
		calledName string
		calledPath string
	)
	createMigrationFn = func(name, path string) error {
		calledName = name
		calledPath = path
		return nil
	}

	var out bytes.Buffer

	require.NoError(t, run([]string{"create", "initial_schema"}, &out))
	require.Equal(t, "initial_schema", calledName)
	require.Equal(t, "/workspace/migrations", calledPath)
	require.Contains(t, out.String(), "Creating new migration with name 'initial_schema'...")
}

func TestRunUnknownCommandPrintsHelp(t *testing.T) {
	withTestDependencies(t)

	var out bytes.Buffer

	require.NoError(t, run([]string{"something-else"}, &out))
	require.Contains(t, out.String(), "Unknown command: something-else")
	require.Contains(t, out.String(), "Commands:")
}

func TestRunUpCommandUsesRunner(t *testing.T) {
	withTestDependencies(t)

	loadEnvFn = func() (Config, error) {
		return Config{
			DBName: "finances",
		}, nil
	}
	getwdFn = func() (string, error) {
		return "/workspace", nil
	}

	runner := &fakeMigrationRunner{}
	cleanupCalls := 0
	newMigrationRunnerFn = func(cfg Config, cwd string) (migrationRunner, func(), error) {
		require.Equal(t, "finances", cfg.DBName)
		require.Equal(t, "/workspace", cwd)
		return runner, func() { cleanupCalls++ }, nil
	}

	var out bytes.Buffer

	require.NoError(t, run([]string{"up"}, &out))
	require.Contains(t, out.String(), "Migrating up...")
	require.Equal(t, 1, runner.upCalls)
	require.Equal(t, 1, cleanupCalls)
}

func TestRunStatusCommandUsesRunner(t *testing.T) {
	withTestDependencies(t)

	loadEnvFn = func() (Config, error) {
		return Config{
			DBName: "finances",
		}, nil
	}
	getwdFn = func() (string, error) {
		return "/workspace", nil
	}

	runner := &fakeMigrationRunner{version: 42, dirty: true}
	newMigrationRunnerFn = func(cfg Config, cwd string) (migrationRunner, func(), error) {
		return runner, nil, nil
	}

	var out bytes.Buffer

	require.NoError(t, run([]string{"status"}, &out))
	require.Contains(t, out.String(), "Current migration status:")
	require.Contains(t, out.String(), "Current version: 42, Dirty: true")
	require.Equal(t, 1, runner.versionCalls)
}

func TestRunForceCommandUsesRunner(t *testing.T) {
	withTestDependencies(t)

	loadEnvFn = func() (Config, error) {
		return Config{
			DBName: "finances",
		}, nil
	}
	getwdFn = func() (string, error) {
		return "/workspace", nil
	}

	runner := &fakeMigrationRunner{}
	newMigrationRunnerFn = func(cfg Config, cwd string) (migrationRunner, func(), error) {
		return runner, nil, nil
	}

	var out bytes.Buffer

	require.NoError(t, run([]string{"force", "17"}, &out))
	require.Contains(t, out.String(), "Forcing migration to version 17...")
	require.Equal(t, 1, runner.forceCalls)
	require.Equal(t, 17, runner.forcedValue)
}

func TestRunForceCommandWithoutVersion(t *testing.T) {
	withTestDependencies(t)

	var out bytes.Buffer

	require.NoError(t, run([]string{"force"}, &out))
	require.Contains(t, out.String(), "Error: Missing version argument for force command")
}

func TestForceRejectsInvalidVersion(t *testing.T) {
	var out bytes.Buffer
	runner := &fakeMigrationRunner{}

	err := force(&out, runner, "abc")
	require.Error(t, err)
	require.Contains(t, out.String(), "Error parsing version")
	require.Equal(t, 0, runner.forceCalls)
}

func TestRunCreateCommandMissingName(t *testing.T) {
	withTestDependencies(t)

	var out bytes.Buffer
	called := false
	createMigrationFn = func(name, path string) error {
		called = true
		return nil
	}

	require.NoError(t, run([]string{"create"}, &out))
	require.Contains(t, out.String(), "Error: Missing name argument for create command")
	require.False(t, called)
}

func TestRunUpPropagatesLoadError(t *testing.T) {
	withTestDependencies(t)

	loadEnvFn = func() (Config, error) {
		return Config{}, errors.New("boom")
	}

	var out bytes.Buffer
	err := run([]string{"up"}, &out)
	require.Error(t, err)
	require.Contains(t, out.String(), "Error: boom")
}

func TestRunCreatePropagatesError(t *testing.T) {
	withTestDependencies(t)

	getwdFn = func() (string, error) {
		return "/workspace", nil
	}
	createMigrationFn = func(name, path string) error {
		return errors.New("create failed")
	}

	var out bytes.Buffer
	err := run([]string{"create", "initial_schema"}, &out)
	require.Error(t, err)
	require.Contains(t, out.String(), "Error: create failed")
}

func TestRunUnknownDoesNotNeedDependencies(t *testing.T) {
	withTestDependencies(t)

	loadEnvFn = func() (Config, error) {
		t.Fatal("loadEnv should not be called for unknown commands")
		return Config{}, nil
	}

	var out bytes.Buffer
	require.NoError(t, run([]string{"unknown"}, &out))
	require.True(t, strings.Contains(out.String(), "Unknown command: unknown"))
}
