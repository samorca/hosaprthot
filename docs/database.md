# Gold Crown Intl Database Architecture

## 1. Overview

Gold Crown Intl uses PostgreSQL as its primary durable datastore.

The database contains the persistent state for hotel/property operations including:

```text
users
authentication sessions
RBAC
properties
rooms
pricing
availability
reservations
guests
housekeeping
maintenance
billing
payments
audit
notifications
```

The reporting layer reads from these operational sources rather than maintaining a second source of truth.

---

# 2. Database Infrastructure

Shared PostgreSQL infrastructure lives under:

```text
internal/platform/database/
├── database.go
├── postgres.go
└── transaction.go
```

Responsibilities are separated as follows.

```text
database.go
├── common interfaces
├── Querier
├── transaction interfaces
├── PostgreSQL error classification
└── SQLSTATE helpers

postgres.go
├── pgx connection pool
├── PostgreSQL configuration
├── health checks
├── pool statistics
└── shutdown

transaction.go
├── BEGIN
├── COMMIT
├── ROLLBACK
└── transaction isolation helpers
```

---

# 3. PostgreSQL Driver

The backend uses pgx.

Application repositories should not normally depend directly on the concrete connection pool.

Instead they depend on:

```go
database.Querier
```

---

# 4. Querier

The core query abstraction is:

```go
type Querier interface {
    Exec(
        ctx context.Context,
        sql string,
        arguments ...any,
    ) (pgconn.CommandTag, error)

    Query(
        ctx context.Context,
        sql string,
        args ...any,
    ) (pgx.Rows, error)

    QueryRow(
        ctx context.Context,
        sql string,
        args ...any,
    ) pgx.Row
}
```

Conceptually:

```text
                   database.Querier
                          │
              ┌───────────┴───────────┐
              │                       │
              ▼                       ▼
       PostgreSQL Pool              pgx.Tx
              │                       │
              └───────────┬───────────┘
                          ▼
                      Repository
```

This is important because repositories can participate in transactions without requiring separate transactional repository implementations.

---

# 5. Repository Pattern

Each persistent domain normally defines its storage requirements through an interface.

Example:

```go
type Repository interface {
    Create(...)
    GetByID(...)
    Update(...)
}
```

PostgreSQL implementations then live in:

```text
postgres_repository.go
```

The repository layer translates between:

```text
domain models
     │
     ▼
SQL
     │
     ▼
PostgreSQL
```

Repositories should not own HTTP behavior.

---

# 6. Repository Parameters

A typical repository method accepts:

```go
ctx context.Context
```

and:

```go
db database.Querier
```

Example:

```go
func (r *PostgresRepository) GetByID(
    c*x context.Context,
    db database*Querier,
    id identifiers.ID,
) (*Model, error)
```

This allows the caller to supply either the normal database wrapper or an active transaction.

---

# 7. Transaction Ownership

Services generally own business transaction boundaries.

For example:

```text
Service
   │
   ▼
BEGIN
   │
   ▼
Repository A
   │
   ▼
Repository B
   │
   ▼
COMMIT
```

This is preferable to each repository independently starting its own transaction when several changes belong to one business operation.

---

# 8. Transaction Manager

The shared transaction manager provides:

```go
WithinTransaction(...)
```

and:

```go
WithinTransactionOptions(...)
```

Additional helpers include isolation-specific operations such as:

```text
READ COMMITTED
REPEATABLE READ
SERIALIZABLE
READ ONLY
```

The correct isolation level depends on the business operation.

Higher isolation should not be selected automatically without understanding its concurrency and retry implications.

---

# 9. Successful Transaction

```text
BEGIN
  │
  ▼
callback
  │
  ▼
success
  │
  ▼
COMMIT
```

---

# 10. Failed Transaction

```text
BEGIN
  │
  ▼
callback
  │
  ▼
error
  │
  ▼
ROLLBACK
```

If application code panics while a transaction is active, cleanup should still attempt rollback before the panic propagates.

---

# 11. External Calls and Transactions

Avoid unnecessarily keeping database transactions open during slow external network operations.

For example, notification delivery should follow:

```text
BEGIN
  │
  ▼
lock notification
  │
  ▼
mark PROCESSING
  │
  ▼
COMMIT
  │
  ▼
external email API
  │
  ▼
BEGIN
  │
  ▼
mark SENT / FAILED
  │
  ▼
COMMIT
```

