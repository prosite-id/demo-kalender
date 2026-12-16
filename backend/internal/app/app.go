// Package app wires the layers together and runs the HTTP server until it receives a stop signal.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prosite-id/demo-kalender/backend/config"
	"github.com/prosite-id/demo-kalender/backend/internal/controller/restapi"
	"github.com/prosite-id/demo-kalender/backend/internal/repo/memory"
	"github.com/prosite-id/demo-kalender/backend/internal/usecase"
)

const shutdownTimeout = 10 * time.Second

// Run serves the REST API until SIGINT or SIGTERM, then shuts down gracefully.
func Run(cfg *config.Config) error {
	events := usecase.NewEventService(memory.NewEvents(), time.Now)
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:           restapi.NewRouter(events),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("app - Run - ListenAndServe: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("app - Run - Shutdown: %w", err)
	}
	return nil
}
