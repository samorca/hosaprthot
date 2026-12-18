# Gold Crown Intl

Gold Crown Intl is a hotel and property management platform built around a modular Go backend, PostgreSQL persistence, background processing, operational and financial reporting, and a web application.

The repository is structured so that core hotel business domains remain separated while sharing common platform infrastructure for configuration, database access, authentication, HTTP handling, logging, validation, and deployment.

> **Development status**
>
> Gold Crown Intl is under active development. The repository contains the core domain architecture, database migrations, platform infrastructure, reporting, deployment manifests, and command entry points. Some application composition and external-provider integrations are still being completed and should not yet be treated as production-ready.

---

## Architecture

The backend follows a domain-oriented architecture:

```text
                    Clients
                       │
                       ▼
                 HTTP / API
                       │
                       ▼
              Domain Handlers
                       │
                       ▼
               Domain Services
                       │
                       ▼
                Repositories
                       │
                       ▼
              database.Querier
                  /         \
                 /           \
           pgx pool         pgx.Tx
                 \           /
                  \         /
                   PostgreSQL
```

Cross-cutting platform components live under:

```text
internal/platform/
```

Business functionality lives in dedicated domain packages under:

```text
internal/
```

---

# Core Domains

Gold Crown Intl currently organizes the backend into the following domains:

```text
internal/
├── audit
├── auth
├── availability
├── billing
├── guests
├── housekeeping
├── maintenance
├── notifications
├── payments
├── platform
├── pricing
├── properties
├── reporting
├── reservations
├── rooms
├── stays
└── users
```

These packages are intentionally separated so business rules do not accumulate inside a single application service.

---

## Properties

The property domain owns hotel/property-level information.

Other operational resources are scoped to a property where appropriate.

## Organizations and Scoped Staff Access

Organizations group brands and properties. Organization settings inherit through
brand defaults to property overrides. Staff can hold an organization role for
group-wide access or a different property role at each assigned branch.

Property routes authorize each request against the role's permission grants.
Organization-level grants apply only to properties linked to that organization;
direct property memberships apply only to their assigned branch. Legacy
property memberships without a recognized role are migrated as `PROPERTY_STAFF`,
which is limited to property and room visibility until an authorized manager
assigns a branch role.

Organization and branch membership roles are managed in the Organizations
interface. The available role grants are defined by migration `000025`.
The post-login Central Hub selects a platform-wide view for administrators, an
organization-wide operational overview for owners and CEOs, and an assigned
task list for housekeepers. CEO membership is read-only and is defined by
migration `000036`; owners remain limited to their own organizations.

---

## Rooms

The room domain manages hotel room inventory and room state.

Rooms feed several other parts of the platform, including:

```text
availability
reservations
stays
housekeeping
maintenance
reporting
```

---

## Availability

Availability represents whether inventory can be offered for a requested period.

It remains separate from reservations so availability calculations and booking state do not become the same concept.

---

## Pricing

Pricing owns rate and price-related business rules.

The pricing domain is kept distinct from reservations and billing so quoted prices, booked reservations, invoiced amounts, and collected payments can remain separate concepts.

---

## Reservations

Reservations represent booking intent and booking lifecycle.

Reservations integrate with:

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

---

## Guests

The guest domain owns guest-related records used by reservations and stays.

Sensitive guest information should not be written into unrestricted application logs.

---

## Stays

The stay domain represents the operational occupancy lifecycle associated with guests and rooms.

Typical reporting views include:

```text
checked in
checked out
in house
```

---

## Housekeeping

Housekeeping tracks operational cleaning work associated with hotel inventory.

Housekeeping data contributes to operational reporting but remains independently owned by its domain.

---

## Maintenance

Maintenance tracks property and room maintenance activity.

Maintenance information remains separate from room state so maintenance workflows can evolve without turning the room model into a workflow engine.

---

# Financial Architecture

Gold Crown Intl separates billing from payment processing.

```text
Reservation / Stay
        │
        ▼
      Billing
        │
        ▼
      Invoice
        │
        ▼
      Payment
        │
        └── Refund
```

## Billing

Billing owns invoice-side accounting information such as:

```text
invoiced amount
paid amount
outstanding amount
```

## Payments

Payments own collection activity.

Reporting intentionally distinguishes:

```text
amount invoiced
```

from:

```text
cash collected
```

because they are not equivalent financial measurements.

Payment reporting can represent:

```text
gross collected
refunded
net collected
```

Monetary reporting is grouped by currency rather than combining unrelated currencies into one total.

Paystack hosted checkout is configured through environment variables. Reservation
payment links use the saved reservation amount, queue a Brevo payment request,
and confirm the reservation after a signed, provider-verified success webhook.
Pending reservations hold inventory until their configured expiry; the worker
releases inventory for expired holds.

---

# Notifications

The notification system separates message creation from delivery.

```text
Business Event
     │
     ▼
Notification Template
     │
     ▼
Render once
     │
     ▼
Persist rendered content
     │
     ▼
Delivery Queue
     │
     ▼
Email Sender
   /       \
  ▼         ▼
SENT      FAILED
             │
             ▼
           retry
```

