-- +migrate Up

CREATE TABLE IF NOT EXISTS  plans (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL
        CHECK (role IN ('employer', 'jobseeker')),
    price NUMERIC(10,2) NOT NULL DEFAULT 0,
    duration_days INTEGER NOT NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);