package testdb

import (
	"context"
	"errors"
	"fmt"
	"subscriptionaggregator/db/migrations"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func runMigration(dsn string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("iofs source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		return fmt.Errorf("migrate init: %w", err)
	}
	defer func() {
		_, _ = m.Close()
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}

	return nil
}

func NewPool(ctx context.Context) (*pgxpool.Pool, func(), error) {
	pgC, err := postgres.Run(ctx, "postgres:18-alpine",
		postgres.WithDatabase("test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("5432/tcp").WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("postgres.Run failed: %w", err)
	}

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = pgC.Terminate(ctx)
		return nil, nil, fmt.Errorf("pgC.ConnectionString failed: %w", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		_ = pgC.Terminate(ctx)
		return nil, nil, fmt.Errorf("pgxpool.New failed: %w", err)
	}

	err = runMigration(dsn)
	if err != nil {
		pool.Close()
		_ = pgC.Terminate(ctx)
		return nil, nil, fmt.Errorf("runMigration fail: %w", err)
	}

	cleanup := func() {
		pool.Close()
		_ = pgC.Terminate(ctx)
	}

	return pool, cleanup, nil
}
