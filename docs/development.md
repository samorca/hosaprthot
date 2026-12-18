# Gold Crown Intl Development Guide

## 1. Purpose

This guide describes the local development workflow for the Gold Crown Intl platform.

It covers:

- development prerequisites
- repository navigation
- environment configuration
- PostgreSQL and Redis
- database migrations
- running the API
- running the worker
- testing
- formatting and static analysis
- building binaries
- Docker Compose
- container images
- Kubernetes validation
- troubleshooting
- contribution workflow

Gold Crown Intl is under active development. Some command entry points and external integrations are still being completed.

---

# 2. Repository Root

Development commands in this document assume the current directory is the repository root:

```text
gcirh/
```

The root currently contains:

```text
cmd/
deploy/
docs/
internal/
migrations/
scripts/
web/
Dockerfile
docker-compose.yml
go.mod
go.sum
Makefile
README.md
```

You can confirm your current directory with:

```bash
pwd
```

and inspect the repository with:

```bash
ls
```

---

# 3. Required Development Tools

The Go backend requires:

```text
Go
Git
PostgreSQL-compatible tooling
```

The containerized local environment additionally requires:

```text
Docker
Docker Compose
```

Migration scripts use the `migrate` command from `golang-migrate` when it is
available. Otherwise, they run the pinned `golang-migrate` CLI through Go,
which requires Go and may download the CLI on first use.

Kubernetes deployment work additionally requires:

```text
kubectl
```

Check the commonly required tools:

```bash
go version
git --version
docker --version
docker compose version
```

For Kubernetes work:

```bash
kubectl version --client
```

For migrations:

```bash
migrate -version
```

---

# 4. Go Module

The technical Go module is:

```text
gcirh
```

Download dependencies:

```bash
go mod download
```

Verify downloaded modules:

```bash
go mod verify
```

After intentionally changing dependencies:

```bash
go mod tidy
```

Do not run `go mod tidy` merely to hide unrelated compile errors. Review dependency changes before committing them.

---

# 5. Application Identity

The product/hotel identity is:

```text
Gold Crown Intl
```

The internal technical module remains:

```text
gcirh
```

This means imports should continue to look like:

```go
import "gcirh/internal/platform/database"
```

while deployment names may use:

```text
goldcrownintl-api
goldcrownintl-worker
```

---

# 6. Environment Configuration

Configuration is loaded from environment variables by:

```text
internal/platform/config
```

The primary variable groups are:

```text
APP_*
DEMO_DATA_ENABLED
HTTP_*
DB_*
REDIS_*
AUTH_*
CORS_*
LOG_*
WORKER_*
```

Local scripts may load:

```text
.env
```

and testing may additionally use:

```text
.env.test
```

These files should not contain production credentials committed to Git.

---

# 7. Example Local Environment

A local `.env` may contain values similar to:

```bash
APP_NAME=Gold Crown Intl
APP_ENV=development
APP_VERSION=dev
APP_TIMEZONE=Africa/Johannesburg

HTTP_HOST=0.0.0.0
HTTP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=gcirh
DB_PASSWORD=gcirh_development
DB_NAME=gcirh
DB_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=gcirh_redis_development
REDIS_DB=0

AUTH_ACCESS_TOKEN_SECRET=replace-this-development-secret
AUTH_REFRESH_TOKEN_SECRET=replace-this-development-secret
AUTH_ISSUER=goldcrownintl

CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
CORS_ALLOW_CREDENTIALS=true

LOG_LEVEL=debug
LOG_FORMAT=text

WORKER_POLL_INTERVAL=5s
WORKER_BATCH_SIZE=50
```

These are examples for local development only.

Do not reuse development secrets in deployed environments.

## Development Demo Showcase

The API seeds a dedicated `Gold Crown Demo Showcase` property when it starts
with `APP_ENV=development`. The seed runs once per version and creates
fictional room types, rooms in varied operational states, amenities, rates,
availability examples, guests, reservations, stays, housekeeping tasks,
maintenance work orders, invoices, and a sample cash payment.

The development script applies migrations before starting the API. If you run
the API directly, apply migrations first with `./scripts/migrate.sh up`.

The showcase property is linked to the default Gold Crown organization and is
publicly visible for local booking-page demonstrations. It does not modify
other properties, create staff accounts, or send notifications. Sample guest
addresses use the reserved `example.test` domain. Select **Gold Crown Demo
Showcase** in the property selector to view its operational records.

Demo seeding is enabled by default in development and rejected in other
environments. To disable it locally, set:

