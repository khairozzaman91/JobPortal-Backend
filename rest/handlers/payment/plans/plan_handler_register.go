package payment

import (
	"net/http"

	middlewares "github.com/khairozzaman91/JobPortal-Backend/rest/middleware"
)

func (h *PlanHandler) RegisterRoutes(
	mux *http.ServeMux,
	manager *middlewares.Manager,
	rateLimiter *middlewares.RateLimiter,
) {
	mux.HandleFunc("POST /plans", h.Create)
	mux.HandleFunc("GET /plans", h.GetAll)
	mux.HandleFunc("GET /plans/{id}", h.GetByID)
	mux.HandleFunc("PUT /plans/{id}", h.Update)
	mux.HandleFunc("DELETE /plans/{id}", h.Delete)
}
