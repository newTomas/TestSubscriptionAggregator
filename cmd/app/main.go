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
	"subscriptionaggregator/db/migrations"
	"subscriptionaggregator/internal/adapter/repository"
	"subscriptionaggregator/internal/config"
	httpController "subscriptionaggregator/internal/controller/http"
	"subscriptionaggregator/internal/subscription"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupLogger(levelStr string) (*slog.Logger, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(levelStr)); err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", levelStr, err)
	}

	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}) //nolint:exhaustruct
	logger := slog.New(h)
	slog.SetDefault(logger)
	return logger, nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if _, err := setupLogger(cfg.Log.Level); err != nil {
		log.Fatalf("setupLogger: %v", err)
	}

	pool, err := pgxpool.New(ctx, cfg.DB.URL)
	if err != nil {
		log.Fatalf("pgxpool.New: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("pool.Ping: %v", err)
	}

	if err := migrations.Up(cfg.DB.URL); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	subscriptionRepo := repository.New(pool)

	subscriptionUCs := subscription.NewUsecases(subscriptionRepo)

	router := httpController.Router(subscriptionUCs, pool)
	server := &http.Server{ //nolint:exhaustruct
		Addr:              fmt.Sprintf("0.0.0.0:%d", cfg.HTTP.Port),
		Handler:           router,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listen and serve", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("Shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
