package payment

import (
	"net/http"

	middlewares "github.com/khairozzaman91/JobPortal-Backend/rest/middleware"
)

func (h *SubscriptionHandler) RegisterRoutes(
	mux *http.ServeMux,
	manager *middlewares.Manager,
	rateLimiter *middlewares.RateLimiter,
) {
	mux.HandleFunc("POST /subscriptions", h.Create)
	mux.HandleFunc("GET /subscriptions/{id}", h.GetByID)
	mux.HandleFunc("GET /subscriptions/user/{userID}", h.GetByUserID)
	mux.HandleFunc("PUT /subscriptions/{id}", h.Update)
	mux.HandleFunc("DELETE /subscriptions/{id}", h.Delete)
}
