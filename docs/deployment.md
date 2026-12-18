# Gold Crown Intl Deployment Guide

## 1. Purpose

This document describes the deployment architecture for Gold Crown Intl.

The repository currently supports:

- Go binary builds
- multi-stage Docker images
- Docker Compose for local development
- Kubernetes manifests
- database migration jobs
- API deployment
- background worker deployment
- initial administrator bootstrap job
- Kubernetes Service exposure
- Ingress routing

Gold Crown Intl is still under active development. Production deployment must wait until the remaining application integrations and operational requirements documented in this guide are completed.

---

# 2. Deployment Architecture

The intended deployed architecture is:

```text
                        Internet
                           │
                           ▼
                    HTTPS / Ingress
                           │
                           ▼
                     API Service
                           │
                    ┌──────┴──────┐
                    ▼             ▼
                 API Pod       API Pod
                    │             │
                    └──────┬──────┘
                           │
                   ┌───────┴────────┐
                   ▼                ▼
              PostgreSQL          Redis
                   ▲                ▲
                   │                │
                   └────────┬───────┘
                            │
                            ▼
                        Worker Pod
```

Schema deployment runs separately:

```text
Migration Job
     │
     ▼
PostgreSQL
```

Initial administrator provisioning is also separate:

```text
Bootstrap Admin Job
        │
        ▼
   PostgreSQL
```

---

# 3. Deployment Components

Deployment-related files are:

```text
Dockerfile
docker-compose.yml

deploy/
└── kubernetes/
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

---

# 4. Container Build Architecture

The root `Dockerfile` uses multiple stages.

Current application targets are:

```text
api
worker
bootstrap-admin
migrate
```

The general build pattern is:

```text
Source
  │
  ▼
Go Builder
  │
  ▼
Compiled Binary
  │
  ▼
Runtime Image
```

A separate migration builder provides the migration executable.

Docker documents multi-stage builds as a way to build in one stage and selectively copy required artifacts into later stages, leaving build tooling out of the final image. 【1-b7247c】【2-c6796b】

---

# 5. Build API Image

```bash
docker build \
  --target api \
  -t goldcrownintl/api:latest \
  .
```

Or:

```bash
make image-api
```

---

# 6. Build Worker Image

```bash
docker build \
  --target worker \
  -t goldcrownintl/worker:latest \
  .
```

Or:

```bash
make image-worker
```

---

# 7. Build Bootstrap Image

```bash
docker build \
  --target bootstrap-admin \
  -t goldcrownintl/bootstrap-admin:latest \
  .
```

Or:

```bash
make image-bootstrap
```

---

# 8. Build Migration Image

```bash
docker build \
  --target migrate \
  -t goldcrownintl/migrate:latest \
  .
```

Or:

```bash
make image-migrate
```

---

# 9. Build All Images

```bash
make images
```

Production deployments should use immutable/versioned image references rather than relying permanently on:

```text
latest
```

A concrete registry and tagging policy still needs to be selected.

---

# 10. Docker Build Context

The repository includes:

```text
.dockerignore
```

The build context should exclude unnecessary or sensitive local data such as:

```text
Git metadata
.env files
generated binaries
frontend node_modules
local build output
editor state
real secret manifests
```

Production secrets must not be copied into container images.

---

# 11. Runtime Images

The current Docker architecture uses separate build and runtime stages.

Docker recommends separating build/test stages from a smaller runtime stage so the final image contains only what the application needs to run. 【3-1f4769】【4-410f8f】

The runtime containers should not require the Go compiler.

---

# 12. Local Docker Compose

The root:

```text
docker-compose.yml
```

provides the local container stack.

Current services include:

```text
postgres
redis
migrate
api
worker
web
```

The local Vite frontend is available at `http://localhost:5173`.

---

# 13. Validate Docker Compose

Before starting the stack:

```bash
docker compose config
```

or:

```bash
make compose-config
```

This is useful for detecting YAML/interpolation issues before attempting startup.

---

# 14. Start Local Stack

Build and start:

```bash
make compose-up-build
```

Or directly:

```bash
docker compose up --build -d
```

