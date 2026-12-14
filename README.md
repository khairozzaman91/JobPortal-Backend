# SaaS Job Portal Backend

A production-oriented, multi-role SaaS Job Portal REST API built with **Go (Golang)**, **PostgreSQL**, and **SQLx**, following **Clean Layered Architecture**, the **Repository Pattern**, and Dependency Injection.

The platform connects Employers and Job Seekers through a role-based job marketplace. Employers can create and manage job postings based on their subscription plans, while Job Seekers can explore available opportunities.

## Key Features

### Authentication & Authorization
- Custom JWT-based authentication using HMAC-SHA256.
- Secure password hashing with bcrypt.
- Bearer token authentication middleware.
- Role-Based Access Control (RBAC).
- Resource ownership authorization.
- Protected API endpoints.

### Job Management
- Create, read, update, and delete job postings.
- Role-based job management permissions.
- Pagination for job listings.
- Monthly job posting limits based on subscription plans.

### Subscription Management
- Free and Paid subscription plans.
- Free plan: Up to 3 job postings per month.
- Paid plan: Up to 15 job postings per month.
- Subscription creation and management.
- Subscription status and payment integration.

### Payment Integration
- SSLCommerz Sandbox integration.
- Payment initialization.
- IPN (Instant Payment Notification) endpoint.
- Payment verification.
- Transaction ID tracking.
- Payment and subscription status management.

### Middleware & API Protection
- CORS middleware.
- Request logging.
- Rate limiting.
- JWT authentication middleware.
- Role-based authorization.

### Database
- PostgreSQL relational database.
- SQLx for database operations.
- SQL migration management using sql-migrate.
- Database connection through environment-based configuration.

## Technology Stack

| Category | Technology |
|---|---|
| Language | Go 1.26.2 |
| HTTP Server | Go `net/http` |
| Database | PostgreSQL |
| Database Library | SQLx |
| Authentication | Custom JWT |
| Password Hashing | bcrypt |
| Payment Gateway | SSLCommerz |
| Database Migration | sql-migrate |
| Containerization | Docker |
| Multi-container Setup | Docker Compose |
| CI/CD | GitHub Actions |
| Container Registry | Docker Hub |

## Architecture

The application follows a clean, layered backend architecture.

```text
                 Client
                   |
                   v
                 Router
                   |
                   v
                Middleware
                   |
                   v
                 Handler
                   |
                   v
                 Service
                   |
                   v
               Repository
                   |
                   v
               PostgreSQL
```

### Layer Responsibilities

- **Router:** Registers API routes and connects them with handlers and middleware.
- **Middleware:** Handles authentication, authorization, CORS, logging, and rate limiting.
- **Handler:** Handles HTTP requests, validates input, and returns HTTP responses.
- **Service:** Contains application and business logic.
- **Repository:** Handles database operations and queries.
- **Database:** Stores application data in PostgreSQL.

Dependencies are initialized and injected from the application startup layer.

## User Roles & Business Rules

The platform supports three user roles:

| Role | Responsibilities |
|---|---|
| Admin | Manages platform-level resources and users |
| Employer | Creates and manages job postings and subscriptions |
| Job Seeker | Accesses and explores job opportunities |

### Subscription Limits

| Plan | Monthly Job Posting Limit |
|---|---:|
| Free | 3 |
| Paid | 15 |

The backend enforces monthly posting limits according to the Employer's subscription plan.

## API Endpoints

### Authentication & Users

| Method | Endpoint | Description |
|---|---|---|
| POST | `/users` | Register a new user |
| GET | `/users` | Retrieve users |
| POST | `/login` | Authenticate user |

### Jobs

| Method | Endpoint | Description |
|---|---|---|
| POST | `/jobs` | Create a job |
| GET | `/jobs` | Retrieve jobs |
| GET | `/jobs/{id}` | Retrieve a specific job |
| PUT | `/jobs/{id}` | Update a job |
| PATCH | `/jobs/{id}` | Partially update a job |
| DELETE | `/jobs/{id}` | Delete a job |
| DELETE | `/jobs` | Admin job management |

### Subscription Plans

| Method | Endpoint | Description |
|---|---|---|
| POST | `/plans` | Create a subscription plan |
| GET | `/plans` | Retrieve all plans |
| GET | `/plans/{id}` | Retrieve a specific plan |
| PUT | `/plans/{id}` | Update a plan |
| DELETE | `/plans/{id}` | Delete a plan |

### Payments

| Method | Endpoint | Description |
|---|---|---|
| POST | `/payments/initialize` | Initialize payment |
| POST | `/payments/ipn` | Receive payment notification |
| GET | `/payments/{id}` | Retrieve payment by ID |
| GET | `/payments/transaction/{transactionID}` | Retrieve payment by transaction ID |
| PUT | `/payments/{id}` | Update payment |
| DELETE | `/payments/{id}` | Delete payment |

*Protected endpoints require the appropriate authentication and authorization.*

## Pagination

Job listing supports pagination through query parameters.

Example:

```http
GET /jobs?page=1&limit=5
```

| Parameter | Description |
|---|---|
| `page` | Page number |
| `limit` | Number of records per page |

