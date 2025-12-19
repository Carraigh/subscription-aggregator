package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/carraigh/subscription-aggregator/internal/model"
	"github.com/google/uuid"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	return r.db.QueryRowContext(ctx, query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&sub.ID, &sub.CreatedAt)
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at
		FROM subscriptions WHERE id = $1
	`
	sub := &model.Subscription{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	return sub, err
}

func (r *SubscriptionRepository) List(ctx context.Context) ([]*model.Subscription, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at
		FROM subscriptions
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*model.Subscription
	for rows.Next() {
		sub := &model.Subscription{}
		rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate, &sub.CreatedAt)
		subs = append(subs, sub)
	}
	return subs, nil
}

func (r *SubscriptionRepository) UpdateEndDate(ctx context.Context, id uuid.UUID, endDate string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE subscriptions SET end_date = $1 WHERE id = $2", endDate, id)
	return err
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM subscriptions WHERE id = $1", id)
	return err
}

func (r *SubscriptionRepository) AggregateSum(ctx context.Context, userID *uuid.UUID, serviceName *string, start, end string) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE ($1::uuid IS NULL OR user_id = $1)
		  AND ($2::text IS NULL OR service_name = $2)
		  AND start_date <= $4
		  AND (end_date IS NULL OR end_date >= $3)
	`

	var sum int
	err := r.db.QueryRowContext(ctx, query, userID, serviceName, start, end).Scan(&sum)
	if err != nil {
		return 0, err
	}
	return sum, nil
}

func parseMMYYYY(s string) (int, int, error) {
	if len(s) != 7 || s[2] != '-' {
		return 0, 0, fmt.Errorf("format MM-YYYY required, got %q", s)
	}
	mm, err := strconv.Atoi(s[0:2])
	if err != nil {
		return 0, 0, err
	}
	yyyy, err := strconv.Atoi(s[3:7])
	if err != nil {
		return 0, 0, err
	}
	return mm, yyyy, nil
}
