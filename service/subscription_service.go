package service

import (
	"github.com/khairozzaman91/JobPortal-Backend/domain"
	"github.com/khairozzaman91/JobPortal-Backend/repository"
)

type SubscriptionService interface {
	Create(subscription *domain.Subscription) error
	GetByID(id int) (*domain.Subscription, error)
	GetByUserID(userID int) (*domain.Subscription, error)
	Update(subscription *domain.Subscription) error
	GetActiveByUserID(userID int) (*domain.Subscription, error)
	Delete(id int) error
}

type subscriptionService struct {
	subscriptionRepo repository.SubscriptionRepository
}

func NewSubscriptionService(
	subscriptionRepo repository.SubscriptionRepository,
) SubscriptionService {
	return &subscriptionService{
		subscriptionRepo: subscriptionRepo,
	}
}

func (s *subscriptionService) Create(
	subscription *domain.Subscription,
) error {
	return s.subscriptionRepo.Create(subscription)
}

func (s *subscriptionService) GetByID(
	id int,
) (*domain.Subscription, error) {
	return s.subscriptionRepo.GetByID(id)
}

func (s *subscriptionService) GetByUserID(
	userID int,
) (*domain.Subscription, error) {
	return s.subscriptionRepo.GetByUserID(userID)
}

func (s *subscriptionService) Update(
	subscription *domain.Subscription,
) error {
	return s.subscriptionRepo.Update(subscription)
}

func (s *subscriptionService) GetActiveByUserID(
	userID int,
) (*domain.Subscription, error) {

	return s.subscriptionRepo.GetActiveByUserID(userID)
}

func (s *subscriptionService) Delete(id int) error {
	return s.subscriptionRepo.Delete(id)
}

