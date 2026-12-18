# Gold Crown Intl Operations Guide

## 1. Purpose

This document is the operational runbook for Gold Crown Intl.

It describes how operators and engineers should approach:

- application health
- deployments
- Kubernetes workloads
- Docker Compose
- PostgreSQL
- Redis
- database migrations
- workers
- notification processing
- logging
- troubleshooting
- backups
- rollback
- incidents
- production readiness

Gold Crown Intl remains under active development. Some parts of this runbook describe the intended operational model and must be verified through integration and production-readiness testing before launch.

---

# 2. Operational Components

Gold Crown Intl currently consists of these major runtime components:

```text
Gold Crown Intl
├── API
├── Worker
├── PostgreSQL
├── Redis
├── Migration Job
└── Bootstrap Admin Job
```

The web frontend will be documented separately once its implementation is finalized.

---

# 3. Executables

The Go application provides:

```text
cmd/
├── api/
│   └── main.go
├── worker/
│   └── main.go
└── bootstrap-admin/
    └── main.go
```

The compiled application artifacts are expected under:

```text
bin/
├── gcirh-api
├── gcirh-worker
└── gcirh-bootstrap-admin
```

---

# 4. Operational Principle

When troubleshooting, identify the failing boundary before changing anything.

Use this sequence:

```text
Client
  │
  ▼
Ingress
  │
  ▼
Service
  │
  ▼
API Pod
  │
  ▼
Application
  │
  ├── PostgreSQL
  ├── Redis
  └── External Provider
```

Do not restart or modify infrastructure randomly.

Determine which layer is unhealthy first.

---

# 5. Liveness

The API exposes:

```http
GET /healthz
```

This is the process-liveness endpoint.

Local check:

```bash
curl -i http://localhost:8080/healthz
```

Expected successful response status:

```text
200 OK
```

The purpose of liveness is to answer whether the application process is functioning sufficiently to respond to HTTP.

---

# 6. Readiness

The API exposes:

```http
GET /readyz
```

Check:

```bash
curl -i http://localhost:8080/readyz
```

Readiness answers whether the instance should currently receive application traffic.

Required infrastructure such as PostgreSQL may participate in readiness checks.

---

# 7. Liveness vs Readiness

These endpoints should not be treated as interchangeable.

```text
/healthz
    │
    ▼
Is the process alive?
```

```text
/readyz
    │
    ▼
Can this instance serve traffic?
```

A temporary dependency failure may make an application unready without meaning the process itself should immediately be killed.

---

# 8. API Root

The versioned API root is:

```http
GET /api/v1
```

For local testing:

```bash
curl -i http://localhost:8080/api/v1
```

This can help distinguish:

```text
HTTP application reachable
```

from:

```text
specific business route failing
```

---

# 9. Request Correlation

Every HTTP request receives a server-generated:

```text
X-Request-ID
```

When investigating a client-reported problem, ask for:

```text
request ID
timestamp
endpoint
HTTP status
```

where available.

Search application logs using the request ID before relying only on broad timestamp-based searches.

---

# 10. Application Logs

Gold Crown Intl uses structured application logs.

Useful fields can include:

```text
request_id
correlation_id
user_id
property_id
component
operation
method
path
status
duration
error
```

Logs must not expose secrets.

---

# 11. Local API Logs

When running directly:

```bash
make api
```

logs are written through the configured application logger.

When using Docker Compose:

```bash
docker compose logs -f api
```

Or:

```bash
make compose-logs
```

---

# 12. Local Worker Logs

```bash
docker compose logs -f worker
```

When running directly:

```bash
make worker
```

---

# 13. Kubernetes API Logs

```bash
kubectl logs \
  -n goldcrownintl \
  deployment/goldcrownintl-api
```

Follow:

```bash
kubectl logs \
  -n goldcrownintl \
  deployment/goldcrownintl-api \
  -f
```

---

# 14. Kubernetes Worker Logs

```bash
kubectl logs \
  -n goldcrownintl \
  deployment/goldcrownintl-worker
```

Follow:

```bash
kubectl logs \
  -n goldcrownintl \
  deployment/goldcrownintl-worker \
  -f
```

---

# 15. Kubernetes Pod Status

List pods:

```bash
kubectl get pods \
  -n goldcrownintl
```

More detail:

```bash
kubectl get pods \
  -n goldcrownintl \
  -o wide
```

Describe a failing pod:

```bash
kubectl describe pod \
  -n goldcrownintl \
  POD_NAME
```

Look at events near the end of the describe output.

---

# 16. Deployment Status

API rollout:

```bash
kubectl rollout status \
  deployment/goldcrownintl-api \
  -n goldcrownintl
```

Worker rollout:

```bash
kubectl rollout status \
  deployment/goldcrownintl-worker \
  -n goldcrownintl
```

Deployment inventory:

```bash
kubectl get deployments \
  -n goldcrownintl
```

---

# 17. Service Status

Inspect the API Service:

```bash
kubectl get service \
  goldcrownintl-api \
  -n goldcrownintl
```

Detailed:

```bash
kubectl describe service \
  goldcrownintl-api \
  -n goldcrownintl
```

Check endpoints selected by the Service:

```bash
kubectl get endpoints \
  goldcrownintl-api \
  -n goldcrownintl
```

If there are no application endpoints, inspect:

```text
pod readiness
Service selector
pod labels
container startup
```

before assuming the Ingress is broken.

---

# 18. Ingress Status

Inspect:

```bash
kubectl get ingress \
  -n goldcrownintl
```

Detailed:

```bash
kubectl describe ingress \
  goldcrownintl-api \
  -n goldcrownintl
```

Before production, the placeholder hostname and ingress class in the repository must be replaced with real infrastructure values.

---

# 19. Kubernetes Resource Inventory

General namespace view:

```bash
kubectl get all \
  -n goldcrownintl
```

Configuration:

```bash
kubectl get configmap \
  -n goldcrownintl
```

Jobs:

```bash
kubectl get jobs \
  -n goldcrownintl
```

---

# 20. Secret Handling During Operations

Do not dump Kubernetes Secrets into tickets, chat, or logs.

Avoid commands that unnecessarily print complete secret contents.

Examples of confidential data include:

```text
DB_PASSWORD
REDIS_PASSWORD
AUTH_ACCESS_TOKEN_SECRET
AUTH_REFRESH_TOKEN_SECRET
BOOTSTRAP_ADMIN_PASSWORD
future provider credentials
```

If a secret must be inspected during a controlled incident, follow the organization's privileged-access process and rotate the credential when appropriate.

---

# 21. PostgreSQL Health

The application readiness path should detect unusable PostgreSQL connectivity.

For local Docker Compose:

```bash
docker compose ps postgres
```

Logs:

```bash
docker compose logs postgres
```

Check PostgreSQL readiness inside the container:

```bash
docker compose exec postgres \
  pg_isready \
  -U "${DB_USER:-gcirh}" \
  -d "${DB_NAME:-gcirh}"
```

---

# 22. PostgreSQL Connection Problems

When PostgreSQL cannot be reached, check in this order:

```text
1. PostgreSQL process/container
2. network/DNS
3. DB_HOST
4. DB_PORT
5. credentials
6. SSL mode
7. database existence
8. connection capacity
9. application logs
```

Do not print the complete DSN if it contains a password.

---

# 23. Host vs Container Database Address

From the development host:

```text
localhost:5432
```

may be correct.

From the Compose API container:

```text
postgres:5432
```

is correct.

From Kubernetes, the hostname depends on the actual deployed PostgreSQL service or managed-database DNS endpoint.

Do not blindly copy `localhost` between deployment environments.

---

# 24. Database Connection Pool

Relevant application configuration includes:

```text
DB_MAX_OPEN_CONNS
DB_MAX_IDLE_CONNS
DB_CONN_MAX_LIFETIME
DB_CONN_MAX_IDLE_TIME
```

When diagnosing database saturation, consider:

```text
API replica count
worker replica count
per-process pool size
PostgreSQL server limit
long-running transactions
slow queries
external connection consumers
```

Changing one pool number without accounting for total process count can make connection pressure worse.

---

# 25. Redis Health

For local Compose:

```bash
docker compose ps redis
```

Logs:

```bash
docker compose logs redis
```

Ping using the configured local development password:

```bash
docker compose exec redis \
  redis-cli \
  -a "${REDIS_PASSWORD:-gcirh_redis_development}" \
  ping
```

Avoid exposing Redis credentials in shared terminal recordings or support artifacts.

---

# 26. Migration Status

Check current migration state:

```bash
make migrate-status
```

or:

```bash
./scripts/migrate-status.sh
```

---

# 27. Apply Migrations

Development:

```bash
make migrate-up
```

or:

```bash
./scripts/migrate.sh up
```

Production migrations should be executed through the controlled release process rather than manually from arbitrary developer environments.

---

# 28. Kubernetes Migration Job

The migration Job is:

```text
goldcrownintl-migrate
```

List:

```bash
kubectl get jobs \
  -n goldcrownintl
```

Logs:

```bash
kubectl logs \
  -n goldcrownintl \
  job/goldcrownintl-migrate
```

Inspect:

```bash
kubectl describe job \
  goldcrownintl-migrate \
  -n goldcrownintl
```

A failed required migration should be treated as a release failure.

---

# 29. Migration Failure

When a migration fails:

```text
STOP
  │
  ▼
Do not repeatedly force versions
  │
  ▼
inspect actual migration error
  │
  ▼
determine schema state
  │
  ▼
determine whether transaction rolled back
  │
  ▼
repair deliberately
```

The migration `force` operation modifies migration metadata and should not be treated as a generic repair button.

Understand the actual schema state before using it.

---

# 30. Migration Rollback

Local rollback:

```bash
make migrate-down
```

A production application rollback does not automatically mean:

```text
run migration down
```

Some migrations may be destructive or may have been followed by writes using the new schema.

Application and database rollback decisions must be evaluated separately.

---

# 31. Worker Operation

The worker runs independently from the API.

Conceptually:

```text
worker
  │
  ▼
poll
  │
  ▼
acquire work
  │
  ▼
process
  │
  ▼
persist outcome
```

The worker should continue running after isolated recoverable job failures rather than terminating the entire process for every domain-level failure.

---

# 32. Worker Configuration

Operational worker configuration includes:

```text
WORKER_POLL_INTERVAL
WORKER_BATCH_SIZE
WORKER_SHUTDOWN_TIMEOUT
```

Changes should be made based on observed work volume and infrastructure capacity.

A larger batch size does not automatically mean better throughput.

---

# 33. Notification Queue

The notification architecture uses durable states such as:

```text
PENDING
PROCESSING
SENT
FAILED
CANCELLED
```

Operators should distinguish:

```text
notification created
```

from:

```text
notification successfully delivered
```

They are not equivalent events.

---

# 34. Notification Failures

Delivery failures may be:

```text
retryable
```

or:

```text
permanent
```

Retryable failures can receive:

```text
next_attempt_at
```

while attempts remain.

Permanent failures or exhausted attempts should not loop indefinitely.

---

# 35. Notification Provider Incidents

If an email provider becomes unavailable:

```text
do not delete queued notifications
do not manually mark notifications SENT
do not reset attempts indiscriminately
```

First determine:

```text
provider status
error classification
queue behavior
retry schedule
attempt exhaustion
```

External-provider handling is still being finalized in the implementation.

---

# 36. Stuck PROCESSING Notifications

A `PROCESSING` record may indicate:

```text
actively being delivered
```

or potentially:

```text
worker/process interruption after acquisition
```

A recovery policy for genuinely stale processing records should be explicitly implemented before operators manually mutate notification state.

Do not improvise database state changes without understanding the lifecycle contract.

---

# 37. API Latency

When the API is slow, separate:

```text
application CPU/memory
database query latency
database connection wait
Redis latency
external-provider latency
lock contention
large reporting query
network/Ingress latency
```

Request IDs and operation-level logs should be used to narrow the path.

---

# 38. Reporting Load

Reporting can involve aggregation over multiple operational tables.

Large reporting periods may increase:

```text
query time
database CPU
I/O
memory
response size
```

The reporting service includes a period limit policy.

Production monitoring should identify expensive report patterns before simply increasing infrastructure limits.

---

# 39. Financial Reporting Incidents

If billing/payment totals appear inconsistent:

```text
do not manually alter reporting output
```

Reporting is calculated from source operational records.

Investigate:

```text
invoice data
payment data
refund data
currency
reporting period
status filters
schema/query compatibility
```

Fixing the source or reporting query is preferable to creating an independent contradictory total.

---

# 40. Currency Handling

Financial summaries remain currency-specific.

Never operationally combine:

```text
USD
ZAR
EUR
```

without an explicit currency-conversion mechanism and rate policy.

Gold Crown Intl's reporting architecture does not currently provide such conversion.

---

# 41. API Restart

Local Compose:

```bash
docker compose restart api
```

Kubernetes:

```bash
kubectl rollout restart \
  deployment/goldcrownintl-api \
  -n goldcrownintl
```