## Payment Workflow

The application integrates SSLCommerz Sandbox for subscription payments.

```text
Employer
   |
   v
Select Subscription Plan
   |
   v
Initialize Payment
   |
   v
SSLCommerz Sandbox
   |
   v
Payment Gateway
   |
   v
IPN Notification
   |
   v
Payment Verification
   |
   v
Update Payment & Subscription Status
```

The payment initialization flow has been tested successfully in the SSLCommerz Sandbox environment, including plan selection, transaction ID generation, pending payment creation, and receiving a valid payment URL.

## Project Structure

```text
JobPortal-Backend/
├── cmd/
├── config/
├── domain/
├── handler/
├── middleware/
├── repository/
├── router/
├── service/
├── utils/
├── migrations/
├── .github/
│   └── workflows/
│       └── ci.yml
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── go.mod
├── go.sum
└── main.go
```

*The structure above represents the main architectural components.*

## Getting Started

### Prerequisites

- Go 1.26.2 or later
- PostgreSQL
- Git

### 1. Clone the Repository

```bash
git clone https://github.com/khairozzaman91/JobPortal-Backend.git
cd JobPortal-Backend
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Create a `.env` file in the project root.

```env
SERVICENAME=jobportal
VERSION=1.0.0
HTTPPORT=8080

JWT_SECRET_KEY=replace_with_a_secure_random_secret

DB_HOST=localhost
DB_PORT=5432
DB_NAME=jobportal
DB_USER=postgres
DB_PASSWORD=your_database_password
ENABLE_SSL_MODE=false

SSLCOMMERZ_STORE_ID=your_store_id
SSLCOMMERZ_STORE_KEY=your_store_key
SSLCOMMERZ_INIT_URL=your_sslcommerz_initialization_url
SSLCOMMERZ_VALIDATION_URL=your_sslcommerz_validation_url
```

Use your own database credentials and SSLCommerz Sandbox configuration. Never commit `.env` or actual credentials to GitHub.

### 4. Run the Application

```bash
go run .
```

The application starts on the configured HTTP port.

Database migrations are applied during application startup.

## Run with Docker

Docker and Docker Compose are supported for running the API and PostgreSQL together.

### Build and Start Containers

```bash
docker compose up -d --build
```

### Check Container Status

```bash
docker compose ps
```

### View API Logs

```bash
docker compose logs -f api
```

### Stop Containers

```bash
docker compose down
```

### Docker Configuration

- API container: Port `8080`
- PostgreSQL container: Port `5432`
- PostgreSQL host mapping: Port `5433`
- Persistent PostgreSQL storage through a Docker volume.
- API waits for PostgreSQL health checks before starting.
- Application configuration is supplied through environment variables.

Inside the Docker network, the API connects to PostgreSQL using the service hostname `postgres` and port `5432`.

## CI/CD Pipeline

GitHub Actions automates the validation, build, and Docker image publishing process.

### Pipeline Workflow

```text
          GitHub Push / Pull Request
                     |
                     v
                Checkout Code
                     |
                     v
                 Setup Go
                     |
                     v
              Verify Dependencies
                     |
                     v
                Check Formatting
                     |
                     v
                  Go Vet
                     |
                     v
                Run Tests
                     |
                     v
               Build Application
                     |
                     v
                Docker Build
                     |
           Push to main branch?
                /          \
              Yes           No
               |             |
               v             v
        Push to Docker Hub   Build Only
```

### CI/CD Pipeline Includes

- Automated dependency verification.
- Go formatting validation.
- Static analysis using `go vet`.
- Automated Go tests.
- Application build verification.
- Docker image build.
- Docker Hub image publishing on pushes to the `main` branch.

### GitHub Actions Secrets

Configure the following repository secrets:

| Secret | Description |
|---|---|
| `DOCKERHUB_USERNAME` | Docker Hub username |
| `DOCKERHUB_TOKEN` | Docker Hub access token |

### Docker Image Tags

The workflow publishes two image tags:

```text
<DOCKERHUB_USERNAME>/jobportal-backend:latest
<DOCKERHUB_USERNAME>/jobportal-backend:sha-<commit-sha>
```

Docker images are published to Docker Hub only after the required CI job succeeds on a push to `main`.

## Security Considerations

- Passwords are hashed using bcrypt.
- JWT-based authentication protects secured endpoints.
- RBAC restricts access according to user roles.
- Ownership checks protect user-specific resources.
- Sensitive configuration is managed through environment variables.
- `.env` is excluded from version control.
- Docker Hub credentials are stored as GitHub Actions repository secrets.


## Testing

The project includes 6 test cases across three layers:

- **Service Unit Tests:** Tests service operations using a mock repository.
- **Repository Unit Tests:** Tests database operations using `go-sqlmock`.
- **Handler Tests:** Tests HTTP handler responses using `net/http/httptest`.

Run all tests:

```bash
go test ./... -v
```

## Future Improvements

- Expand unit and integration test coverage.
- Improve automated testing and validation.
- Further strengthen application reliability and security.


## License

This project is currently available for portfolio and educational purposes. Add a license file before distributing it under a specific open-source license.