package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"subscriptionaggregator/internal/domain"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func runMigration(dsn string) error {
	m, err := migrate.New(
		"file://../../../db/migrations",
		dsn,
	)

	if err != nil {
		return err
	}

	return m.Up()
}

func resetAndSeed(t *testing.T, pool *pgxpool.Pool, repo *SubscriptionRepo, subs []domain.Subscription) error {
	t.Helper()
	_, err := pool.Exec(ctx, "TRUNCATE TABLE subscriptions")
	if err != nil {
		return fmt.Errorf("TRUNCATE fail: %w", err)
	}

	for _, sub := range subs {
		err := repo.Create(ctx, sub)

		if err != nil {
			return fmt.Errorf("Create fail: %w", err)
		}
	}

	return nil
}

var pool *pgxpool.Pool
var repo *SubscriptionRepo
var ctx context.Context

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx = context.Background()

	pgC, err := postgres.Run(ctx, "postgres:18-alpine",
		postgres.WithDatabase("test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("5432/tcp").WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "postgres.Run failed: %v", err.Error())
		return 1
	}
	defer func() {
		_ = pgC.Terminate(ctx)
	}()

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "pgC.ConnectionString failed: %v", err.Error())
		return 1
	}

	pool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pgxpool.New failed: %v", err.Error())
		return 1
	}
	defer pool.Close()

	err = runMigration(dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "runMigration fail: %v", err.Error())
		return 1
	}

	repo = New(pool)

	return m.Run()
}