```bash
DEMO_DATA_ENABLED=false
```

The seed is additive and does not reset or overwrite demo records after its
initial successful run.

The showcase also includes an illustrative apartment. Its room search and
booking requests use the normal application against the separate demo property.

The showcase dining menu is seeded once with fictional dishes and prices. It
uses the same menu APIs and staff controls as other properties; demo items are
not inserted into live properties. Sample dining imagery is illustrative.
External payment processing, refunds and email delivery are blocked for that
property; a blocked action is reported as an error rather than a real
transaction. Existing uploaded website photos are preserved.

---

# 8. Sensitive Configuration

Never commit real:

```text
database passwords
Redis passwords
authentication signing secrets
API keys
SMTP credentials
OAuth tokens
TLS private keys
bootstrap administrator passwords
```

Also avoid printing these values during troubleshooting.

In particular, do not use:

```bash
set -x
```

around scripts handling secrets.

---

# 9. Local Infrastructure with Docker Compose

The root Compose file defines the local infrastructure/application stack:

```text
docker-compose.yml
```

Validate it:

```bash
docker compose config
```

or:

```bash
make compose-config
```

Start it:

```bash
docker compose up -d
```

or:

```bash
make compose-up
```

Build and start:

```bash
make compose-up-build
```

The Vite frontend is available at:

```text
http://localhost:5173
```

Its `/api` requests are proxied to the API container.

Inspect running containers:

```bash
make compose-ps
```

Follow API and worker logs:

```bash
make compose-logs
```

Stop the stack:

```bash
make compose-down
```

---

# 10. PostgreSQL

PostgreSQL is the primary persistent datastore.

Application database infrastructure lives under:

```text
internal/platform/database/
├── database.go
├── postgres.go
└── transaction.go
```

Repositories normally depend on:

```go
database.Querier
```

rather than directly depending on the PostgreSQL pool.

This allows repository methods to execute against either:

```text
normal connection pool
```

or:

```text
active transaction
```

---

# 11. Redis

Redis configuration already exists in the shared application configuration and local deployment definitions.

When adding Redis-backed functionality, keep domain policy outside the Redis infrastructure adapter.

Redis connection credentials should remain configuration secrets rather than domain data.

---

# 12. Database Migrations

Migration files are stored in:

```text
migrations/
```

Each migration should normally have matching files:

```text
NNNNNN_name.up.sql
NNNNNN_name.down.sql
```

Check the current migration version:

```bash
./scripts/migrate-status.sh
```

or:

```bash
make migrate-status
```

Apply pending migrations:

```bash
./scripts/migrate.sh up
```

or:

```bash
make migrate-up
```

Roll back one migration:

```bash
make migrate-down
```

Create a new migration:

```bash
make migrate-create NAME=create_example
```

---

# 13. Migration Discipline

When changing the database schema:

1. Create a new migration.
2. Write the forward migration.
3. Write the corresponding reverse migration when safely possible.
4. Run the forward migration.
5. Verify the schema.
6. Test rollback.
7. Apply forward migration again.
8. Run repository and application tests.

Do not rewrite already-applied production migrations merely because a schema change is needed.

Create a new migration instead.

---

# 14. Run the API

Directly:

```bash
go run ./cmd/api
```

or:

```bash
make api
```

The API includes platform endpoints:

```text
GET /healthz
GET /readyz
```

For example:

```bash
curl http://localhost:8080/healthz
```

and:

```bash
curl http://localhost:8080/readyz
```

Some domain composition is still under development, so successful startup of the infrastructure layer does not by itself prove every business endpoint is wired.

---

# 15. Run the Worker

Directly:

```bash
go run ./cmd/worker
```

or:

```bash
make worker
```

The worker currently provides the background-process lifecycle:

```text
configuration
logging
database connection
transaction manager
polling
signal handling
graceful cancellation
```

Concrete external notification delivery still requires a configured email sender adapter.

---

# 16. Combined Development Startup

The development script is:

```text
scripts/dev.sh
```

Run:

```bash
make dev
```

or:

```bash
./scripts/dev.sh
```

It coordinates development dependencies, migrations, API, and worker processes.

Optional controls include:

```bash
DEV_SKIP_DOCKER=true ./scripts/dev.sh
```

```bash
DEV_SKIP_WORKER=true ./scripts/dev.sh
```

```bash
DEV_SKIP_MIGRATIONS=true ./scripts/dev.sh
```

---

# 17. Formatting

Format all Go files:

```bash
make fmt
```

