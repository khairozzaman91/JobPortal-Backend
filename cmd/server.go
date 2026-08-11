package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/khairozzaman91/JobPortal-Backend/config"
	"github.com/khairozzaman91/JobPortal-Backend/rest/handlers/jobs"
	"github.com/khairozzaman91/JobPortal-Backend/rest/handlers/jobseeker"

	paymentHandler "github.com/khairozzaman91/JobPortal-Backend/rest/handlers/payment/payments"
	planHandler "github.com/khairozzaman91/JobPortal-Backend/rest/handlers/payment/plans"
	subscriptionHandler "github.com/khairozzaman91/JobPortal-Backend/rest/handlers/payment/subscriptions"

	"github.com/khairozzaman91/JobPortal-Backend/rest/handlers/user"
	middlewares "github.com/khairozzaman91/JobPortal-Backend/rest/middleware"
)

type Server struct {
	cnf                 *config.Config
	jobHandler          *jobs.JobHandler
	userHandler         *user.UserHandler
	jobSeekerHandler    *jobseeker.JobSeekerHandler
	planHandler         *planHandler.PlanHandler
	subscriptionHandler *subscriptionHandler.SubscriptionHandler
	paymentHandler      *paymentHandler.PaymentHandler
}

func NewServer(
	cnf *config.Config,
	jobHandler *jobs.JobHandler,
	userHandler *user.UserHandler,
	jobSeekerHandler *jobseeker.JobSeekerHandler,
	planHandler *planHandler.PlanHandler,
	subscriptionHandler *subscriptionHandler.SubscriptionHandler,
	paymentHandler *paymentHandler.PaymentHandler,
) *Server {
	return &Server{
		cnf:                 cnf,
		jobHandler:          jobHandler,
		userHandler:         userHandler,
		jobSeekerHandler:    jobSeekerHandler,
		planHandler:         planHandler,
		subscriptionHandler: subscriptionHandler,
		paymentHandler:      paymentHandler,
	}
}

func (server *Server) Start() {
	manager := middlewares.NewManager()

	rateLimiter := middlewares.NewRateLimiter(
		5,
		time.Minute,
	)

	mux := http.NewServeMux()

	manager.Use(
		middlewares.CORSMiddleware,
		middlewares.Logger,
	)

	server.jobHandler.RegisterRoutes(
		mux,
		manager,
		rateLimiter,
	)

	server.userHandler.RegisterRoutes(
		mux,
		manager,
		rateLimiter,
	)

	server.jobSeekerHandler.RegisterRoutes(
		mux,
		manager,
		rateLimiter,
	)

	server.planHandler.RegisterRoutes(
		mux,
		manager,
		rateLimiter,
	)

	server.subscriptionHandler.RegisterRoutes(
		mux,
		manager,
		rateLimiter,
	)

	server.paymentHandler.RegisterRoutes(
		mux,
		manager,
		rateLimiter,
	)

	handler := manager.Wrapper(mux)

	port := fmt.Sprintf(
		":%d",
		server.cnf.HTTPPort,
	)

	fmt.Println("Server Running on", port)

	if err := http.ListenAndServe(port, handler); err != nil {
		fmt.Println("Server failed to start:", err)
	}
}