A notification contains a durable rendered payload.

This means a retry does not silently change because somebody modified the original template after the notification was queued.

The notification lifecycle includes:

```text
PENDING
   │
   ▼
PROCESSING
   │
   ├── SENT
   │
   ├── FAILED
   │      │
   │      └── retry when eligible
   │
   └── CANCELLED
```

Provider credentials, SMTP passwords, API secrets, and authorization tokens must not be stored in notification records or notification metadata.

---

# Reporting

Reporting is primarily a read-model layer over existing operational data.

It does not duplicate the source-of-truth domain records.

```text
Reservations ──────┐
Stays ─────────────┤
Rooms ─────────────┤
Housekeeping ──────┤
Maintenance ───────┼──► Reporting
Billing ───────────┤
Payments ──────────┘
```

Current report models include:

```text
PropertySummary
DashboardSummary
OperationalReport
FinancialReport
TrendReport
```

Operational reporting includes projections such as:

```text
reservations
stays
occupancy
room status
housekeeping
maintenance
```

Financial reporting keeps invoice and payment perspectives separate.

---

# Database

Gold Crown Intl uses PostgreSQL through `pgx`.

Shared database infrastructure lives in:

```text
internal/platform/database/
├── database.go
├── postgres.go
└── transaction.go
```

Repositories depend on the shared:

```go
database.Querier
```

interface.

This allows repository methods to execute against either:

```text
normal PostgreSQL connection pool
```

or:

```text
active PostgreSQL transaction
```

without changing repository APIs.

---

## Transactions

The transaction layer follows:

```text
BEGIN
  │
  ▼
business operation
  │
  ├── success ──► COMMIT
  │
  └── failure ──► ROLLBACK
```

External network operations should generally not be executed while holding unnecessary database locks.

For example, notification delivery follows:

```text
BEGIN
  │
mark notification PROCESSING
  │
COMMIT
  │
  ▼
external email provider
  │
  ▼
BEGIN
  │
mark SENT or FAILED
  │
COMMIT
```

---

# Database Migrations

Migrations are stored under:

```text
migrations/
```

Current migration sequence:

```text
000001  platform foundation
000002  users
000003  auth sessions
000004  RBAC
000005  RBAC seed
000006  properties
000007  rooms
000008  pricing
000009  availability
000010  reservations
000011  guests
000012  housekeeping
000013  maintenance
000014  billing
000015  payments
000016  audit
000017  notifications
000018  property memberships
000019  stays
000020  dashboard permissions
000021  guest travel countries
000022  organizations
000023  brands
000024  inherited configuration
000025  scoped staff roles
000026  payment checkout URLs
000027  reservation hold expiry
000028  payment-reservation links
000029  encrypted guest identity records and retention
000030  guest identity permissions and staff roles
000031  staff profiles
000032  website images
000033  operational dashboard permission
000034  scoped audit access
000035  staff PIN login
000036  CEO organization role and Central Hub permissions
```

Run pending migrations:

```bash
make migrate-up
```

Check the current migration version:

```bash
make migrate-status
```

Roll back one migration:

```bash
make migrate-down
```

Create a migration:

```bash
make migrate-create NAME=create_example
```

---

# Command Applications

Gold Crown Intl has three Go command entry points:

```text
cmd/
├── api/
│   └── main.go
├── bootstrap-admin/
│   └── main.go
└── worker/
    └── main.go
```

## API

The API executable owns:

```text
configuration
logging
database initialization
dependency composition
HTTP routing
middleware
server lifecycle
graceful shutdown
```

Platform health endpoints are:

```text
GET /healthz
GET /readyz
```

`/healthz` is intended for process liveness.

`/readyz` checks whether the application should currently receive traffic.

---

## Worker

The worker owns asynchronous/background processing.

The worker lifecycle already provides:

```text
configuration
logging
PostgreSQL
transactions
polling
signal handling
graceful cancellation
```

Concrete external delivery-provider integration is still being completed.

---

## Bootstrap Administrator

The administrator bootstrap creates the initial Gold Crown International Hotel
administrator through the normal user/authentication domain rules. The
password is hashed with Argon2id, and the active account receives
the seeded Administrator role. After applying database migrations, run:

```bash
./scripts/bootstrap-admin.sh
./scripts/bootstrap-property.sh
```

The property bootstrap creates or verifies the initial Johannesburg property
and grants the Administrator an explicit property membership. Defaults can be
overridden with the `BOOTSTRAP_PROPERTY_*` environment variables documented in
[.env.example](./.env.example).

---

# Configuration

Runtime configuration is loaded through environment variables.

Major configuration groups include:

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

Example database variables:

```text
DB_HOST
DB_PORT
DB_USER
DB_PASSWORD
DB_NAME
DB_SSLMODE
DB_MAX_OPEN_CONNS
DB_MAX_IDLE_CONNS
DB_CONN_MAX_LIFETIME
DB_CONN_MAX_IDLE_TIME
```

Authentication secrets must never be committed to source control.

---

# Local Development