Check formatting without modifying files:

```bash
make fmt-check
```

For one file:

```bash
gofmt -w path/to/file.go
```

Before committing Go code, the source should be formatted.

---

# 18. Static Analysis

Run:

```bash
go vet ./...
```

or:

```bash
make vet
```

Static-analysis failures should be investigated rather than suppressed automatically.

---

# 19. Tests

Run the project's test workflow:

```bash
make test
```

or:

```bash
./scripts/test.sh
```

The script performs checks including:

```text
formatting
module verification
shell syntax
migration pairs
go vet
Go tests
command builds
```

---

# 20. Race Detector

Run:

```bash
make test-race
```

Equivalent:

```bash
TEST_RACE=true ./scripts/test.sh
```

The race detector is especially useful for:

```text
workers
shared caches
concurrent services
HTTP-related shared state
```

---

# 21. Coverage

Run:

```bash
make test-coverage
```

or:

```bash
TEST_COVERAGE=true ./scripts/test.sh
```

Coverage is a diagnostic metric.

A high percentage alone does not prove that important business behavior is correctly tested.

---

# 22. Full Quality Check

Run:

```bash
make check
```

This provides the normal pre-commit quality path.

When something fails, fix the first meaningful failure before interpreting downstream failures.

For example, a compilation failure can cause many packages to fail without those packages independently containing defects.

---

# 23. Building

Build all command binaries:

```bash
make build
```

The expected artifact directory is:

```text
bin/
```

Individual builds:

```bash
make build-api
```

```bash
make build-worker
```

```bash
make build-bootstrap
```

Clean generated binaries:

```bash
make clean
```

---

# 24. Docker Images

The root `Dockerfile` contains build targets for:

```text
api
worker
bootstrap-admin
migrate
```

Build all:

```bash
make images
```

Build only the API:

```bash
make image-api
```

Build only the worker:

```bash
make image-worker
```

Build the administrator bootstrap image:

```bash
make image-bootstrap
```

Build the migration image:

```bash
make image-migrate
```

---

# 25. Docker Image Architecture

The Dockerfile uses separate build and runtime stages.

Conceptually:

```text
Go source
   │
   ▼
Go builder
   │
   ▼
compiled executable
   │
   ▼
minimal runtime image
```

The runtime image should not require the complete Go development toolchain.

---

# 26. Kubernetes Manifest Development

Kubernetes configuration lives in:

```text
deploy/kubernetes/
```

Render the Kustomize configuration:

```bash
make k8s-render
```

Validate without applying:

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

Do not apply the sample secret as if it contained production credentials.

---

# 27. Bootstrap Administrator

Local bootstrap configuration uses:

```text
BOOTSTRAP_ADMIN_EMAIL
BOOTSTRAP_ADMIN_PASSWORD
BOOTSTRAP_ADMIN_FIRST_NAME
BOOTSTRAP_ADMIN_LAST_NAME
```

Apply migrations before bootstrapping:

```bash
./scripts/migrate.sh up
```

Create the administrator and initial property:

```bash
./scripts/bootstrap-admin.sh
./scripts/bootstrap-property.sh
```

The property bootstrap reads `BOOTSTRAP_PROPERTY_*` settings, verifies the
active Administrator account, and attaches an explicit property membership.
The default property is Gold Crown International Hotel in Johannesburg,
using `Africa/Johannesburg` and `ZAR`.

Migration `000022_create_organizations` creates the initial **Gold Crown Intl**
organization and associates existing non-deleted properties with it. The
bootstrap process assigns the initial Administrator as an organization owner
and links the bootstrap property. Organization owners and administrators can
manage group profile/settings, organization membership, and branch links from
the **Organizations** screen. Organization roles are separate from property
memberships: adding a group member does not by itself grant access to
reservations or other property operations. Organization owners and
administrators can access branches in their group subject to their global
property permissions; other group members need explicit branch membership.

Platform Administrators can create additional organizations. The creator
becomes the new organization's owner. Organization owners and administrators
can create branches directly from the organization screen; branch creation and
organization association are committed together. New branches start inactive
until configured and activated. Existing properties can also be linked using
their property ID; a property can belong to only one organization at a time.
Use **Branch staff access** to grant organization members property membership;
these assignments are required before their existing role permissions can be
used for branch operations.

