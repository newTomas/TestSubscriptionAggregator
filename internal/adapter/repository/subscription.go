package repository

import (
	"context"
	"errors"
	"fmt"
	"subscriptionaggregator/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func errorAsPgError(err error) *pgconn.PgError {
	var pgErr *pgconn.PgError
	errors.As(err, &pgErr)

	return pgErr
}

type SubscriptionRepo struct {
	conn *pgxpool.Pool
}

func New(db *pgxpool.Pool) *SubscriptionRepo { return &SubscriptionRepo{conn: db} }

func (r *SubscriptionRepo) Create(ctx context.Context, sub domain.Subscription) (*domain.Subscription, error) {
	query := "INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, service_name, price, user_id, start_date, end_date"
	rows, err := r.conn.Query(ctx, query, sub.ID, sub.ServiceName, sub.Price, sub.UserId, sub.StartDate, sub.EndDate)
	if err != nil {
		return nil, err
	}
	updated, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Subscription])
	if err != nil {
		if pgErr := errorAsPgError(err); pgErr != nil {
			if pgErr.Code == pgerrcode.UniqueViolation {
				return nil, fmt.Errorf("%w: subscription with id %s already exists", domain.ErrAlreadyExists, sub.ID)
			}
		}

		return nil, err
	}

	return &updated, err
}

func (r *SubscriptionRepo) Read(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	query := "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id=$1"
	rows, err := r.conn.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	sub, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Subscription])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: subscription with id %s not found", domain.ErrNotFound, id)
		}

		return nil, err
	}

	return &sub, err
}

func (r *SubscriptionRepo) Update(ctx context.Context, sub domain.Subscription) (*domain.Subscription, error) {
	query := "UPDATE subscriptions SET service_name = $2, price=$3, user_id=$4, start_date=$5, end_date=$6 WHERE id=$1 RETURNING id, service_name, price, user_id, start_date, end_date"
	rows, err := r.conn.Query(ctx, query, sub.ID, sub.ServiceName, sub.Price, sub.UserId, sub.StartDate, sub.EndDate)
	if err != nil {
		return nil, err
	}
	updated, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Subscription])

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: subscription with id %s not found", domain.ErrNotFound, sub.ID)
		}

		return nil, err
	}

	return &updated, err
}

func (r *SubscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.conn.Exec(ctx, "DELETE FROM subscriptions WHERE id=$1", id)

	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("%w: no subscription found to delete with id %s", domain.ErrNotFound, id)
	}

	return nil
}

func (r *SubscriptionRepo) List(ctx context.Context, userId uuid.UUID, serviceName *string) ([]domain.Subscription, error) {
	query := "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE user_id=$1 ORDER BY id"
	args := []any{userId}
	if serviceName != nil {
		query = "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE user_id=$1 AND service_name = $2 ORDER BY id"
		args = append(args, *serviceName)
	}
	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	subs, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Subscription])
	if err != nil {
		return nil, err
	}

	return subs, nil
}