Inspect:

```bash
make compose-ps
```

---

# 15. Follow Logs

```bash
make compose-logs
```

Or:

```bash
docker compose logs -f api worker
```

Database logs:

```bash
docker compose logs -f postgres
```

Redis logs:

```bash
docker compose logs -f redis
```

---

# 16. Stop Local Stack

```bash
make compose-down
```

Equivalent:

```bash
docker compose down
```

This does not intentionally remove named persistent volumes.

A volume-destructive command such as:

```bash
docker compose down -v
```

should only be used after confirming that local data may be discarded.

---

# 17. Compose Networking

Inside the Compose network:

```text
PostgreSQL = postgres:5432
Redis      = redis:6379
```

From the host, the exposed ports are reached through `localhost`.

Do not use host networking assumptions inside application containers.

---

# 18. Kubernetes Namespace

Gold Crown Intl uses:

```text
goldcrownintl
```

as the current Kubernetes namespace.

Manifest:

```text
deploy/kubernetes/namespace.yaml
```

Apply:

```bash
make k8s-namespace
```

---

# 19. Kubernetes Configuration

Non-sensitive application configuration is stored in:

```text
deploy/kubernetes/configmap.yaml
```

Kubernetes documents ConfigMaps as resources for non-confidential key-value configuration; sensitive data should use Secrets instead. 【5-c86060】【6-3a8986】

Current configuration includes concerns such as:

```text
application identity
HTTP configuration
database hostname
database name
Redis address
authentication TTLs
CORS
logging
worker configuration
```

---

# 20. Kubernetes Secrets

The repository contains:

```text
deploy/kubernetes/secret.example.yaml
```

This is a template, not a production secret.

Sensitive values include:

```text
DB_PASSWORD
REDIS_PASSWORD
AUTH_ACCESS_TOKEN_SECRET
AUTH_REFRESH_TOKEN_SECRET
BOOTSTRAP_ADMIN_PASSWORD
```

Kubernetes explicitly distinguishes Secrets for confidential data from ConfigMaps for non-confidential data. 【5-c86060】

Do not commit real production secret values into this repository.

---

# 21. Production Secret Management

The final production secret-management mechanism has not yet been selected.

Before production, decide how secrets will be:

```text
created
encrypted
distributed
rotated
audited
revoked
backed up where appropriate
```

A Git-committed plain-text Secret manifest is not the intended production solution.

---

# 22. Workload Secret Isolation

Workloads should receive only required secrets.

Current intended distribution:

```text
API
├── DB_PASSWORD
├── REDIS_PASSWORD
├── AUTH_ACCESS_TOKEN_SECRET
└── AUTH_REFRESH_TOKEN_SECRET
```

```text
Worker
├── DB_PASSWORD
└── REDIS_PASSWORD
```

```text
Migration
└── DB_PASSWORD
```

```text
Bootstrap Admin
├── DB_PASSWORD
├── BOOTSTRAP_ADMIN_EMAIL
├── BOOTSTRAP_ADMIN_PASSWORD
├── BOOTSTRAP_ADMIN_FIRST_NAME
└── BOOTSTRAP_ADMIN_LAST_NAME
```

This distribution should be revisited when concrete integrations add legitimate new requirements.

---

# 23. API Deployment

Manifest:

```text
deploy/kubernetes/api-deployment.yaml
```

Current deployment identity:

```text
goldcrownintl-api
```

The initial replica count is configured in the manifest and should be treated as an operational starting point, not measured production capacity.

Production scaling should be based on observed:

```text
request volume
latency
CPU
memory
PostgreSQL connections
downstream dependencies
```

---

# 24. API Health

The application exposes:

```text
/healthz
```

for liveness and:

```text
/readyz
```

for readiness.

Kubernetes probes are configured around these endpoints in the API Deployment.

The distinction is important:

```text
liveness
    process is alive

readiness
    process should receive application traffic
```

---

# 25. API Service

Manifest:

```text
deploy/kubernetes/api-service.yaml
```

Current service:

```text
goldcrownintl-api
```

It exposes the API internally through a Kubernetes ClusterIP Service.

