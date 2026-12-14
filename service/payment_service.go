package service

import (
	"fmt"
	"time"

	"github.com/khairozzaman91/JobPortal-Backend/domain"
	"github.com/khairozzaman91/JobPortal-Backend/repository"
)

type PaymentService interface {
	Create(payment *domain.Payment) error
	GetByID(id int) (*domain.Payment, error)
	GetByTransactionID(txID string) (*domain.Payment, error)
	Update(payment *domain.Payment) error
	Delete(id int) error

	InitializePayment(
		userID int,
		planID int,
	) (*PaymentResponse, error)

	VerifyPayment(valID string) error
}

type paymentService struct {
	paymentRepo      repository.PaymentRepository
	planRepo         repository.PlanRepository
	subscriptionRepo repository.SubscriptionRepository
	gateway          PaymentGateway
}

func NewPaymentService(
	paymentRepo repository.PaymentRepository,
	planRepo repository.PlanRepository,
	subscriptionRepo repository.SubscriptionRepository,
	gateway PaymentGateway,
) PaymentService {
	return &paymentService{
		paymentRepo:      paymentRepo,
		planRepo:         planRepo,
		subscriptionRepo: subscriptionRepo,
		gateway:          gateway,
	}
}

// Create Payment
func (s *paymentService) Create(
	payment *domain.Payment,
) error {
	return s.paymentRepo.Create(payment)
}

// Get Payment By ID
func (s *paymentService) GetByID(
	id int,
) (*domain.Payment, error) {
	return s.paymentRepo.GetByID(id)
}

// Get Payment By Transaction ID
func (s *paymentService) GetByTransactionID(
	txID string,
) (*domain.Payment, error) {
	return s.paymentRepo.GetByTransactionID(txID)
}

// Update Payment
func (s *paymentService) Update(
	payment *domain.Payment,
) error {
	return s.paymentRepo.Update(payment)
}

// Delete Payment
func (s *paymentService) Delete(id int) error {
	return s.paymentRepo.Delete(id)
}

// Initialize Payment
func (s *paymentService) InitializePayment(
	userID int,
	planID int,
) (*PaymentResponse, error) {

	// Get Plan
	plan, err := s.planRepo.GetByID(planID)
	if err != nil {
		return nil, err
	}

	if plan == nil {
		return nil, fmt.Errorf("plan not found")
	}

	// Generate Transaction ID
	transactionID := fmt.Sprintf(
		"JOB-%d-%d",
		userID,
		time.Now().UnixNano(),
	)

	// Create Pending Subscription
	subscription := &domain.Subscription{
		UserID: userID,
		PlanID: planID,
		Status: "pending",
	}

	if err := s.subscriptionRepo.Create(subscription); err != nil {
		return nil, err
	}

	// Create Pending Payment
	payment := &domain.Payment{
		UserID:         userID,
		SubscriptionID: subscription.ID,
		Amount:         plan.Price,
		Currency:       "BDT",
		PaymentGateway: "sslcommerz",
		TransactionID:  transactionID,
		Status:         "pending",
	}

	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, err
	}

	// Initialize Payment Gateway
	response, err := s.gateway.InitializePayment(
		PaymentRequest{
			Amount:        plan.Price,
			Currency:      "BDT",
			TransactionID: transactionID,
			UserID:        userID,
			PlanID:        planID,
		},
	)

	if err != nil {
		payment.Status = "failed"

		_ = s.paymentRepo.Update(payment)

		return nil, err
	}

	return response, nil
}

// Verify Payment
func (s *paymentService) VerifyPayment(
	valID string,
) error {

	// Verify payment with gateway
	verification, err := s.gateway.VerifyPayment(valID)
	if err != nil {
		return err
	}

	if verification == nil {
		return fmt.Errorf("payment verification response is empty")
	}

	// Find payment using transaction ID
	payment, err := s.paymentRepo.GetByTransactionID(
		verification.TransactionID,
	)
	if err != nil {
		return err
	}

	if payment == nil {
		return fmt.Errorf(
			"payment not found for transaction: %s",
			verification.TransactionID,
		)
	}

	// Prevent duplicate payment processing
	if payment.Status == "success" {
		return nil
	}

	// Verify amount
	if payment.Amount != verification.Amount {
		return fmt.Errorf(
			"payment amount mismatch: expected %.2f, got %.2f",
			payment.Amount,
			verification.Amount,
		)
	}

	// Verify currency
	if payment.Currency != verification.Currency {
		return fmt.Errorf(
			"payment currency mismatch: expected %s, got %s",
			payment.Currency,
			verification.Currency,
		)
	}

	// Update payment
	now := time.Now()

	payment.Status = "success"
	payment.PaidAt = &now

	if err := s.paymentRepo.Update(payment); err != nil {
		return err
	}

	// Get subscription
	subscription, err := s.subscriptionRepo.GetByID(
		payment.SubscriptionID,
	)
	if err != nil {
		return err
	}

	if subscription == nil {
		return fmt.Errorf(
			"subscription not found: %d",
			payment.SubscriptionID,
		)
	}

	// Get plan
	plan, err := s.planRepo.GetByID(
		subscription.PlanID,
	)
	if err != nil {
		return err
	}

	if plan == nil {
		return fmt.Errorf(
			"plan not found: %d",
			subscription.PlanID,
		)
	}

	// Activate subscription
	startDate := now
	endDate := startDate.AddDate(
		0,
		0,
		plan.DurationDays,
	)

	subscription.Status = "active"
	subscription.StartDate = &startDate
	subscription.EndDate = &endDate

	if err := s.subscriptionRepo.Update(subscription); err != nil {
		return err
	}

	return nil
}