Rather than:

```text
BEGIN
  │
  ▼
external network request
  │
  ▼
wait
  │
  ▼
COMMIT
```

This reduces unnecessarily long lock lifetimes.

---

# 12. Concurrency

Some workflows require database-backed concurrency control.

Examples include:

```text
reservation inventory
payment state transitions
notification queue acquisition
idempotent operations
```

Where a record transition must be exclusive, repository queries can obtain row-level locks inside a transaction.

---

# 13. Background Queue Acquisition

Notification queue workers are designed around locked acquisition.

Conceptually:

```text
Worker A                  Worker B
   │                         │
   ▼                         ▼
BEGIN                     BEGIN
   │                         │
   ▼                         ▼
Acquire rows             Acquire rows
   │                         │
   ▼                         ▼
A, B locked             skips A, B
   │                         │
   ▼                         ▼
PROCESSING               C, D
   │                         │
   ▼                         ▼
COMMIT                    COMMIT
```

This prevents workers from intentionally processing the same acquired records concurrently.

---

# 14. Idempotency

Some operations may be retried by clients, infrastructure, or workers.

Those operations should use durable idempotency where necessary.

Examples include:

```text
notification creation
payment operations
external callbacks
```

A process-local in-memory map alone is not sufficient when multiple API replicas may execute concurrently.

---

# 15. SQL Parameters

Application values should be passed as SQL parameters.

Prefer:

```sql
SELECT *
FROM reservations
WHERE property_id = $1
  AND id = $2
```

with bound values.

Do not concatenate untrusted values into SQL strings.

---

# 16. Dynamic Queries

Dynamic filtering may require constructing portions of a SQL statement.

The dynamic portion should represent controlled SQL structure while user values remain parameters.

Conceptually:

```text
controlled application clause
        +
bound parameter placeholder
```

not:

```text
raw request value copied into SQL
```

---

# 17. PostgreSQL Errors

The shared database package supports extracting PostgreSQL errors and inspecting SQLSTATE codes.

Common classifications include:

```text
23505  unique violation
23503  foreign-key violation
23502  NOT NULL violation
23514  CHECK violation
40001  serialization failure
40P01  deadlock detected
```

Repository code may use these classifications to translate database failures into stable domain/application errors.

Raw PostgreSQL errors should not be returned directly to HTTP clients.

---

# 18. No Rows

A query returning no row is a normal repository condition in many lookup operations.

The database package exposes:

```go
database.IsNoRows(err)
```

Domain repositories should translate this into the appropriate domain error.

For example:

```text
database no rows
      │
      ▼
reservation not found
```

rather than exposing `pgx.ErrNoRows` to clients.

---

# 19. Result-Set Errors

When iterating query results:

```go
rows, err := db.Query(...)
```

repository code must handle both:

```text
initial query error
```

and:

```text
iteration/result-set error
```

Result processing is not complete until the row iterator's error state has been checked.

---

# 20. Property Isolation

Property ownership must be preserved in database queries.

A property-specific lookup should generally constrain both:

```text
property_id
```

and:

```text
resource id
```

when the operation requires strict ownership.

Conceptually:

```sql
SELECT ...
FROM some_resource
WHERE property_id = $1
  AND id = $2
```

An identifier alone should not bypass property access controls.

---

# 21. Identifiers

Domain identifiers are represented through the shared identifier package rather than arbitrary strings where the domain contract expects an identifier.

Stored values should be parsed and validated when read from persistence where necessary.

Malformed persistent identifiers represent an infrastructure/data-integrity problem, not valid business data.

---

# 22. Time

Database and service boundaries should preserve time explicitly.

General principles:

```text
store precise timestamps
normalize distributed processing around UTC
preserve property timezone as configuration/business context
avoid ambiguous local timestamps
```

Reporting periods should explicitly define their boundaries.

---

# 23. Money

Financial values should use integer minor units.

Example:

```text
10000
```

rather than floating-point:

```text
100.00
```

when the currency's minor-unit interpretation is known by the domain.

This avoids binary floating-point arithmetic for authoritative monetary state.

---

# 24. Currency

Money without currency is ambiguous.

Financial records should retain explicit currency.

Reporting must not automatically combine unrelated currencies.

