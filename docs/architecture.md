# Gold Crown Intl Architecture

## 1. Purpose

This document defines the architecture of the Gold Crown Intl hotel and property management platform.

Gold Crown Intl is being designed as a modular application in which business capabilities remain explicitly separated while sharing common infrastructure for persistence, configuration, authentication, HTTP delivery, logging, validation, observability, and deployment.

The technical Go module remains:

```text
gcirh
```

The product and deployment identity is:

```text
Gold Crown Intl
```

This document describes the intended architectural boundaries of the platform. It should evolve alongside the implementation.

---

# 2. Architectural Goals

The architecture is intended to support:

- clear ownership of business rules
- strong property/tenant isolation
- transactional data integrity
- explicit authorization boundaries
- safe financial processing
- durable background processing
- auditable business operations
- independent operational reporting
- predictable failure handling
- testable domain services
- scalable HTTP and worker processes
- secure deployment practices

The system should remain understandable as the product grows.

Complexity should be introduced only when it provides a clear operational or business benefit.

---

# 3. High-Level Architecture

```text
                        Web Application
                              │
                              │ HTTPS
                              ▼
                      Gold Crown Intl API
                              │
                ┌─────────────┼─────────────┐
                │             │             │
                ▼             ▼             ▼
          Authentication   Business      Reporting
                           Domains
                │             │             │
                └─────────────┼─────────────┘
                              │
                              ▼
                          Services
                              │
                              ▼
                        Repositories
                              │
                              ▼
                      database.Querier
                        /           \
                       /             \
                pgxpool.Pool        pgx.Tx
                       \             /
                        \           /
                          PostgreSQL

                              │
                              │ durable work
                              ▼
                      Background Worker
                              │
                              ▼
                     External Providers
```

The API and worker are separate executable processes.

The database remains the durable coordination point for business records and queued background work.

---

# 4. Repository Structure

```text
.
├── cmd/
├── deploy/
├── docs/
├── internal/
├── migrations/
├── scripts/
├── web/
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

Each top-level area has a distinct responsibility.

---

# 5. Command Layer

Executable entry points live under:

```text
cmd/
├── api/
│   └── main.go
├── bootstrap-admin/
│   └── main.go
└── worker/
    └── main.go
```

Command packages are composition roots.

They should contain infrastructure wiring rather than business rules.

A command is responsible for connecting components such as:

```text
configuration
     │
     ▼
logging
     │
     ▼
database
     │
     ▼
repositories
     │
     ▼
services
     │
     ▼
