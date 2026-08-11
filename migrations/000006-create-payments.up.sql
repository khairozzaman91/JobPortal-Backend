-- +migrate Up

CREATE TABLE IF NOT EXISTS payments (
    id SERIAL PRIMARY KEY,

    user_id INTEGER NOT NULL,
    subscription_id INTEGER NOT NULL,

    amount NUMERIC(10,2) NOT NULL,

    currency VARCHAR(10) NOT NULL DEFAULT 'BDT',

    payment_gateway VARCHAR(30) NOT NULL
        CHECK (payment_gateway IN ('stripe', 'sslcommerz')),

    transaction_id VARCHAR(255) UNIQUE,

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'success', 'failed', 'refunded')),

    paid_at TIMESTAMP,

    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_payments_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_payments_subscription
        FOREIGN KEY (subscription_id)
        REFERENCES subscriptions(id)
        ON DELETE CASCADE
);