package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/api"
	"github.com/lucas-codes-git/gta-live/internal/config"
	"github.com/lucas-codes-git/gta-live/internal/feed"
	"github.com/lucas-codes-git/gta-live/internal/feed/adsb"
	"github.com/lucas-codes-git/gta-live/internal/feed/miway"
	"github.com/lucas-codes-git/gta-live/internal/feed/ttc"
	"github.com/lucas-codes-git/gta-live/internal/model"
	"github.com/lucas-codes-git/gta-live/internal/state"
	"github.com/lucas-codes-git/gta-live/web"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	if err := run(logger); err != nil {
		logger.Error("GTA Live stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) (runErr error) {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}

	logger.Info("GTA Live configured", "port", cfg.Port)

	client := adsb.AdsbClient()
	var store state.Store

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	mux.HandleFunc("GET /api/vehicles", api.VehiclesHandler(&store, logger))
	mux.HandleFunc("GET /api/sources", api.SourcesHandler(&store, logger))
	frontend, err := web.Handler()
	if err != nil {
		return fmt.Errorf("loading frontend: %w", err)
	}
	mux.Handle("GET /", frontend)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Buffered so the server can report its result while polling is in progress.
	serverErrors := make(chan error, 1)
	serverDone := make(chan struct{})
	logger.Info("Starting HTTP server", "address", server.Addr)
	go func() {
		defer close(serverDone)
		serverErrors <- server.ListenAndServe()
	}()

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("shutting down HTTP server: %w", err))
			if err := server.Close(); err != nil {
				runErr = errors.Join(runErr, fmt.Errorf("closing HTTP server: %w", err))
			}
		}
		<-serverDone
	}()

	var workers sync.WaitGroup
	defer func() {
		stop()
		workers.Wait()
	}()
	start := func(source string, interval time.Duration, fetch feed.FetchFunc) {
		workers.Go(func() { feed.Poll(ctx, source, interval, fetch, &store, logger) })
	}
	start("adsb", 20*time.Second, func(ctx context.Context) ([]model.Vehicle, string, error) {
		data, err := client.Fetch(ctx)
		if err != nil {
			return nil, "", err
		}
		vehicles, stats := adsb.Normalize(data)
		warning := ""
		if stats.Skipped > 0 {
			warning = fmt.Sprintf("Skipped %d invalid or duplicate aircraft records.", stats.Skipped)
		}
		if stats.InvalidFields > 0 {
			warning = strings.TrimSpace(fmt.Sprintf("%s Ignored %d invalid or unavailable aircraft metadata values.", warning, stats.InvalidFields))
		}
		if len(data) > 0 && len(vehicles) == 0 {
			return nil, warning, fmt.Errorf("aircraft response contains no usable positions")
		}
		return vehicles, warning, nil
	})
	start("ttc", 20*time.Second, ttc.NewSource().Fetch)
	start("miway", 20*time.Second, miway.NewSource().Fetch)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serving HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
		return nil
	}
}
