package domain

import "time"

type Payment struct {
	ID             int        `db:"id" json:"id"`
	UserID         int        `db:"user_id" json:"user_id"`
	SubscriptionID int        `db:"subscription_id" json:"subscription_id"`
	Amount         float64    `db:"amount" json:"amount"`
	Currency       string     `db:"currency" json:"currency"`
	PaymentGateway string     `db:"payment_gateway" json:"payment_gateway"`
	TransactionID  string     `db:"transaction_id" json:"transaction_id"`
	Status         string     `db:"status" json:"status"`
	PaidAt         *time.Time `db:"paid_at" json:"paid_at,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`
}
