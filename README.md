# SaaS Job Portal Backend

A production-oriented, multi-role SaaS Job Portal backend built with **Go (Golang)**, **PostgreSQL**, and **SQLx**, following **Clean Layered Architecture** and the **Repository Pattern**.

The platform connects **Employers** and **Job Seekers** through a role-based job marketplace. Employers can post and manage jobs within a **free + paid subscription model**, powered by an integrated **SSLCommerz** payment flow. Every feature — authentication, authorization, job management, subscriptions, and payments — is implemented as real backend business logic, not just CRUD endpoints.

---

## ✨ Key Features

- 🔐 **Authentication & Authorization** — Custom JWT (built from scratch, no third-party library), bcrypt password hashing, Bearer-token middleware
- 👥 **Role-Based Access Control** — Admin, Employer, and Job Seeker roles with distinct permissions
- 🔒 **Ownership-Based Authorization** — Employers can only modify their own job postings
- 💼 **Job Management** — Full CRUD with server-side pagination and monthly posting limits
- 💳 **Subscription & Payment System** — Free and paid plans, SSLCommerz payment gateway integration, transaction verification
- 🛡️ **API Protection** — Rate limiting, CORS, request logging, centralized error handling
- 🗃️ **Database Migrations** — Version-controlled schema management with `sql-migrate`

---

## 💡 Business Model

The platform runs on a **free + paid subscription model** for Employers:

| Plan | Monthly Job Postings | How to Unlock |
|------|----------------------|----------------|
| **Free** | 3 jobs/month | Default, no subscription required |
| **Paid** | 15 jobs/month | Active subscription via SSLCommerz payment |

```
Employer
   │
   ├── No active subscription → 3 jobs/month
   │
   └── Active subscription   → 15 jobs/month
              │
              ▼
      Select Plan → Initialize Payment → SSLCommerz
              → Payment Verified → Subscription Active
```

---

## 🛠 Tech Stack

| Technology | Purpose |
|------------|---------|
| Go (`net/http`) | Backend language & HTTP server |
| PostgreSQL | Primary database |
| SQLx | Database interaction (no ORM) |
| sql-migrate | Version-controlled database migrations |
| JWT (custom implementation) | Authentication |
| bcrypt | Password hashing |
| SSLCommerz | Payment gateway |
| Postman | API testing |

---

## 🏗 Architecture

The project follows a strict layered architecture, keeping HTTP handling, business logic, and database access fully separated:

```
Client
  │
  ▼
Router
  │
  ▼
Middleware   (Auth, RBAC, Rate Limiter, CORS, Logger)
  │
  ▼
Handler      (Request/response only)
  │
  ▼
Service      (Business logic)
  │
  ▼
Repository   (SQL queries via SQLx)
  │
  ▼
PostgreSQL
```

Dependencies are wired using **dependency injection** — e.g. `JobHandler` receives `JobService`, `AuthMiddleware`, and `SubscriptionService` as constructor arguments, keeping components loosely coupled and easy to test.

---

## 🔑 Authentication & Security

- Custom **JWT** implementation — Base64URL encoding, HMAC-SHA256 signing, expiration & signature verification — built without third-party libraries
- **bcrypt** password hashing; plaintext passwords are never stored
- **Authorization middleware** validates Bearer tokens and injects user claims into the request context
- **Ownership checks** prevent one Employer from modifying another Employer's job, even with the same role
- **Payment security** — transaction ID tracking, amount verification, currency verification, and duplicate-payment protection

---

## 📋 API Overview

**Jobs**
```
POST    /jobs
GET     /jobs
GET     /jobs/{id}
PUT     /jobs/{id}
PATCH   /jobs/{id}
DELETE  /jobs/{id}
DELETE  /jobs           (Admin)
```

**Users**
```
POST    /users
GET     /users
POST    /login
```

**Plans**
```
POST    /plans
GET     /plans
GET     /plans/{id}
PUT     /plans/{id}
DELETE  /plans/{id}
```

**Payments**
```
POST    /payments/initialize
POST    /payments/ipn
GET     /payments/{id}
GET     /payments/transaction/{transactionID}
PUT     /payments/{id}
DELETE  /payments/{id}
```

**Job Listing Pagination**
```
GET /jobs?page=1&limit=5
```
```json
{
  "data": [...],
  "page": 1,
  "limit": 5,
  "total_items": 20,
  "total_pages": 4
}
```

---

## 💳 Payment Flow (SSLCommerz)

```
Employer selects a plan
        │
        ▼
POST /payments/initialize
        │
        ▼
Generate transaction ID → Create pending subscription & payment
        │
        ▼
Initialize SSLCommerz Sandbox session
        │
        ▼
Return Payment URL to client
        │
        ▼
User completes payment
        │
        ▼
IPN → Verify payment (status, amount, currency)
        │
        ▼
Payment = success → Subscription = active → Job limit upgraded
```

The SSLCommerz sandbox payment initialization flow has been tested successfully, including plan selection, transaction ID generation, pending payment/subscription creation, and receiving a valid `PaymentURL` from SSLCommerz.

---

## ⚙️ Environment Configuration

The application loads configuration from a `.env` file, including:

```
HTTP_PORT=
JWT_SECRET=
SERVICE_NAME=
VERSION=
DATABASE_URL=
SSLCOMMERZ_STORE_ID=
SSLCOMMERZ_STORE_PASSWORD=
```

---

## ✅ Project Status

**Completed**
- Authentication (custom JWT, bcrypt)
- Role-based & ownership-based authorization
- Job management (CRUD, pagination, monthly limits)
- Plan & subscription management
- Payment initialization, verification & IPN handling
- SSLCommerz sandbox integration
- Rate limiting, CORS, request logging
- Version-controlled database migrations

**In Progress**
- Production SSLCommerz credentials (currently sandbox)
- Additional test coverage

---

## 🎯 Why This Isn't "Just Another CRUD Project"

This backend implements a real SaaS monetization model, not only Create/Read/Update/Delete endpoints:

```
Authentication + Authorization + Ownership
        + Pagination + Rate Limiting
        + Subscriptions + Payments
        + Payment Verification + Business Rules
```

The core business rule — **free Employers get 3 job posts/month, paid subscribers get 15** — is enforced end-to-end, from job creation through payment verification to subscription activation.