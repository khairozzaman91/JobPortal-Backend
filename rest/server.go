package rest

import (
	"fmt"
	"log"
	"os"

	"github.com/khairozzaman91/JobPortal-Backend/cmd"
	"github.com/khairozzaman91/JobPortal-Backend/config"
	"github.com/khairozzaman91/JobPortal-Backend/infra/postgres"
	"github.com/khairozzaman91/JobPortal-Backend/repository"

	"github.com/khairozzaman91/JobPortal-Backend/rest/handlers/jobs"
	"github.com/khairozzaman91/JobPortal-Backend/rest/handlers/jobseeker"

	paymentHandler "github.com/khairozzaman91/JobPortal-Backend/rest/handlers/payment/payments"
	planHandler "github.com/khairozzaman91/JobPortal-Backend/rest/handlers/payment/plans"
	subscriptionHandler "github.com/khairozzaman91/JobPortal-Backend/rest/handlers/payment/subscriptions"

	"github.com/khairozzaman91/JobPortal-Backend/rest/handlers/user"
	middlewares "github.com/khairozzaman91/JobPortal-Backend/rest/middleware"
	"github.com/khairozzaman91/JobPortal-Backend/service"
)

func Server() {

	cnf := config.GetConfig()

	// Database Connection

	db, err := postgres.NewConnection(cnf)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Database Migration

	err = postgres.MigrateDB(db, "./migrations")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Authentication Middleware

	authMiddleware := middlewares.NewAuthMiddleware(cnf)

	// Repository

	jobRepo := repository.NewJobRepository(db)
	userRepo := repository.NewUserRepository(db)
	jobSeekerRepo := repository.NewJobSeekerRepository(db)

	planRepo := repository.NewPlanRepository(db)
	subscriptionRepo := repository.NewSubscriptionRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	gateway := service.NewSSLCommerzGateway(
		cnf.SSLCommerz.StoreID,
		cnf.SSLCommerz.StoreKey,
		cnf.SSLCommerz.InitURL,
		cnf.SSLCommerz.ValidationURL,
	)

	jobService := service.NewJobService(
		jobRepo,
	)

	userService := service.NewUserService(
		userRepo,
	)

	jobSeekerService := service.NewJobSeekerService(
		jobSeekerRepo,
	)

	planService := service.NewPlanService(
		planRepo,
	)

	subscriptionService := service.NewSubscriptionService(
		subscriptionRepo,
	)

	paymentService := service.NewPaymentService(
		paymentRepo,
		planRepo,
		subscriptionRepo,
		gateway,
	)

	jobHandler := jobs.NewJobHandler(
		jobService,
		authMiddleware,
		subscriptionService,
	)

	userHandler := user.NewUserHandler(
		userService,
		authMiddleware,
	)

	jobSeekerHandler := jobseeker.NewJobSeekerHandler(
		jobSeekerService,
		authMiddleware,
	)

	planHandlerInstance := planHandler.NewPlanHandler(
		planService,
	)

	subscriptionHandlerInstance := subscriptionHandler.NewSubscriptionHandler(
		subscriptionService,
	)

	paymentHandlerInstance := paymentHandler.NewPaymentHandler(
		paymentService,
		authMiddleware,
	)

	server := cmd.NewServer(
		cnf,
		jobHandler,
		userHandler,
		jobSeekerHandler,
		planHandlerInstance,
		subscriptionHandlerInstance,
		paymentHandlerInstance,
	)

	server.Start()
}