Migration `000023_create_brands` creates a default **Gold Crown Intl** brand and
assigns the existing organization properties to it. Organizations can create
additional brands from **Brand management**, configure a logo/color and
standards, and maintain shared check-in/out, cancellation, and minimum-age
policies. Brand policies are defaults applied to new branches only; they do not
silently overwrite settings on existing properties. Brand standards are
centrally maintained guidance and are not an automated compliance audit.

Each property can be assigned to at most one brand belonging to its
organization. Unlinking a property from its organization also removes its brand
assignment. Brand operational reports aggregate reservations, stays, room
states, and property counts across assigned properties for an explicit
RFC3339 period (up to five years). Financial reports aggregate invoices by
currency and require the separate `reporting.financial.read` permission;
organization owners and administrators are granted that organization-scoped
access.

Organization, brand, and branch configuration inheritance is field-based:
organization settings are defaults, brand values override only the fields they
set, and branch overrides have final precedence. Configuration is available
from the organization and brand management screens and the property
configuration endpoint (`GET/PUT /api/v1/properties/{id}/configuration`).
The response includes the effective values, branch overrides, and the source
of each effective field. Sending `{ "overrides": {} }` clears branch overrides
and resumes inheritance.

Configuration uses these optional sections and fields:

```json
{
  "reservation": {
    "confirmation_required": true,
    "cancellation_window_hours": 24,
    "cancellation_policy": "Cancellation policy text"
  },
  "tax": {
    "enabled": true,
    "rate_basis_points": 1500,
    "prices_include_tax": false
  },
  "guest_communication": {
    "confirmation_email_enabled": true,
    "pre_arrival_hours": 24,
    "sender_name": "Hotel",
    "reply_to_email": "reservations@example.com"
  },
  "housekeeping": {
    "checkout_clean_required": true,
    "stayover_clean_interval_days": 1,
    "inspection_required": true,
    "standards": ["restock amenities", "inspect bathroom"]
  }
}
```

These settings currently provide validated, inherited configuration and
branch-level override management. Existing reservation, tax, email, and
housekeeping workflows do not yet enforce every setting; their integration
remains domain-specific follow-up work.

---

# 28. Working on a Domain

When implementing a domain, work through its own files deliberately.

A common sequence is:

```text
model
  │
errors
  │
validation
  │
repository interface
  │
PostgreSQL repository
  │
service
  │
handler
  │
routes
```

Do not create a file merely because another domain has one.

Use the file only when the domain needs that responsibility.

---

# 29. Model Changes

When changing a model, ask:

```text
Does this state belong to this domain?
Does persistence need to change?
Does validation need to change?
Does reporting need to change?
Does the API contract change?
Does the state transition remain valid?
```

A field addition often has consequences beyond `model.go`.

---

# 30. Repository Changes

Repository implementations should:

- use parameterized SQL
- maintain property isolation
- correctly translate no-row cases
- inspect constraint failures when relevant
- check row-iteration errors
- keep transaction ownership outside repositories unless explicitly designed otherwise

Avoid dynamically constructing SQL from untrusted raw values.

Dynamic filter clauses should still use bound query parameters.

---

# 31. Service Changes

Services own workflows.

A service should decide:

```text
which state transitions are allowed
when a transaction is necessary
which repositories participate
whether external work happens before/after commit
```

A service should not expose database implementation details to HTTP handlers.

---

# 32. Handler Changes

Handlers should focus on protocol translation:

```text
HTTP
  │
  ▼
typed application input
  │
  ▼
service
  │
  ▼
HTTP response
```

Handlers should not contain raw persistence logic.

---

# 33. Error Handling

Public HTTP errors should use stable application errors.

Raw errors potentially containing:

```text
SQL
database names
network addresses
provider payloads
credentials
stack traces
```

must not be copied directly into client responses.

Internal diagnostics belong in structured logs.

---

# 34. Logging During Development

Use the configured structured logger instead of adding uncontrolled `fmt.Printf` diagnostics to application paths.

Useful fields include:

```text
request_id
property_id
user_id
reservation_id
room_id
payment_id
component
operation
```

Never log passwords or tokens for convenience while debugging.

---

# 35. HTTP Middleware

The shared HTTP layer includes middleware for concerns such as:

```text
recovery
request IDs
access logs
security headers
CORS
```

Ordering matters.

When changing middleware composition, consider both request and response flow.

---

# 36. Debugging Build Failures

Start with:

```bash
go test ./...
```

If the output is large, identify the first real compiler failure.

Then test the smallest affected package:

```bash
go test ./internal/<domain>
```

For example:

```bash
go test ./internal/reporting
```

After fixing the package:

```bash
go test ./...
```

