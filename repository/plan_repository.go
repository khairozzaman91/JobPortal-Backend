package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/khairozzaman91/JobPortal-Backend/domain"

)

type PlanRepository interface {
	Create(plan *domain.Plan) error
	GetByID(id int) (*domain.Plan, error)
	GetAll() ([]domain.Plan, error)
	Update(plan *domain.Plan) error
	Delete(id int) error
}

type planRepository struct {
	db *sqlx.DB
}

func NewPlanRepository(db *sqlx.DB) PlanRepository {
	return &planRepository{
		db: db,
	}
}

func (r *planRepository) Create(plan *domain.Plan) error {
	query := `
		INSERT INTO plans (
			name,
			role,
			price,
			duration_days,
			description
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowx(
		query,
		plan.Name,
		plan.Role,
		plan.Price,
		plan.DurationDays,
		plan.Description,
	).Scan(
		&plan.ID,
		&plan.CreatedAt,
		&plan.UpdatedAt,
	)
}

func (r *planRepository) GetByID(id int) (*domain.Plan, error) {
	var plan domain.Plan

	query := `
		SELECT
			id,
			name,
			role,
			price,
			duration_days,
			description,
			created_at,
			updated_at
		FROM plans
		WHERE id = $1
	`

	err := r.db.Get(&plan, query, id)
	if err != nil {
		return nil, err
	}

	return &plan, nil
}

func (r *planRepository) GetAll() ([]domain.Plan, error) {
	var plans []domain.Plan

	query := `
		SELECT
			id,
			name,
			role,
			price,
			duration_days,
			description,
			created_at,
			updated_at
		FROM plans
		ORDER BY id
	`

	err := r.db.Select(&plans, query)
	if err != nil {
		return nil, err
	}

	return plans, nil
}
func (r *planRepository) Update(plan *domain.Plan) error {
	query := `
		UPDATE plans
		SET
			name = $1,
			role = $2,
			price = $3,
			duration_days = $4,
			description = $5,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING updated_at
	`

	return r.db.QueryRowx(
		query,
		plan.Name,
		plan.Role,
		plan.Price,
		plan.DurationDays,
		plan.Description,
		plan.ID,
	).Scan(&plan.UpdatedAt)
}

func (r *planRepository) Delete(id int) error {
	query := `
		DELETE FROM plans
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id)

	return err
}