handlers/workers
```

Business decisions should remain in domain services rather than `cmd/*`.

---

# 6. Domain Architecture

Business domains live under:

```text
internal/
```

Current domains are:

```text
audit
auth
availability
billing
guests
housekeeping
maintenance
notifications
payments
pricing
properties
reporting
reservations
rooms
stays
users
```

Shared infrastructure lives under:

```text
internal/platform
```

A domain should not become a general-purpose utility package.

Each domain should own the rules associated with its business capability.

---

# 7. Standard Domain Layers

Most domains follow a structure similar to:

```text
domain/
├── model.go
├── errors.go
├── validation.go
├── repository.go
├── postgres_repository.go
├── service.go
├── handler.go
└── routes.go
```

Not every domain requires every file.

The structure represents responsibility rather than a requirement to create unused abstractions.

---

## 7.1 Model

`model.go` owns domain data structures and domain-level state.

Examples:

```text
Reservation
Payment
Invoice
Notification
Room
Stay
```

Models should not depend on HTTP.

Persistence-specific details should be minimized where possible.

---

## 7.2 Validation

`validation.go` owns domain invariants and input validation.

For example:

```text
valid state values
required identifiers
valid date ranges
non-negative monetary values
consistent lifecycle state
```

Validation should occur before invalid state reaches persistence whenever possible.

---

## 7.3 Errors

`errors.go` translates domain failures into stable application-level errors.

Examples include:

```text
not found
already exists
validation failed
precondition failed
conflict
internal persistence failure
```

Raw SQL and provider errors should not become public API responses.

---

## 7.4 Repository

`repository.go` defines the storage boundary required by the domain.

Example:

```go
type Repository interface {
    Get(...)
    Create(...)
    Update(...)
}
```

Repositories should expose business-oriented persistence operations rather than arbitrary SQL execution.

---

## 7.5 PostgreSQL Repository

`postgres_repository.go` implements the repository contract against PostgreSQL.

The implementation receives:

```go
database.Querier
```

instead of requiring a concrete connection pool.

This allows the same repository operation to run against:

```text
pgxpool.Pool
```

or:

```text
pgx.Tx
```

---

## 7.6 Service

`service.go` owns business workflows.

Services coordinate:

```text
validation
repositories
transactions
domain state transitions
external interfaces
```

Handlers should not contain business workflow logic when that logic belongs in a service.

---

## 7.7 Handler

`handler.go` owns the HTTP translation boundary.

The handler is responsible for:

```text
path parameters
query parameters
request bodies
HTTP-specific validation
service invocation
response encoding
```

It should not contain raw SQL.

---

## 7.8 Routes

`routes.go` registers HTTP routes and applies authorization/middleware boundaries.

Route structure should reflect permission boundaries.

For example:

```text
operational report access

!=

financial report access
```

and:

```text
property template administration

!=

global template administration
```

---

# 8. Platform Layer

Shared infrastructure lives under:

```text
internal/platform/
```

Examples include:

```text
config
database
errors
httpserver
identifiers
logging
pagination
validation
```

Platform packages should remain business-domain-neutral.

They provide mechanisms.

Domains provide business policy.

---

# 9. Database Architecture

Gold Crown Intl uses PostgreSQL through pgx.

The shared database package is:

```text
internal/platform/database/
├── database.go
├── postgres.go
└── transaction.go
```

The central repository abstraction is:

```go
type Querier interface {
    Exec(...)
    Query(...)
    QueryRow(...)
}
```

Conceptually:

```text
                       Querier
                          │
              ┌───────────┴───────────┐
              │                       │
              ▼                       ▼
        database.Postgres           pgx.Tx
              │                       │
              └───────────┬───────────┘
                          │
                          ▼
                    Repository
```

Repositories therefore do not decide whether they run inside a transaction.

The caller controls that boundary.

---

# 10. Transaction Architecture

Multi-step state changes should be atomic when appropriate.

Standard flow:

```text
BEGIN
  │
  ▼
lock/read state
  │
  ▼
validate transition
  │
  ▼
persist changes
  │
  ▼
COMMIT
```

Failure path:

```text
BEGIN
  │
  ▼
operation
  │
  ▼
failure
  │
  ▼
ROLLBACK
```

Services should keep transaction boundaries explicit.

---

# 11. Concurrency

Concurrency-sensitive records should be protected with database-level coordination where required.

Examples include:

```text
payments
reservation inventory
notification queue acquisition
lifecycle transitions
```

Queue workers may use PostgreSQL row locking such as:

```sql
FOR UPDATE SKIP LOCKED
```

where appropriate.

The intention is to prevent multiple workers from claiming the same queued record simultaneously.

---

# 12. Property Isolation

Property isolation is a core architectural boundary.

Where a record belongs to a property, authorization and persistence should preserve:

```text
property_id
```

through the full request path:

```text
HTTP request
    │
    ▼
authenticated identity
    │
    ▼
property authorization
    │
    ▼
service
    │
    ▼
repository
    │
    ▼
property-scoped query
```

A caller possessing a valid record identifier must not automatically gain access to a record belonging to another property.

---

# 13. Authentication and Authorization

Authentication establishes who the caller is.

Authorization determines what the caller is permitted to do.

These concerns should remain separate.

```text
Request
   │
   ▼
Authentication
   │
   ▼
Identity
   │
   ▼
Authorization
   │
   ▼
Domain Handler
```

Role and permission models are represented through the authentication/RBAC parts of the platform and database migrations.

---

# 14. Reservations

Reservations own booking lifecycle state.

Reservations interact with:

```text
guests
availability
pricing
rooms
stays
billing
notifications
reporting
```

These integrations should occur through explicit domain/service boundaries rather than one domain modifying another domain's persistence directly wherever avoidable.

---

# 15. Room Availability

Room inventory and availability are related but different concerns.

```text
Room
  │
  ├── physical/operational identity
  │
  ▼
Availability
  │
  └── bookability over time
```

Reservation workflows should consult availability rather than infer availability exclusively from room state.

---

# 16. Stay Lifecycle

A stay represents the operational occupancy lifecycle.

Conceptually:

```text
Reservation
     │
     ▼
   Stay
     │
     ├── check in
     │
     ├── in house
     │
     └── check out
```

Reservation state and stay state should not be collapsed into a single lifecycle.

---

# 17. Housekeeping

Housekeeping owns cleaning workflow state.

It may depend on:

```text
room
stay
property
```

but should not become embedded directly inside those models.

This keeps operational workflow independently evolvable.

---

# 18. Maintenance

Maintenance owns reported maintenance activity and its lifecycle.

Maintenance information may affect room operations, but maintenance records and room records remain separate concepts.

---

# 19. Billing Architecture

Billing owns what the guest/property account owes.

For reporting purposes:

```text
Invoice
├── invoiced
├── paid
└── outstanding
```

Invoices are not equivalent to payment-provider transactions.

---

# 20. Payment Architecture

Payments own actual collection activity.

Conceptually:

```text
Invoice
    │
    ▼
Payment Attempt
    │
    ├── successful
    ├── failed
    └── refunded
```

Money values should use integer minor units rather than binary floating point.

For example:

```text
10000 minor units
```

instead of:

```text
100.00 stored in float64
```

Currency must remain explicit.

---

# 21. Financial Reporting

Financial reporting deliberately separates:

```text
Billing
```

from:

```text
Payments
```

because:

```text
amount invoiced
      !=
cash collected
```

Similarly:

```text
gross collection
refunds
net collection
```

are separate measurements.

Unrelated currencies must not be added together.

Instead:

```text
USD summary
EUR summary
ZAR summary
...
```

remain independently represented.

---

# 22. Notification Architecture

Notification creation and notification delivery are separate operations.

```text
Business Domain
      │
      ▼
 Notification Intent
      │
      ▼
    Template
      │
      ▼
    Render
      │
      ▼
Persist Rendered Content
      │
      ▼
     Queue
      │
      ▼
    Worker
      │
      ▼
 Email Provider
```

The message is rendered before delivery and persisted.

A retry therefore uses the same message content.

---

# 23. Notification Lifecycle

```text
PENDING
   │
   ▼
PROCESSING
   │
   ├──────────────► SENT
   │
   ▼
FAILED
   │
   ├── retry eligible ──► PROCESSING
   │
   └── attempts exhausted
```

Eligible pending/failed records can be acquired by workers.

Attempt counters are associated with actual delivery attempts.

Permanent provider errors should not be retried indefinitely.

---

# 24. External Provider Boundaries

Domain services should depend on interfaces rather than concrete provider SDKs.

For example:

```text
Notification Service
        │
        ▼
    EmailSender
        │
        ├── SMTP adapter
        ├── API provider adapter
        └── future provider adapter
```

Provider-specific credentials should remain within infrastructure/configuration boundaries.

They should not appear in domain records.

---

# 25. Reporting Architecture

Reporting is read-oriented.

It obtains aggregates from existing source-of-truth domain tables.

```text
Reservations ──────┐
Stays ─────────────┤
Rooms ─────────────┤
Housekeeping ──────┤
Maintenance ───────┼──► Reporting
Billing ───────────┤
Payments ──────────┘
```

The reporting layer should not become a second source of truth unless a deliberate reporting warehouse/snapshot architecture is introduced later.

---

# 26. Reporting Models

Current reporting projections include:

```text
PropertySummary
DashboardSummary
OperationalReport
FinancialReport
TrendReport
```

Operational summaries include:

```text
reservations
stays
occupancy
rooms
housekeeping
maintenance
```

Financial summaries remain grouped by currency.

---

# 27. HTTP Architecture

The root HTTP infrastructure lives under:

```text
internal/platform/httpserver
```

The request path is conceptually:

```text
Request
   │
   ▼
Recovery
   │
   ▼
Request ID
   │
   ▼
Access Logging
   │
   ▼
Security Headers
   │
   ▼
CORS
   │
   ▼
Router
   │
   ▼
Domain Route
```

Domain-specific authentication and authorization middleware is applied at the appropriate route boundaries.

---

# 28. Health and Readiness

The API provides:

```text
GET /healthz
GET /readyz
```

They serve different purposes.

## Liveness

```text
/healthz
```

answers whether the process is alive enough to respond.

A temporary PostgreSQL failure should not necessarily imply the process itself must be restarted.

## Readiness

```text
/readyz
```

answers whether the instance should currently receive application traffic.

Required infrastructure may participate in readiness checks.

---

# 29. Structured Logging

Gold Crown Intl uses structured logging.

Common correlation fields include:

```text
request_id
correlation_id
user_id
property_id
reservation_id
guest_id
room_id
payment_id
invoice_id
component
operation
```

Logs must not contain credentials or secret material.

---

# 30. Sensitive Data

The following classes of data must not appear in general application logs:

```text
passwords
JWT/token secrets
session tokens
Authorization headers
API keys
SMTP credentials
OAuth tokens
payment credentials
TLS private keys
administrator bootstrap passwords
```

Guest personally identifiable information should also be handled conservatively.

---

# 31. Configuration

Application configuration is loaded from environment variables.

Major configuration groups are:

```text
APP_*
HTTP_*
DB_*
REDIS_*
AUTH_*
CORS_*
LOG_*
WORKER_*
```

Non-secret configuration and secret configuration should remain distinct in deployment systems.

---

# 32. Background Worker

The worker is a separate executable:

```text
cmd/worker
```

Its lifecycle is:

```text
Start
  │
  ▼
Load configuration
  │
  ▼
Connect PostgreSQL
  │
  ▼
Initialize services
  │
  ▼
Polling loop
  │
  ▼
Process eligible work
  │
  ▼
Wait
  │
  └── repeat
```

The process handles termination signals and stops cleanly.

---

# 33. Deployment Architecture

Gold Crown Intl supports container-based deployment.

```text
Dockerfile
   │
   ├── API image
   ├── Worker image
   ├── Bootstrap image
   └── Migration image
```

Kubernetes manifests live under:

```text
deploy/kubernetes
```

---

# 34. Kubernetes Topology

```text
                    Internet
                       │
                       ▼
                    Ingress
                       │
                       ▼
                API Service
                       │
              ┌────────┴────────┐
              ▼                 ▼
           API Pod           API Pod
              │                 │
              └────────┬────────┘
                       ▼
                  PostgreSQL

Worker Deployment
       │
       ▼
 PostgreSQL / Redis


Migration Job
       │
       ▼
   PostgreSQL


Bootstrap Job
       │
       ▼
   PostgreSQL
```

The concrete external PostgreSQL/Redis deployment may vary by environment.

---

# 35. Kubernetes Configuration

Non-confidential configuration is represented separately from secrets.

```text
ConfigMap
├── application settings
├── database host
├── database name
├── HTTP settings
├── Redis address
├── CORS
└── logging
```

Secrets include:

```text
database password
Redis password
authentication signing secrets
bootstrap administrator credentials
```

Normal workloads receive only the secrets they require.

---

# 36. Container Security

Runtime containers are intended to use defensive defaults including:

```text
non-root execution
no privilege escalation
dropped capabilities
read-only root filesystem
bounded resource requests/limits
```

Writable temporary storage can be mounted explicitly where required.

---

# 37. Migration Architecture

Database migrations are versioned under:

```text
migrations/
```

Each migration should normally have:

```text
NNNNNN_name.up.sql
NNNNNN_name.down.sql
```

The forward migration establishes schema changes.

The corresponding down migration reverses them when safe and supported.

Migrations should be reviewed together with the application code that depends on them.

---

# 38. Development Workflow

The intended development workflow is:

```text
edit
  │
  ▼
format
  │
  ▼
static analysis
  │
  ▼
tests
  │
  ▼
build
  │
  ▼
migration/integration validation
  │
  ▼
container build
```

The root Makefile provides consistent commands for these steps.

---

# 39. Testing Strategy

The architecture should support several testing levels.

## Unit Tests

Test isolated business rules.

Examples:

```text
validation
state transitions
retry policy
financial calculations
permission logic
```

## Repository Tests

Verify SQL behavior against PostgreSQL.

Examples:

```text
constraints
locking
idempotency
pagination
property isolation
```

## Service Tests

Verify workflows across mocked or test repositories/providers.

## Integration Tests

Exercise real PostgreSQL and other infrastructure boundaries.

## End-to-End Tests

Exercise complete API workflows once application composition and the web frontend are fully connected.

---

# 40. Failure Handling

Failures should be classified close to the boundary where their meaning is known.

For example:

```text
PostgreSQL error
      │
      ▼
Repository
      │
      ▼
Domain/AppError
      │
      ▼
HTTP safe response
```

Infrastructure error details should remain in internal logs rather than being returned directly to clients.

---

# 41. Idempotency

Operations that may be safely retried should use explicit idempotency where necessary.

Examples include:

```text
payment operations
notification creation
provider callbacks
external asynchronous requests
```

Idempotency is a business guarantee and should be enforced by durable state where appropriate, not solely by in-memory checks.

---

# 42. Auditability

Important state-changing operations should be auditable.

The audit domain exists independently so business domains do not each invent incompatible audit formats.

Audit records should describe important actions without becoming a storage location for credentials or unrestricted sensitive payloads.

---

# 43. Scaling Model

The architecture favors stateless API instances.

```text
                    Load Balancer
                        │
             ┌──────────┼──────────┐
             ▼          ▼          ▼
           API 1      API 2      API N
             │          │          │
             └──────────┼──────────┘
                        ▼
                    PostgreSQL
```

Background processing can similarly scale through database-backed work acquisition where concurrency semantics permit it.

---

# 44. Future Evolution

Possible future architectural additions may include:

```text
object storage
message/event broker
external secret manager
distributed tracing
metrics backend
report snapshots/warehouse
separate notification provider adapters
scheduled jobs
additional property integrations
```

These should be introduced when their operational benefit justifies the additional infrastructure.

The current architecture should not assume they already exist.

---

# 45. Known Development Gaps

The architecture is substantial, but several integration areas remain under development or require verification:

- complete API dependency composition across all domains
- concrete email delivery provider implementation
- bootstrap-admin integration with the users/auth domain
- verification of reporting SQL against the final database schema
- migration rollback completeness
- API integration tests
- database repository integration tests
- production secret management
- verified container registry configuration
- final ingress controller selection
- real Gold Crown Intl public hostname and TLS configuration
- production capacity/resource measurements
- frontend/backend integration

These are implementation tasks, not architectural claims of completed functionality.

---

# 46. Architectural Rules

The following rules should remain stable unless deliberately changed.

### Rule 1

Domain handlers do not own SQL.

### Rule 2

Repositories do not own HTTP behavior.

### Rule 3

Business workflows belong in services.

### Rule 4

Repositories use `database.Querier` where transaction participation is required.

### Rule 5

Cross-property access requires explicit authorization.

### Rule 6

Money is represented using exact integer minor units with explicit currency.

### Rule 7

Different currencies are not automatically summed.

### Rule 8

External provider credentials do not belong in domain records.

### Rule 9

External provider network calls should not unnecessarily hold database locks.

### Rule 10

Sensitive credentials are not written to application logs.

### Rule 11

Notification retries use durable persisted content.

### Rule 12

Reporting remains read-oriented until a deliberate persisted-report architecture is introduced.

### Rule 13

Command packages compose the application rather than implementing business rules.

### Rule 14

Production secrets are supplied externally and are not committed to the repository.

### Rule 15

Architecture documentation must distinguish implemented functionality from intended or incomplete functionality.

---

# 47. Summary

Gold Crown Intl is structured around explicit business-domain ownership with shared infrastructure beneath it.

The principal flow is:

```text
HTTP / Worker
      │
      ▼
Domain Boundary
      │
      ▼
Service
      │
      ▼
Repository
      │
      ▼
PostgreSQL
```

with cross-cutting concerns handled separately:

```text
authentication
authorization
logging
configuration
validation
transactions
audit
notifications
reporting
deployment
```

The goal is not merely to divide the repository into folders.

The goal is to preserve understandable boundaries as Gold Crown Intl grows into a larger hotel and property management platform.
