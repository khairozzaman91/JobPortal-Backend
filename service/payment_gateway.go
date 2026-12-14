package service

type PaymentRequest struct {
	Amount        float64
	Currency      string
	TransactionID string
	UserID        int
	PlanID        int
}

type PaymentResponse struct {
	PaymentURL    string
	TransactionID string
}

type PaymentVerificationResponse struct {
	Status        string
	TransactionID string
	Amount        float64
	Currency      string
	ValidationID  string
}

type PaymentGateway interface {
	InitializePayment(
		req PaymentRequest,
	) (*PaymentResponse, error)

	VerifyPayment(
		valID string,
	) (*PaymentVerificationResponse, error)
}