Restarting is not a substitute for diagnosing recurring failures.

Use restart only when it is an appropriate recovery action.

---

# 42. Worker Restart

Docker Compose:

```bash
docker compose restart worker
```

Kubernetes:

```bash
kubectl rollout restart \
  deployment/goldcrownintl-worker \
  -n goldcrownintl
```

Consider queued work and in-progress state before repeatedly restarting workers.

---

# 43. Kubernetes Rollout History

API:

```bash
kubectl rollout history \
  deployment/goldcrownintl-api \
  -n goldcrownintl
```

Worker:

```bash
kubectl rollout history \
  deployment/goldcrownintl-worker \
  -n goldcrownintl
```

Rollout history is useful when diagnosing whether an incident coincided with a workload revision.

---

# 44. Application Rollback

Before rolling back an application version, determine whether the previous version is compatible with the current database schema.

Ask:

```text
Were migrations applied?
Were they backward compatible?
Has new data been written?
Can the previous binary understand the schema?
```

Do not assume application rollback automatically means database rollback.

---

# API Metrics

The optional Prometheus listener is disabled unless `METRICS_LISTEN_ADDRESS`
is set, for example to `:9090` within a private container network. It exposes
`GET /metrics` without authentication, so do not publish it through the public
ingress or an internet-facing port. Restrict access to trusted monitoring
clients with network policies or equivalent controls.

The endpoint reports process-local request counts by HTTP status class,
in-flight requests and duration histograms. It does not contain request paths,
identifiers, or query parameters. Each API replica must be scraped separately.

For local Docker testing, start the optional monitoring overlay:

```bash
docker compose -f docker-compose.yml -f deploy/monitoring/docker-compose.yml \
  --profile monitoring up --build
```

Prometheus is then available on `127.0.0.1:9091`. Its example rules flag an
unreachable API metrics target and an elevated 5xx rate. Thresholds must be
calibrated against the real workload. These rules do not send notifications:
configure and test an Alertmanager receiver before relying on them. The
overlay is not a production logging, backup or high-availability solution.

Validate the sample rules after changing them:

```bash
docker run --rm --entrypoint promtool \
  -v "$PWD/deploy/monitoring:/etc/prometheus:ro" \
  prom/prometheus:v2.54.1 test rules /etc/prometheus/alerts_test.yml
```

For Kubernetes, enable the listener on the API container and scrape each pod
on its private metrics port. Apply a network policy that permits only the
monitoring namespace to reach that port; do not route it through the public
ingress.

---

# 45. Backups

A complete production backup implementation is still an operational requirement.

Before production, establish:

```text
backup schedule
retention
encryption
storage location
access controls
restore process
restore testing
monitoring
```

Backups should include the authoritative data required to restore Gold Crown Intl service.

---

# 46. Restore Testing

A backup procedure is incomplete without restore verification.

A restore test should prove that:

```text
backup can be retrieved
backup can be decrypted if applicable
PostgreSQL can restore it
schema is usable
application can connect
critical records are present
```

Document recovery results rather than assuming backup success means restore success.

---

# 47. Recovery Objectives

Production operation should define explicit recovery objectives for Gold Crown Intl.

This includes decisions about:

```text
acceptable data-loss window
acceptable recovery time
critical dependencies
manual fallback procedures
```

These values have not yet been finalized in the repository and should not be invented from development defaults.

---

# 48. Disk / Storage Incidents

If PostgreSQL storage approaches capacity:

```text
investigate growth
confirm backup state
identify large tables/indexes
review retention requirements
expand safely where appropriate
```

Do not indiscriminately delete database files from the PostgreSQL data directory.

---

# 49. Resource Pressure

Kubernetes workload manifests define initial resource requests and limits.

Inspect:

```bash
kubectl top pods \
  -n goldcrownintl
```

when metrics infrastructure provides this capability.

Operational sizing should be based on measured demand rather than the initial manifest defaults.

---

# 50. Pod Restarts

View restart counts:

```bash
kubectl get pods \
  -n goldcrownintl
```

If a pod repeatedly restarts:

```text
inspect logs
inspect previous logs
inspect pod events
inspect probes
inspect resource limits
inspect configuration
```

Previous container logs can be especially useful:

```bash
kubectl logs \
  -n goldcrownintl \
  POD_NAME \
  --previous
```

---

# 51. CrashLoop Diagnosis

For a crashing pod:

```bash
kubectl describe pod \
  -n goldcrownintl \
  POD_NAME
```

Then:

```bash
kubectl logs \
  -n goldcrownintl \
  POD_NAME
```

If restarted:

```bash
kubectl logs \
  -n goldcrownintl \
  POD_NAME \
  --previous
```

Common categories include:

```text
invalid configuration
dependency unavailable
schema mismatch
missing secret
permission problem
container startup failure
application panic
```

Treat these as diagnostic categories, not assumptions about the actual failure.

---

# 52. Readiness Failure

When:

```text
/healthz = healthy
```

but:

```text
/readyz = unavailable
```

investigate readiness dependencies first.

For the current architecture, PostgreSQL connectivity is an important example.

The process may not need to be restarted simply because readiness temporarily failed.

---

# 53. Ingress Failure

When external clients cannot reach the API, test from the inside outward:

```text
API pod
  │
  ▼
Service
  │
  ▼
Ingress
  │
  ▼
DNS/TLS
```

This prevents spending time changing DNS when the actual pods are unready, or restarting pods when the actual problem is TLS or ingress routing.

---

# 54. Service Testing Inside the Cluster

If necessary, use an approved diagnostic pod or existing operational tooling to test the cluster-internal service.

The target is:

```text
goldcrownintl-api
```

inside the:

```text
goldcrownintl
```

namespace.

Do not permanently deploy privileged debugging containers merely for convenience.

---

# 55. TLS Incidents

When HTTPS fails, distinguish:

```text
DNS failure
certificate expiry
certificate hostname mismatch
certificate issuance failure
Ingress misconfiguration
TLS secret issue
controller issue
```

Do not disable TLS validation as a permanent workaround.

---

# 56. Configuration Changes

Kubernetes ConfigMap changes do not automatically guarantee every running application process has restarted with the desired environment configuration.

When changing environment-based configuration, use the deployment process to ensure workloads are rolled appropriately.

Validate the resulting application behavior after rollout.

---

# 57. Secret Rotation

Credential rotation should follow:

```text
create/update new secret
       │
       ▼
roll dependent workloads
       │
       ▼
verify new credentials
       │
       ▼
revoke old credentials
```

The exact procedure varies by provider/secret system.

Avoid creating a period where no valid credential exists.

---

# 58. Authentication Secret Rotation

Access/refresh signing-secret rotation requires explicit application support and token-lifecycle consideration.

Do not replace production token-signing keys casually without understanding the effect on already issued credentials.

A formal rotation strategy should be established before production.

---

# 59. Administrator Bootstrap

The bootstrap Job is intentionally excluded from the default Kustomize deployment.

Apply manually only when required:

```bash
kubectl apply \
  -f deploy/kubernetes/bootstrap-admin-job.yaml
```

The underlying bootstrap application still requires final domain integration before production use.

---

# 60. Completed Jobs

Inspect:

```bash
kubectl get jobs \
  -n goldcrownintl
```

Completed one-shot Jobs may be cleaned according to their configured lifecycle policy.

Do not repeatedly run bootstrap jobs simply because a completed Job disappeared after its TTL.

---

# 61. Audit Operations

When investigating sensitive business changes, prefer audit records designed for that purpose over reconstructing events solely from application logs.

Audit and operational logs solve related but different problems.

Audit records themselves should not contain secret material.

---

# 62. Incident Severity

Gold Crown Intl should eventually define formal incident severity levels.

Until that operational policy exists, prioritize issues based on actual impact such as:

```text
authentication unavailable
cross-property exposure
financial integrity issue
data-loss risk
database unavailable
booking unavailable
notification degradation
reporting-only degradation
```

Do not invent severity numbers without an agreed incident policy.

---

# 63. Security Incident

If secret compromise or unauthorized access is suspected:

```text
preserve evidence
limit exposure
revoke/rotate affected credentials
review access
inspect audit/security logs
identify affected systems
restore safe operation
document the incident
perform follow-up remediation
```

The detailed incident-response plan should be formalized before production.

---

# 64. Do Not Destroy Evidence

During an unexplained security or integrity incident, avoid actions that unnecessarily destroy useful diagnostic data.

Examples include:

```text
deleting pods before collecting available logs
clearing audit tables
removing failed records
overwriting configuration without recording previous state
```

Containment may still require urgent action, but preserve evidence where practical and safe.

---

# 65. Data Integrity Incident

If application records appear inconsistent:

```text
1. stop unsafe repeated mutations
2. identify affected domain
3. determine scope
4. preserve evidence
5. inspect transactions/audit/logs
6. identify source of inconsistency
7. develop corrective migration/operation
8. verify correction
```

Avoid ad-hoc direct database changes that cannot be reconstructed later.

---

# 66. Direct Database Changes

Production SQL executed manually should be exceptional.

When unavoidable:

```text
review exact target
review transaction behavior
take appropriate backup
record the intervention
use a transaction when appropriate
verify affected rows
```

Do not execute destructive SQL copied from an unrelated environment without validating identifiers and scope.

---

# 67. Maintenance Windows

Operations that may cause service disruption should be planned as explicit maintenance work when possible.

Examples may include:

```text
destructive schema changes
major database maintenance
large data corrections
infrastructure migration
credential architecture changes
```

Normal backward-compatible application deployments should aim to avoid unnecessary service interruption.

---

# 68. Monitoring Requirements

A production monitoring system should eventually cover at least:

```text
API availability
API readiness
HTTP error rate
request latency
PostgreSQL availability
database connection usage
worker health
failed jobs
notification failures
queue backlog
CPU
memory
pod restarts
migration failures
certificate expiry
```

Exact alert thresholds require measured production behavior.

---

# 69. Alert Quality

Alerts should indicate actionable conditions.

Avoid creating alerts solely because a metric exists.

Each production alert should eventually answer:

```text
What failed?
Who owns it?
How urgent is it?
What should the responder inspect first?
```

---

# 70. Deployment Verification

After deployment, verify:

```text
migration succeeded
API rollout succeeded
worker rollout succeeded
API pods ready
/healthz works
/readyz works
Service has endpoints
Ingress routes correctly
critical application flow works
logs show no immediate systemic errors
```

Do not treat:

```text
kubectl apply succeeded
```

as proof the application is healthy.

---

# 71. Release Checklist

Before a production release:

```text
[ ] tests passing
[ ] build passing
[ ] images built
[ ] image versions immutable
[ ] migration reviewed
[ ] rollback compatibility reviewed
[ ] production configuration reviewed
[ ] secrets present
[ ] TLS valid
[ ] CORS correct
[ ] resource settings reviewed
[ ] database backup current
[ ] monitoring available
[ ] release owner identified
```

---

# 72. Post-Release Checklist

After release:

```text
[ ] migration completed
[ ] API ready
[ ] worker healthy
[ ] error rate normal
[ ] database healthy
[ ] queue processing normal
[ ] critical flows verified
[ ] no unexpected restart loop
[ ] release recorded
```

---

# 73. Current Known Operational Gaps

Before production, complete or verify:

- full API domain composition
- bootstrap-admin domain integration
- concrete email-provider integration
- reporting SQL against definitive schema
- migration rollback completeness
- production PostgreSQL architecture
- production Redis architecture
- secret management
- container registry
- real public hostname
- TLS issuance/renewal
- backup/restore automation
- application metrics
- alerting
- integration testing
- end-to-end testing
- formal incident-response process

---

# 74. Common Local Commands

Development:

```bash
make dev
```

Tests:

```bash
make check
```

Build:

```bash
make build
```

Compose:

```bash
make compose-up-build
```

Logs:

```bash
make compose-logs
```

Migrations:

```bash
make migrate-status
make migrate-up
```

Images:

```bash
make images
```

Kubernetes validation:

```bash
make k8s-validate
```

---

# 75. Operational Decision Principle

When an incident occurs:

```text
Observe
  │
  ▼
Identify failing boundary
  │
  ▼
Contain risk
  │
  ▼
Diagnose cause
  │
  ▼
Apply smallest safe correction
  │
  ▼
Verify
  │
  ▼
Document
```

Avoid:

```text
restart everything
change multiple systems
force migration metadata
manually alter database state
```

before understanding the failure.

---

# 76. Summary

The Gold Crown Intl operational model separates:

```text
application lifecycle
database lifecycle
migration lifecycle
worker lifecycle
secret lifecycle
deployment lifecycle
incident lifecycle
```

The objective is predictable operation rather than relying on manual intervention.

Every operational action should answer:

```text
What system am I changing?
What environment am I targeting?
What is the expected effect?
How will I verify it?
Can it damage durable data?
What is the recovery path?
```

As Gold Crown Intl moves toward production, this runbook should be continuously updated using verified operational behavior rather than assumptions.
