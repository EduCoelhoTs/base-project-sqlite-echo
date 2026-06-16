package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/EduCoelhoTs/personal-house-fin-manager/internal/config"
	httpecho "github.com/EduCoelhoTs/personal-house-fin-manager/internal/shared/http"
	"github.com/EduCoelhoTs/personal-house-fin-manager/internal/shared/server"
	"github.com/EduCoelhoTs/personal-house-fin-manager/pkg/database/sqlite"
	"github.com/EduCoelhoTs/personal-house-fin-manager/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal("Server endend with error", err)
	}
}

func run() error {

	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	logger.Setup(cfg.Env)

	db := sqlite.New(cfg.Name)
	if _, err := db.Connect(); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	handler := httpecho.New()

	svr := server.New(handler, cfg.Port)

	ctx, cancelFn := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGINT,
	)
	defer cancelFn()

	go func() {
		if err := svr.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Failed to start server", "error", err)
			cancelFn()
		}
	}()

	<-ctx.Done()

	slog.Info("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	cleanup()
	if err := svr.Stop(shutdownCtx); err != nil {
		return err
	}

	slog.Info("Server stopped gracefully")
	return nil
}

func cleanup() {
	slog.Info("Cleaning up resources...")
	// Perform any necessary cleanup here (e.g., close database connections, flush logs, etc.)
	slog.Info("Cleanup completed")
}
