package payment

import (
	"net/http"

	middlewares "github.com/khairozzaman91/JobPortal-Backend/rest/middleware"
)

func (h *PaymentHandler) RegisterRoutes(
	mux *http.ServeMux,
	manager *middlewares.Manager,
	rateLimiter *middlewares.RateLimiter,
) {
	mux.HandleFunc("POST /payments", h.Create)
	mux.HandleFunc("GET /payments/{id}", h.GetByID)
	mux.HandleFunc(
		"GET /payments/transaction/{transactionID}",
		h.GetByTransactionID,
	)
	mux.HandleFunc("PUT /payments/{id}", h.Update)
	mux.HandleFunc("DELETE /payments/{id}", h.Delete)
	mux.Handle(
		"POST /payments/initialize",
		manager.With(
			http.HandlerFunc(h.Initialize),
			h.middleware.Authorization,
			rateLimiter.Limit,
		),
	)
}