Conceptually:

```text
Service :80
    │
    ▼
API container :8080
```

---

# 26. Worker Deployment

Manifest:

```text
deploy/kubernetes/worker-deployment.yaml
```

The worker is not currently an HTTP service.

Therefore it does not require a Kubernetes Service merely for internal background execution.

Its primary infrastructure dependencies are:

```text
PostgreSQL
Redis
```

Concrete notification provider connectivity will be added when the provider adapter is finalized.

---

# 27. Migration Job

Manifest:

```text
deploy/kubernetes/migration-job.yaml
```

The migration image is expected to contain:

```text
/app/migrate
/app/migrations/
```

The intended deployment order is:

```text
database available
      │
      ▼
migration job
      │
      ▼
schema ready
      │
      ▼
application workloads
```

Do not allow each application replica to independently perform uncontrolled schema modification at startup.

---

# 28. Bootstrap Administrator Job

Manifest:

```text
deploy/kubernetes/bootstrap-admin-job.yaml
```

This is a one-time/manual administrative operation.

It should not run as part of every normal application rollout.

The current Go bootstrap command still requires final users/auth domain integration before it should be used for a production administrator.

---

# 29. Ingress

Manifest:

```text
deploy/kubernetes/ingress.yaml
```

The current manifest contains placeholder deployment assumptions including:

```text
ingressClassName: nginx
```

and a placeholder hostname.

These must be replaced with the actual production ingress class and Gold Crown Intl public hostname.

Do not interpret them as finalized infrastructure decisions.

---

# 30. TLS

The Ingress expects a TLS Secret.

The final production process for issuing and renewing certificates has not yet been selected.

Before production, establish:

```text
certificate authority
certificate issuance
renewal automation
private-key handling
Ingress/Gateway integration
expiry monitoring
```

TLS private keys must not be committed into source control.

---

# 31. Public Domain

The real public Gold Crown Intl domain has not been established in this repository.

The existing:

```text
*.example.com
```

values are placeholders.

Once the real domain is selected, update at least:

```text
Ingress host
TLS host
CORS_ALLOWED_ORIGINS
frontend API configuration
```

and any external authentication callback URLs introduced later.

---

# 32. Kustomize

The default Kubernetes composition is:

```text
deploy/kubernetes/kustomization.yaml
```

Render it:

```bash
make k8s-render
```

Validate client-side:

```bash
make k8s-validate
```

The default Kustomize deployment intentionally excludes:

```text
secret.example.yaml
bootstrap-admin-job.yaml
```

because the first is documentation/template material and the second is a one-time administrative operation.

---

# 33. Default Kubernetes Apply

After creating actual deployment secrets:

```bash
make k8s-apply
```

Equivalent:

```bash
kubectl apply -k deploy/kubernetes
```

Do not run this against an unknown cluster context.

First verify:

```bash
kubectl config current-context
```

and:

```bash
kubectl cluster-info
```

before applying production-affecting manifests.

---

# 34. Kubernetes Inspection

Inspect namespace workloads:

```bash
kubectl get all \
  -n goldcrownintl
```

Pods:

```bash
kubectl get pods \
  -n goldcrownintl
```

Deployments:

```bash
kubectl get deployments \
  -n goldcrownintl
```

Jobs:

```bash
kubectl get jobs \
  -n goldcrownintl
```

---

# 35. API Logs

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

# 36. Worker Logs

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

# 37. Migration Logs

```bash
kubectl logs \
  -n goldcrownintl \
  job/goldcrownintl-migrate
```

A migration failure should block progression to a release that requires the new schema.

---

# 38. Container Security

The manifests use defensive container settings including:

```text
run as non-root
no privilege escalation
drop Linux capabilities
read-only root filesystem
RuntimeDefault seccomp
explicit writable /tmp
```

These settings should remain unless a concrete workload requirement justifies changing them.

---

# 39. Resource Requests and Limits

The current Kubernetes CPU and memory values are initial engineering defaults.

They are not production capacity measurements.

Before production, observe actual workloads and tune:

```text
CPU request
CPU limit
memory request
memory limit
replica count
PostgreSQL connection pool
worker batch size
```

These settings interact with one another.

---

# 40. PostgreSQL Production Architecture

The repository currently defines how Gold Crown Intl connects to PostgreSQL, but it does not mandate that production PostgreSQL run as an in-cluster Deployment.

A production environment may use externally managed PostgreSQL.

The final design should explicitly cover:

```text
availability
backups
restore testing
encryption
TLS
connection limits
monitoring
maintenance
patching
failover
```

---

# 41. Redis Production Architecture

Similarly, the repository does not yet mandate a specific production Redis topology.

Before relying on Redis for critical behavior, define:

```text
availability expectations
persistence requirements
authentication
TLS/network isolation
backup requirements if applicable
failure semantics
```

Do not assume local Docker Compose architecture equals production architecture.

---

# 42. Deployment Sequence

A release should conceptually follow:

```text
1. build/test source
       │
       ▼
2. build versioned images
       │
       ▼
3. push images to registry
       │
       ▼
4. verify production configuration/secrets
       │
       ▼
5. run required database migration
       │
       ▼
6. roll out API/worker
       │
       ▼
7. verify readiness
       │
       ▼
8. run smoke/integration checks
```

The precise automation pipeline is still to be implemented.

---

# 43. Rollback

Application rollback and database rollback are different concerns.

An application image can often be rolled back independently.

A schema migration may not always be safely reversible after production data has been written under the new schema.

Before deployment, determine:

```text
Is the schema backward compatible?
Can the previous application run against it?
Is the migration reversible?
Will rollback destroy new data?
```

Do not automatically run down migrations during production application rollback.

---

# 44. Zero-Downtime Schema Evolution

For changes requiring continuous service, prefer compatible staged evolution when practical.

Conceptually:

```text
1. add backward-compatible schema
2. deploy compatible application
3. migrate/backfill data if required
4. switch behavior
5. remove obsolete schema later
```

This is safer than coupling every release to an immediately destructive schema replacement.

---

# 45. Observability

Production deployment still needs a finalized observability stack.

At minimum, operational design should account for:

```text
structured logs
metrics
API latency
HTTP error rate
database health
connection pool utilization
worker failures
queue depth
notification failures
migration failures
resource utilization
```

Distributed tracing may be considered later when useful.

---

# 46. Deployment Security

Before production:

```text
[ ] no development passwords
[ ] no placeholder auth secrets
[ ] production TLS configured
[ ] real CORS origin configured
[ ] Kubernetes RBAC reviewed
[ ] secrets externally managed
[ ] container image provenance defined
[ ] registry access restricted
[ ] database networking restricted
[ ] Redis networking restricted
[ ] resource limits reviewed
[ ] backups configured
[ ] restore tested
[ ] logging reviewed for sensitive data
```

---

# 47. Current Production Blockers

The following known development items should be resolved before treating the current deployment as production-ready:

- complete `cmd/api` domain composition
- complete bootstrap-admin users/auth integration
- concrete notification delivery provider
- reporting SQL verification
- complete migration rollback pairs
- repository integration tests
- end-to-end API tests
- frontend/backend integration
- real production registry
- real public hostname
- production TLS
- production secret management
- PostgreSQL backup/restore plan
- monitoring and alerting
- measured resource sizing

---

# 48. Summary

Gold Crown Intl deployment currently follows:

```text
Source
  │
  ▼
Tests
  │
  ▼
Docker Build
  │
  ├── API image
  ├── Worker image
  ├── Migration image
  └── Bootstrap image
          │
          ▼
     Container Registry
          │
          ▼
      Kubernetes
          │
     ┌────┼─────┐
     ▼    ▼     ▼
 Migration API Worker
          │
          ▼
        Service
          │
          ▼
        Ingress
          │
          ▼
         HTTPS
```

Configuration is kept outside application images. Kubernetes provides ConfigMaps for non-confidential configuration and Secrets for confidential values. 【5-c86060】【6-3a8986】

The deployment architecture is ready to evolve, but production rollout should occur only after the documented application and operational gaps have been resolved.
