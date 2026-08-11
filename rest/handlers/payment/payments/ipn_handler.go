package payment

import (
	"net/http"

	"github.com/khairozzaman91/JobPortal-Backend/service"
)

type IPNHandler struct {
	paymentService service.PaymentService
	gateway        service.PaymentGateway
}

func NewIPNHandler(
	paymentService service.PaymentService,
	gateway service.PaymentGateway,
) *IPNHandler {
	return &IPNHandler{
		paymentService: paymentService,
		gateway:        gateway,
	}
}

func (h *IPNHandler) Handle(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			"Invalid IPN request",
			http.StatusBadRequest,
		)
		return
	}

	valID := r.FormValue("val_id")

	if valID == "" {
		http.Error(
			w,
			"Validation ID missing",
			http.StatusBadRequest,
		)
		return
	}

	// Verify payment with SSLCommerz
	valid, err := h.gateway.VerifyPayment(valID)
	if err != nil {
		http.Error(
			w,
			"Payment verification failed",
			http.StatusInternalServerError,
		)
		return
	}

	if valid.Status != "VALID" && valid.Status != "VALIDATED" {
		http.Error(
			w,
			"Payment is not valid",
			http.StatusBadRequest,
		)
		return
	}
	// TODO:
	// 1. Get transaction ID from IPN
	// 2. Find payment from database
	// 3. Verify amount & currency
	// 4. Update payment status = success
	// 5. Activate subscription

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("IPN received"))
}
