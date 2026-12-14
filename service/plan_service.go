package service

import (
	"github.com/khairozzaman91/JobPortal-Backend/domain"
	"github.com/khairozzaman91/JobPortal-Backend/repository"
)

type PlanService interface {
	Create(plan *domain.Plan) error
	GetByID(id int) (*domain.Plan, error)
	GetAll() ([]domain.Plan, error)
	Update(plan *domain.Plan) error
	Delete(id int) error
}

type planService struct {
	planRepo repository.PlanRepository
}

func NewPlanService(planRepo repository.PlanRepository) PlanService {
	return &planService{
		planRepo: planRepo,
	}
}

func (s *planService) Create(plan *domain.Plan) error {
	return s.planRepo.Create(plan)
}

func (s *planService) GetByID(id int) (*domain.Plan, error) {
	return s.planRepo.GetByID(id)
}

func (s *planService) GetAll() ([]domain.Plan, error) {
	return s.planRepo.GetAll()
}

func (s *planService) Update(plan *domain.Plan) error {
	return s.planRepo.Update(plan)
}

func (s *planService) Delete(id int) error {
	return s.planRepo.Delete(id)
}