## Requirements

The local development workflow expects:

```text
Go
Docker
Docker Compose
PostgreSQL migration CLI
```

Kubernetes tooling is required only when working with Kubernetes deployment manifests.

---

## Start Development Environment

```bash
make dev
```

or directly:

```bash
./scripts/dev.sh
```

The development helper coordinates local dependencies, migrations, API, and worker processes.

---

# Docker Compose

The local stack is defined in:

```text
docker-compose.yml
```

It includes:

```text
PostgreSQL
Redis
migration runner
Gold Crown Intl API
Gold Crown Intl worker
```

Validate Compose:

```bash
make compose-config
```

Build and start:

```bash
make compose-up-build
```

Inspect:

```bash
make compose-ps
```

Follow application logs:

```bash
make compose-logs
```

Stop:

```bash
make compose-down
```

---

# Building

Build all Go executables:

```bash
make build
```

Artifacts are generated under:

```text
bin/
├── gcirh-api
├── gcirh-worker
└── gcirh-bootstrap-admin
```

Build only the API:

```bash
make build-api
```

Build only the worker:

```bash
make build-worker
```

---

# Container Images

The root `Dockerfile` contains multiple build targets:

```text
api
worker
bootstrap-admin
migrate
```

Build every image:

```bash
make images
```

Or individually:

```bash
make image-api
make image-worker
make image-bootstrap
make image-migrate
```

The runtime images are separated from the Go compilation stage.

---

# Kubernetes

Kubernetes manifests live under:

```text
deploy/kubernetes/
```

Current structure:

```text
deploy/kubernetes/
├── namespace.yaml
├── configmap.yaml
├── secret.example.yaml
├── api-deployment.yaml
├── api-service.yaml
├── worker-deployment.yaml
├── migration-job.yaml
├── bootstrap-admin-job.yaml
├── ingress.yaml
└── kustomization.yaml
```

Render the deployment:

```bash
make k8s-render
```

Client-side validation:

```bash
make k8s-validate
```

Apply the namespace:

```bash
make k8s-namespace
```

Apply the normal workload:

```bash
make k8s-apply
```

The sample Secret manifest is not intended to contain real production credentials.

---

# Scripts

Developer and operational scripts live under:

```text
scripts/
├── bootstrap-admin.sh
├── bootstrap-property.sh
├── build.sh
├── dev.sh
├── migrate.sh
├── migrate-down.sh
├── migrate-status.sh
└── test.sh
```

---

# Testing

Run the complete project test workflow:

```bash
make test
```

Run static analysis:

```bash
make vet
```

Run the race detector:

```bash
make test-race
```

Run coverage:

```bash
make test-coverage
```

Run the broader quality check:

```bash
make check
```

---

# Security Principles

Gold Crown Intl should maintain the following boundaries throughout development.

## Credentials

Never commit:

```text
database passwords
Redis passwords
JWT/token signing secrets
SMTP passwords
provider API keys
OAuth tokens
administrator bootstrap passwords
TLS private keys
```

## Logging

Application logs should not contain:

```text
passwords
authentication tokens
session secrets
payment credentials
raw authorization headers
sensitive guest information
```

## Containers

Deployment manifests are designed around:

```text
non-root containers
dropped Linux capabilities
no privilege escalation
read-only root filesystems
explicit resource limits
```

where supported by the workload.

## Authorization

Property-level access and financial-reporting access should remain independently enforceable.

Background worker endpoints and global template administration should not be exposed as ordinary property-user operations.

---

# Repository Layout

```text
.
├── cmd/
│   ├── api/
│   ├── bootstrap-admin/
│   └── worker/
│
├── deploy/
│   └── kubernetes/
│
├── docs/
│
├── internal/
│   ├── audit/
│   ├── auth/
│   ├── availability/
│   ├── billing/
│   ├── guests/
│   ├── housekeeping/
│   ├── maintenance/
│   ├── notifications/
│   ├── payments/
│   ├── platform/
│   ├── pricing/
│   ├── properties/
│   ├── reporting/
│   ├── reservations/
│   ├── rooms/
│   ├── stays/
│   └── users/
│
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

---

# Development Status

The project should currently be treated as an actively developing platform rather than a finished production release.

Areas that still require completion or verification include:

- final API dependency composition across all domains
- concrete notification email-provider integration
- final bootstrap-admin integration with the user/auth domain
- verification of reporting SQL against the definitive production schema
- migration rollback completeness
- integration and end-to-end testing
- production secret-management integration
- real container registry configuration
- real public hostname and TLS configuration
- measured production resource sizing
- frontend integration under `web/`

These should be completed and tested before describing the platform as production-ready.

---

# Project Identity

**Hotel:** Gold Crown Intl

**Technical repository/module:** `gcirh`

The technical module name may remain `gcirh` internally while Gold Crown Intl is used as the product and deployment identity.

---

## Next Documentation

More detailed documentation belongs under:

```text
docs/
├── architecture.md
├── development.md
├── configuration.md
├── database.md
├── api.md
├── deployment.md
├── security.md
└── operations.md
```