func TestCreate(t *testing.T) {
	err := resetAndSeed(t, pool, repo, []domain.Subscription{})
	if err != nil {
		t.Fatalf("resetAndSeed fail: %v", err.Error())
	}

	endDate := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		caseName string
		wantErr  error
		data     domain.Subscription
	}{
		{
			caseName: "Valid Subscription",
			wantErr:  nil,
			data:     domain.Subscription{ID: uuid.MustParse("019efef3-b4ec-7ecd-9ff5-22abc664ace9"), ServiceName: "Yandex Plus", Price: 400, UserId: uuid.New(), StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: &endDate},
		},
		{
			caseName: "Valid Subscription w/o EndDate",
			wantErr:  nil,
			data:     domain.Subscription{ID: uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"), ServiceName: "Yandex Plus", Price: 400, UserId: uuid.New(), StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: nil},
		},
		{
			caseName: "Invalid Subscription duplicate",
			wantErr:  domain.ErrAlreadyExists,
			data:     domain.Subscription{ID: uuid.MustParse("019efef3-b4ec-7ecd-9ff5-22abc664ace9"), ServiceName: "Yandex Plus", Price: 400, UserId: uuid.New(), StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: nil},
		},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			err := repo.Create(ctx, c.data)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Create(%s) error %v want error = %v", c.caseName, err, c.wantErr)
			}

			if err != nil {
				return
			}

			got, err := repo.Read(ctx, c.data.ID)
			if err != nil {
				t.Fatalf("Read(%s) error %v", c.caseName, err)
			}

			if diff := cmp.Diff(c.data, *got); diff != "" {
				t.Errorf("Create() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRead(t *testing.T) {
	err := resetAndSeed(t, pool, repo, []domain.Subscription{
		{ID: uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"), ServiceName: "Yandex Plus", Price: 400, UserId: uuid.New(), StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: nil},
	})
	if err != nil {
		t.Fatalf("resetAndSeed fail: %v", err.Error())
	}

	cases := []struct {
		caseName string
		wantErr  error
		data     uuid.UUID
	}{
		{
			caseName: "Valid Subscription",
			wantErr:  nil,
			data:     uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"),
		},
		{
			caseName: "Invalid Subscription NotFound",
			wantErr:  domain.ErrNotFound,
			data:     uuid.MustParse("019efef3-b4ec-7ecd-9ff5-22abc664ace9"),
		},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			got, err := repo.Read(ctx, c.data)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Read(%s) error %v want error = %v", c.caseName, err, c.wantErr)
			}

			if err != nil {
				return
			}

			if diff := cmp.Diff(c.data, got.ID); diff != "" {
				t.Errorf("Read() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	err := resetAndSeed(t, pool, repo, []domain.Subscription{
		{ID: uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"), ServiceName: "Yandex Plus", Price: 400, UserId: uuid.New(), StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: nil},
	})
	if err != nil {
		t.Fatalf("resetAndSeed fail: %v", err.Error())
	}

	cases := []struct {
		caseName string
		wantErr  error
		data     domain.Subscription
	}{
		{
			caseName: "Valid Subscription",
			wantErr:  nil,
			data:     domain.Subscription{ID: uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"), ServiceName: "Yandex Minus", Price: 100, UserId: uuid.New(), StartDate: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), EndDate: nil},
		},
		{
			caseName: "Invalid Subscription NotFound",
			wantErr:  domain.ErrNotFound,
			data:     domain.Subscription{ID: uuid.MustParse("019efef3-b4ec-7ecd-9ff5-22abc664ace9"), ServiceName: "Yandex Minus", Price: 100, UserId: uuid.New(), StartDate: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), EndDate: nil},
		},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			err := repo.Update(ctx, c.data)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Update(%s) error %v want error = %v", c.caseName, err, c.wantErr)
			}

			if err != nil {
				return
			}

			got, err := repo.Read(ctx, c.data.ID)
			if err != nil {
				t.Fatalf("Read(%s) error %v", c.caseName, err)
			}

			if diff := cmp.Diff(c.data, *got); diff != "" {
				t.Errorf("Update() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	err := resetAndSeed(t, pool, repo, []domain.Subscription{
		{ID: uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"), ServiceName: "Yandex Plus", Price: 400, UserId: uuid.New(), StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: nil},
	})
	if err != nil {
		t.Fatalf("resetAndSeed fail: %v", err.Error())
	}

	cases := []struct {
		caseName string
		wantErr  error
		data     uuid.UUID
	}{
		{
			caseName: "Valid Subscription",
			wantErr:  nil,
			data:     uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"),
		},
		{
			caseName: "Invalid Subscription NotFound",
			wantErr:  domain.ErrNotFound,
			data:     uuid.MustParse("019efef3-b4ec-7ecd-9ff5-22abc664ace9"),
		},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			err := repo.Delete(ctx, c.data)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Delete(%s) error %v want error = %v", c.caseName, err, c.wantErr)
			}

			_, err = repo.Read(ctx, c.data)
			if !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("Delete(%s) error %v want error = %v", c.caseName, err, c.wantErr)
			}
		})
	}
}

func TestList(t *testing.T) {
	user1 := uuid.MustParse("019eff2a-f102-70b5-943a-12400a4d8037")
	user2 := uuid.MustParse("019eff2a-fd79-7b24-ba98-e32b9eba4f55")
	serviceName1 := "Yandex Plus"
	serviceName2 := "Yandex Plus Minus"
	seed := []domain.Subscription{
		{ID: uuid.MustParse("019efef3-b4ec-7ecd-9ff5-22abc664ace9"), ServiceName: serviceName1, Price: 200, UserId: user1, StartDate: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), EndDate: nil},
		{ID: uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"), ServiceName: serviceName2, Price: 400, UserId: user1, StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: nil},
		{ID: uuid.MustParse("019eff2f-11a5-7661-a90c-a9b97b51e22f"), ServiceName: serviceName2, Price: 400, UserId: user2, StartDate: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), EndDate: nil},
	}
	err := resetAndSeed(t, pool, repo, seed)
	if err != nil {
		t.Fatalf("resetAndSeed fail: %v", err.Error())
	}

	cases := []struct {
		caseName    string
		wantErr     error
		userId      uuid.UUID
		serviceName *string
		want        []domain.Subscription
	}{
		{
			caseName:    "Valid 2 Subscriptions user1",
			wantErr:     nil,
			userId:      user1,
			serviceName: nil,
			want:        []domain.Subscription{seed[0], seed[1]},
		},
		{
			caseName:    "Valid 1 Subscription user1 with service",
			wantErr:     nil,
			userId:      user1,
			serviceName: &serviceName2,
			want:        []domain.Subscription{seed[1]},
		},
		{
			caseName:    "Valid 0 Subscription user2 with service1",
			wantErr:     nil,
			userId:      user2,
			serviceName: &serviceName1,
			want:        []domain.Subscription{},
		},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			got, err := repo.List(ctx, c.userId, c.serviceName)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("List(%s) error %v want error = %v", c.caseName, err, c.wantErr)
			}

			if err != nil {
				return
			}

			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("List() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTotalCost(t *testing.T) {
	user1 := uuid.MustParse("019eff2a-f102-70b5-943a-12400a4d8037")
	user2 := uuid.MustParse("019eff2a-fd79-7b24-ba98-e32b9eba4f55")
	serviceName1 := "Yandex Plus"
	serviceName2 := "Yandex Plus Minus"
	err := resetAndSeed(t, pool, repo, []domain.Subscription{
		{ID: uuid.MustParse("019efef3-b4ec-7ecd-9ff5-22abc664ace9"), ServiceName: serviceName1, Price: 200, UserId: user1, StartDate: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), EndDate: nil},
		{ID: uuid.MustParse("019efef4-167e-7047-bbae-2a13862454ae"), ServiceName: serviceName2, Price: 400, UserId: user1, StartDate: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), EndDate: nil},
		{ID: uuid.MustParse("019eff2f-11a5-7661-a90c-a9b97b51e22f"), ServiceName: serviceName2, Price: 400, UserId: user2, StartDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), EndDate: nil},
	})
	if err != nil {
		t.Fatalf("resetAndSeed fail: %v", err.Error())
	}

	cases := []struct {
		caseName    string
		want        int64
		from        time.Time
		to          time.Time
		userId      *uuid.UUID
		serviceName *string
	}{
		{
			caseName:    "Valid without filters",
			want:        1000,
			from:        time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			userId:      nil,
			serviceName: nil,
		},
		{
			caseName:    "Valid with time filter",
			want:        800,
			from:        time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			userId:      nil,
			serviceName: nil,
		},
		{
			caseName:    "Valid with zero",
			want:        0,
			from:        time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			userId:      nil,
			serviceName: nil,
		},
		{
			caseName:    "Valid with userId",
			want:        600,
			from:        time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			userId:      &user1,
			serviceName: nil,
		},
		{
			caseName:    "Valid with serviceName",
			want:        800,
			from:        time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			userId:      nil,
			serviceName: &serviceName2,
		},
		{
			caseName:    "Valid with all filters",
			want:        400,
			from:        time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			userId:      &user1,
			serviceName: &serviceName2,
		},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			got, err := repo.TotalCost(ctx, c.from, c.to, c.userId, c.serviceName)

			if err != nil {
				t.Fatalf("TotalCost(%s) err %v", c.caseName, err)
			}

			if c.want != got {
				t.Errorf("TotalCost() want %d got %d", c.want, got)
			}
		})
	}
}
