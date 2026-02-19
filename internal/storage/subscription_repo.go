package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"subscription-aggregator/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type SubscriptionRepo struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepo(pool *pgxpool.Pool) *SubscriptionRepo {
	return &SubscriptionRepo{pool: pool}
}

func (r *SubscriptionRepo) Create(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	q := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := r.pool.QueryRow(ctx, q,
		s.ServiceName,
		s.Price,
		s.UserID,
		s.StartDate,
		s.EndDate,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return domain.Subscription{}, err
	}
	return s, nil
}

func (r *SubscriptionRepo) Get(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	q := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`
	var s domain.Subscription
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&s.EndDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Subscription{}, ErrNotFound
		}
		return domain.Subscription{}, err
	}
	return s, nil
}

func (r *SubscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepo) Update(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	q := `
		UPDATE subscriptions
		SET service_name = $2, price = $3, user_id = $4, start_date = $5, end_date = $6, updated_at = now()
		WHERE id = $1
		RETURNING created_at, updated_at
	`
	err := r.pool.QueryRow(ctx, q,
		s.ID,
		s.ServiceName,
		s.Price,
		s.UserID,
		s.StartDate,
		s.EndDate,
	).Scan(&s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Subscription{}, ErrNotFound
		}
		return domain.Subscription{}, err
	}
	return s, nil
}

type ListFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	FromMonth   *time.Time
	ToMonth     *time.Time
	Limit       int
	Offset      int
}

func (r *SubscriptionRepo) List(ctx context.Context, f ListFilter) ([]domain.Subscription, error) {
	where := make([]string, 0, 6)
	args := make([]any, 0, 10)
	argn := 1

	if f.UserID != nil {
		where = append(where, fmt.Sprintf("user_id = $%d", argn))
		args = append(args, *f.UserID)
		argn++
	}
	if f.ServiceName != nil && strings.TrimSpace(*f.ServiceName) != "" {
		where = append(where, fmt.Sprintf("service_name = $%d", argn))
		args = append(args, *f.ServiceName)
		argn++
	}
	
	if f.FromMonth != nil && f.ToMonth != nil {
		where = append(where,
			fmt.Sprintf("start_date <= $%d AND (end_date IS NULL OR end_date >= $%d)", argn, argn+1),
		)
		args = append(args, *f.ToMonth, *f.FromMonth)
		argn += 2
	}

	cond := ""
	if len(where) > 0 {
		cond = "WHERE " + strings.Join(where, " AND ")
	}

	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	args = append(args, f.Limit, f.Offset)
	limitArg := argn
	offsetArg := argn + 1

	q := fmt.Sprintf(`
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, cond, limitArg, offsetArg)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Subscription, 0)
	for rows.Next() {
		var s domain.Subscription
		if err := rows.Scan(
			&s.ID,
			&s.ServiceName,
			&s.Price,
			&s.UserID,
			&s.StartDate,
			&s.EndDate,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type TotalFilter struct {
	FromMonth   time.Time
	ToMonth     time.Time
	UserID      *uuid.UUID
	ServiceName *string
}

func (r *SubscriptionRepo) Total(ctx context.Context, f TotalFilter) (int64, error) {
	q := `
		WITH params AS (
			SELECT
				$1::date AS from_month,
				$2::date AS to_month
		),
		months AS (
			SELECT generate_series(from_month, to_month, interval '1 month')::date AS m
			FROM params
		)
		SELECT COALESCE(SUM(s.price), 0)::bigint AS total
		FROM months
		JOIN subscriptions s
		  ON s.start_date <= months.m
		 AND (s.end_date IS NULL OR s.end_date >= months.m)
		WHERE ($3::uuid IS NULL OR s.user_id = $3::uuid)
		  AND ($4::text IS NULL OR s.service_name = $4::text)
	`

	var user any = nil
	if f.UserID != nil {
		user = *f.UserID
	}

	var service any = nil
	if f.ServiceName != nil && strings.TrimSpace(*f.ServiceName) != "" {
		service = *f.ServiceName
	}

	var total int64
	err := r.pool.QueryRow(ctx, q, f.FromMonth, f.ToMonth, user, service).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}
