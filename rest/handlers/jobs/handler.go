package jobs

import (
	middlewares "github.com/khairozzaman91/JobPortal-Backend/rest/middleware"
	"github.com/khairozzaman91/JobPortal-Backend/service"
	
)

type JobHandler struct {
	service             service.JobService
	middlewares         *middlewares.AuthMiddleware
	subscriptionService service.SubscriptionService
}

func NewJobHandler(
	jobService service.JobService,
	authMiddleware *middlewares.AuthMiddleware,
	subscriptionService service.SubscriptionService,
) *JobHandler {

	return &JobHandler{
		service:             jobService,
		middlewares:         authMiddleware,
		subscriptionService: subscriptionService,
	}
}