Correct conceptual result:

```text
USD
├── invoiced
├── collected
└── refunded

ZAR
├── invoiced
├── collected
└── refunded
```

Incorrect:

```text
USD + ZAR = one total
```

unless an explicit currency-conversion domain is introduced.

---

# 25. Billing vs Payments

Billing and payments represent different data.

Billing describes obligations:

```text
invoiced
paid against invoice
outstanding
```

Payments describe collection activity:

```text
payment attempt
successful collection
refund
```

Reporting keeps these perspectives separate.

---

# 26. Notification Persistence

Notification rows persist rendered message content.

Conceptually:

```text
template
   │
   ▼
render
   │
   ▼
notification row
├── subject
├── text body
└── HTML body
```

Retries use the persisted rendered values instead of rendering against a potentially modified template again.

---

# 27. Notification Attempts

A delivery attempt is counted when delivery enters processing.

Conceptually:

```text
PENDING
  │
  ▼
PROCESSING
attempt_count + 1
```

A failed attempt may schedule:

```text
next_attempt_at
```

when the error is retryable and attempts remain.

---

# 28. Reporting Queries

Reporting is primarily read-only.

It aggregates operational tables such as:

```text
reservations
stays
rooms
housekeeping
maintenance
billing
payments
```

Reporting queries should not alter source business data.

---

# 29. Consistent Reporting

Multi-query reporting may eventually require a consistent database snapshot for certain reports.

The transaction layer provides a read-only/repeatable-read boundary that can be used where a report needs all component queries to observe a consistent snapshot.

This should be applied deliberately rather than automatically to every small reporting query.

---

# 30. Migrations

Schema migrations live under:

```text
migrations/
```

Current numbering extends through:

```text
000017_create_notifications
```

Migration names use six-digit sequence identifiers.

Example:

```text
000018_create_example.up.sql
000018_create_example.down.sql
```

---

# 31. Migration Runner

The primary migration script is:

```text
scripts/migrate.sh
```

Apply migrations:

```bash
./scripts/migrate.sh up
```

or:

```bash
make migrate-up
```

Show current version:

```bash
make migrate-status
```

Rollback one migration:

```bash
make migrate-down
```

---

# 32. Creating Migrations

Use:

```bash
make migrate-create NAME=create_example
```

This should generate an up/down migration pair using the configured migration tooling.

Use descriptive names.

Prefer:

```text
add_invoice_due_at
```

over:

```text
fix_db
```

---

# 33. Migration Rules

### Rule 1

Do not modify an already-deployed migration merely to make a new schema change.

Create another migration.

### Rule 2

Keep schema changes deterministic.

### Rule 3

Add a down migration when the change can be safely reversed.

### Rule 4

Review constraints and indexes with the domain invariant they protect.

### Rule 5

Test migrations against an isolated development/test database before production.

### Rule 6

Coordinate application code and schema compatibility during deployment.

---

# 34. Constraints

Business rules that can be safely reinforced by PostgreSQL constraints should be considered for database enforcement.

Examples:

```text
NOT NULL
UNIQUE
FOREIGN KEY
CHECK
```

Application validation remains important for useful error messages and domain behavior.

Database constraints provide a final consistency boundary under concurrency.

---

# 35. Unique Constraints and Concurrency

A service-side pre-check such as:

```text
does this already exist?
```

is useful for friendly behavior, but it is not enough to guarantee uniqueness under concurrent requests.

When uniqueness is a real invariant:

```text
service pre-check
        +
database UNIQUE constraint
```

is safer.

The repository can translate the unique-constraint failure into a domain error.

---

# 36. Soft Deletion

Several domains use or anticipate `deleted_at` semantics.

When soft deletion is used:

```text
deleted_at IS NULL
```

must be included appropriately in active-record queries.

Indexes and uniqueness rules may also need to account for soft deletion.

Soft deletion should not be added merely by convention if a domain requires permanent immutable records.

---

# 37. Audit Data

Audit storage should remain durable and should not become a general secret dump.

Audit records may describe:

```text
who
what action
which resource
when
relevant safe metadata
```

They should not store unrestricted credentials or authorization tokens.

---

# 38. Database Health

The PostgreSQL infrastructure provides connectivity checks used by application readiness.

Conceptually:

