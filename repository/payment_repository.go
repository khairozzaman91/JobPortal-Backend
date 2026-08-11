package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/khairozzaman91/JobPortal-Backend/domain"
)

type PaymentRepository interface {
	Create(payment *domain.Payment) error
	GetByID(id int) (*domain.Payment, error)
	GetByTransactionID(txID string) (*domain.Payment, error)
	Update(payment *domain.Payment) error
	Delete(id int) error
}

type paymentRepository struct {
	db *sqlx.DB
}

func NewPaymentRepository(db *sqlx.DB) PaymentRepository {
	return &paymentRepository{
		db: db,
	}
}

func (r *paymentRepository) Create(payment *domain.Payment) error {
	query := `
		INSERT INTO payments (
			user_id,
			subscription_id,
			amount,
			currency,
			payment_gateway,
			transaction_id,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowx(
		query,
		payment.UserID,
		payment.SubscriptionID,
		payment.Amount,
		payment.Currency,
		payment.PaymentGateway,
		payment.TransactionID,
		payment.Status,
	).Scan(
		&payment.ID,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)
}

func (r *paymentRepository) GetByID(id int) (*domain.Payment, error) {
	var payment domain.Payment

	query := `
		SELECT
			id,
			user_id,
			subscription_id,
			amount,
			currency,
			payment_gateway,
			transaction_id,
			status,
			paid_at,
			created_at,
			updated_at
		FROM payments
		WHERE id = $1
	`

	err := r.db.Get(&payment, query, id)
	if err != nil {
		return nil, err
	}

	return &payment, nil
}


func (r *paymentRepository) GetByTransactionID(txID string) (*domain.Payment, error) {
	var payment domain.Payment

	query := `
		SELECT
			id,
			user_id,
			subscription_id,
			amount,
			currency,
			payment_gateway,
			transaction_id,
			status,
			paid_at,
			created_at,
			updated_at
		FROM payments
		WHERE transaction_id = $1
	`

	err := r.db.Get(&payment, query, txID)
	if err != nil {
		return nil, err
	}

	return &payment, nil
}

func (r *paymentRepository) Update(payment *domain.Payment) error {
	query := `
		UPDATE payments
		SET
			status = $1,
			transaction_id = $2,
			paid_at = $3,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING updated_at
	`

	return r.db.QueryRowx(
		query,
		payment.Status,
		payment.TransactionID,
		payment.PaidAt,
		payment.ID,
	).Scan(&payment.UpdatedAt)
}

func (r *paymentRepository) Delete(id int) error {
	query := `
		DELETE FROM payments
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id)

	return err
}