The concurrent login-lockout integration test runs only when
`GCIRH_TEST_DATABASE_URL` points to an isolated PostgreSQL database named
`gcirh_test`. The test creates and removes its own schema; never point it at
live hotel data.

```bash
go test ./internal/users -run '^TestConcurrentFailedLoginsPostgres$' -count=1
```

Do not assume dozens of downstream failures represent dozens of independent defects.

---

# 37. Debugging PostgreSQL

Confirm the local container:

```bash
docker compose ps postgres
```

Inspect logs:

```bash
docker compose logs postgres
```

Check migrations:

```bash
make migrate-status
```

When using Docker Compose, remember:

```text
host machine DB_HOST
```

and:

```text
container-to-container DB_HOST
```

are different networking contexts.

Inside Compose, PostgreSQL is reached using its service name:

```text
postgres
```

---

# 38. Debugging Redis

Check container state:

```bash
docker compose ps redis
```

Inspect logs:

```bash
docker compose logs redis
```

Inside Compose, Redis is reached using:

```text
redis
```

rather than `localhost`.

---

# 39. Host vs Container Networking

This distinction is important.

From the host:

```text
localhost:5432   -> PostgreSQL port exposed by Compose
localhost:6379   -> Redis port exposed by Compose
localhost:8080   -> API port exposed by Compose
```

From another container on the Compose network:

```text
postgres:5432
redis:6379
api:8080
```

Using `localhost` from one container refers to that container itself.

---

# 40. WSL Development

When developing in Debian/Linux under WSL, keep track of whether a command operates on:

```text
the WSL filesystem
the Windows filesystem
Docker
Kubernetes
```

For active Go development, keeping the repository in the Linux/WSL filesystem generally avoids unnecessary cross-filesystem complexity.

Always confirm the current directory before destructive filesystem commands.

---

# 41. Shell Scripts

Validate individual scripts with:

```bash
bash -n scripts/example.sh
```

Validate all current project scripts through:

```bash
make test
```

Operational scripts should normally use:

```bash
set -Eeuo pipefail
```

when their semantics allow it.

Never enable command tracing around credentials.

---

# 42. Making Changes Safely

A practical implementation workflow is:

```text
1. identify exact file
2. inspect surrounding interfaces
3. implement one responsibility
4. gofmt
5. test affected package
6. test repository
7. inspect diff
8. commit
```

This is preferable to changing many unrelated files before compiling.

---

# 43. Git Review

Before committing:

```bash
git status
```

Review changes:

```bash
git diff
```

For staged changes:

```bash
git diff --cached
```

Check that no secret file or generated credential has accidentally entered the change set.

---

# 44. Files That Should Not Contain Production Secrets

Examples include:

```text
README.md
docs/*
docker-compose.yml
deploy/kubernetes/configmap.yaml
deploy/kubernetes/secret.example.yaml
source files
Git history
```

Production secret material belongs in the selected secret-management/deployment mechanism.

---

# 45. Known Current Development Gaps

Developers should currently be aware of these incomplete or verification-sensitive areas:

```text
API domain composition
notification email provider adapter
bootstrap-admin domain integration
reporting SQL/schema verification
migration rollback completeness
integration tests
end-to-end tests
production secrets
real container registry
real public hostname
TLS setup
frontend/backend completion
```

Do not work around these gaps by silently introducing fake production behavior.

Implement the missing boundary explicitly.

---

# 46. Useful Make Targets

Show all primary development commands:

```bash
make help
```

Frequently used commands:

```bash
make dev
make fmt
make check
make test
make build
make migrate-up
make migrate-status
make compose-up-build
make compose-logs
make images
make k8s-validate
```

---

# 47. Recommended Pre-Commit Sequence

For normal Go changes:

```bash
make fmt
make check
```

For infrastructure changes, additionally validate the relevant tooling.

Docker Compose:

```bash
make compose-config
```

Kubernetes:

```bash
make k8s-validate
```

Docker image changes:

```bash
make images
```

Database changes:

```bash
make migrate-up
```

and verify the corresponding rollback path in an appropriate development/test database.

---

# 48. Development Principle

Gold Crown Intl should be developed incrementally.

Prefer:

```text
one clear component
      │
      ▼
compile
      │
      ▼
test
      │
      ▼
continue
```

over:

```text
many speculative components
      │
      ▼
large unresolved integration failure
```

The purpose of the domain-oriented structure is not only organization.

It gives developers small boundaries that can be understood, tested, and evolved independently while remaining part of one coherent platform.
