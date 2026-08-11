package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/khairozzaman91/JobPortal-Backend/domain"
)

type SubscriptionRepository interface {
	Create(subscription *domain.Subscription) error
	GetByID(id int) (*domain.Subscription, error)
	GetByUserID(userID int) (*domain.Subscription, error)
	Update(subscription *domain.Subscription) error
	GetActiveByUserID(userID int) (*domain.Subscription, error)
	Delete(id int) error
}

type subscriptionRepository struct {
	db *sqlx.DB
}

func NewSubscriptionRepository(db *sqlx.DB) SubscriptionRepository {
	return &subscriptionRepository{
		db: db,
	}
}

func (r *subscriptionRepository) Create(subscription *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (
			user_id,
			plan_id,
			status,
			start_date,
			end_date
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowx(
		query,
		subscription.UserID,
		subscription.PlanID,
		subscription.Status,
		subscription.StartDate,
		subscription.EndDate,
	).Scan(
		&subscription.ID,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)
}

func (r *subscriptionRepository) GetByID(id int) (*domain.Subscription, error) {
	var subscription domain.Subscription

	query := `
		SELECT
			id,
			user_id,
			plan_id,
			status,
			start_date,
			end_date,
			created_at,
			updated_at
		FROM subscriptions
		WHERE id = $1
	`

	err := r.db.Get(&subscription, query, id)
	if err != nil {
		return nil, err
	}

	return &subscription, nil
}

func (r *subscriptionRepository) GetByUserID(userID int) (*domain.Subscription, error) {
	var subscription domain.Subscription

	query := `
		SELECT
			id,
			user_id,
			plan_id,
			status,
			start_date,
			end_date,
			created_at,
			updated_at
		FROM subscriptions
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	err := r.db.Get(&subscription, query, userID)
	if err != nil {
		return nil, err
	}

	return &subscription, nil
}


func (r *subscriptionRepository) Update(subscription *domain.Subscription) error {
	query := `
		UPDATE subscriptions
		SET
			plan_id = $1,
			status = $2,
			start_date = $3,
			end_date = $4,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING updated_at
	`

	return r.db.QueryRowx(
		query,
		subscription.PlanID,
		subscription.Status,
		subscription.StartDate,
		subscription.EndDate,
		subscription.ID,
	).Scan(&subscription.UpdatedAt)
}

func (r *subscriptionRepository) GetActiveByUserID(
	userID int,
) (*domain.Subscription, error) {

	var subscription domain.Subscription

	query := `
		SELECT
			id,
			user_id,
			plan_id,
			status,
			start_date,
			end_date,
			created_at,
			updated_at
		FROM subscriptions
		WHERE user_id = $1
		AND status = 'active'
		AND (end_date IS NULL OR end_date >= CURRENT_TIMESTAMP)
		ORDER BY created_at DESC
		LIMIT 1
	`

	err := r.db.Get(
		&subscription,
		query,
		userID,
	)

	if err != nil {
		return nil, err
	}

	return &subscription, nil
}

func (r *subscriptionRepository) Delete(id int) error {
	query := `
		DELETE FROM subscriptions
		WHERE id = $1
	`

	_, err := r.db.Exec(query)

	return err
}