```text
/readyz
   │
   ▼
database Healthy()
   │
   ▼
PostgreSQL Ping
```

Readiness and liveness are separate concerns.

---

# 39. Connection Pool

Pool sizing is configurable through:

```text
DB_MAX_OPEN_CONNS
DB_MAX_IDLE_CONNS
DB_CONN_MAX_LIFETIME
DB_CONN_MAX_IDLE_TIME
```

Connection pool sizing must account for all application replicas.

For example, increasing the per-process pool while simultaneously increasing API and worker replicas increases the potential number of PostgreSQL connections.

Production sizing should be measured rather than guessed.

---

# 40. Local Database

When using Docker Compose from the host:

```text
localhost:${DB_PORT}
```

maps to the PostgreSQL service.

Inside the Compose network:

```text
postgres:5432
```

is the service address.

These are different network contexts.

---

# 41. Direct PostgreSQL Inspection

When debugging locally, the PostgreSQL container can be inspected using Docker Compose.

Container state:

```bash
docker compose ps postgres
```

Logs:

```bash
docker compose logs postgres
```

Shell access, when needed:

```bash
docker compose exec postgres sh
```

Database-specific commands should use the configured database/user rather than assuming production credentials.

---

# 42. Resetting Local Data

Be careful with destructive local database operations.

Normal:

```bash
docker compose down
```

preserves named volumes.

Removing volumes is destructive:

```bash
docker compose down -v
```

This deletes local Compose-managed persistent data.

Do not run destructive database commands against an environment unless you have confirmed the target.

---

# 43. Migration Jobs

Kubernetes migration execution is represented by:

```text
deploy/kubernetes/migration-job.yaml
```

The intended deployment sequence is:

```text
PostgreSQL available
       │
       ▼
Migration Job
       │
       ▼
Schema ready
       │
   ┌───┴───┐
   ▼       ▼
 API     Worker
```

Application replicas should not independently race to perform uncontrolled schema changes on startup.

---

# 44. Backups

Production database backup architecture has not yet been finalized in this repository.

Before production use, define and test:

```text
backup frequency
backup retention
encryption
restore procedure
restore verification
off-site/redundant storage
responsibility/ownership
recovery objectives
```

A backup strategy is incomplete until restoration has been tested.

---

# 45. Schema Verification

The reporting repository currently depends on operational schema details.

Before production readiness, verify reporting queries against the definitive migrations for:

```text
reservations
stays
rooms
housekeeping
maintenance
billing
payments
```

Do not allow a reporting query to rely permanently on guessed column or status names.

---

# 46. Testing Repository Code

Repository tests should eventually cover:

```text
create/read/update behavior
constraints
property isolation
soft deletion
pagination
locking
idempotency
transaction rollback
concurrent uniqueness
queue acquisition
financial arithmetic projections
```

Integration tests should run against a real PostgreSQL instance rather than simulating PostgreSQL-specific SQL behavior in an incompatible database.

---

# 47. Database Review Checklist

Before merging a database-affecting change, review:

```text
[ ] migration exists
[ ] corresponding rollback considered
[ ] indexes considered
[ ] constraints considered
[ ] foreign keys considered
[ ] property isolation preserved
[ ] repository SQL parameterized
[ ] transaction boundary correct
[ ] concurrency behavior considered
[ ] timestamps correct
[ ] money uses exact representation
[ ] currency remains explicit
[ ] errors safely translated
[ ] integration tests updated
```

---

# 48. Security Checklist

Database code must not expose:

```text
passwords
connection DSNs containing passwords
authentication secrets
provider credentials
payment credentials
guest-sensitive data unnecessarily
```

Error responses should never include raw database diagnostics.

---

# 49. Current Database Architecture

At a high level:

```text
Business Service
       │
       ▼
Transaction Manager
       │
       ▼
database.Querier
       │
   ┌───┴────┐
   ▼        ▼
 Pool      Tx
   │        │
   └───┬────┘
       ▼
 PostgreSQL
```

And schema evolution follows:

```text
Migration Files
      │
      ▼
Migration Runner
      │
      ▼
PostgreSQL Schema
      │
      ▼
Repositories
      │
      ▼
Services
```

The database is a consistency boundary, not a replacement for domain design.

Application services define business workflows, while PostgreSQL constraints and transactions protect durable correctness under persistence and concurrency.
