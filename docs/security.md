# Gold Crown Intl Security Architecture

## 1. Purpose

This document describes the security architecture and engineering principles for Gold Crown Intl.

It is intended to guide implementation, review, deployment, and operations.

This document is not a claim that Gold Crown Intl is immune from compromise.

Security is an ongoing engineering process involving:

```text
design
implementation
testing
deployment
monitoring
patching
incident response
review
```

The platform is still under active development and requires additional security verification before production deployment.

---

# 2. Security Objectives

Gold Crown Intl should protect:

```text
guest information
user accounts
property information
reservations
room/stay information
financial records
payment records
authentication sessions
notification data
audit records
operational configuration
credentials
```

The principal security goals are:

```text
confidentiality
integrity
availability
accountability
least privilege
property isolation
safe failure
```

---

# 3. Trust Boundaries

Important trust boundaries include:

```text
Internet
   │
   ▼
Ingress / TLS
   │
   ▼
Gold Crown Intl API
   │
   ├── Authentication
   │
   ├── Authorization
   │
   ▼
Domain Services
   │
   ▼
Repositories
   │
   ▼
PostgreSQL
```

Additional boundaries include:

```text
API ↔ Redis

Worker ↔ PostgreSQL

Worker ↔ Redis

Worker ↔ Email Provider

Deployment System ↔ Kubernetes

Kubernetes ↔ Secret Provider
```

Crossing a trust boundary should not implicitly grant authorization.

---

# 4. Authentication

Authentication answers:

```text
Who is this caller?
```

Authorization answers:

```text
What is this caller allowed to do?
```

These are separate decisions.

Staff PIN login uses Argon2id hashes, an eight-to-twelve-digit PIN, a
five-failure per-employee lock for 15 minutes, and a shared PostgreSQL-backed
limit of 120 attempts per network peer per 15 minutes. A shared proxy or NAT
may cause users to share that limit. The direct connection's IP and user-agent
are recorded on successful sessions; they are not trusted as authentication
factors and the IP may identify a proxy rather than the device. Configure
additional trusted edge rate limiting and network controls for production.
PIN access is limited to operational property roles without organization-wide,
managerial, or privileged legacy roles. Eligibility is rechecked on every
authenticated request and refresh. Changing a PIN invalidates old PIN sessions;
changing a password removes the PIN credential. Apply migration 35 before
deploying this version and use HTTPS in production.

**Security requirements not yet implemented:** password and staff PIN logins
currently issue full sessions without a second factor. Do not use this system
for real guest, staff, or financial information until mandatory 2FA and the
other requested access, verification, deletion, and audit controls have been
implemented and independently verified.

Migration 38 removes payment, invoice, and financial-report permissions from
the scoped and legacy receptionist roles. Permissions are additive across
roles: another role assigned to the same user can still grant financial access.
Audit events are protected against updates and deletes by database triggers;
database administrators remain responsible for protecting those controls.

OWASP describes authentication as verification of an asserted identity and treats session management/access control as associated but distinct security mechanisms. 【1-607c0f】【2-35a2f9】

Conceptually:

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
Business Operation
```

---

# 5. Authentication Secrets

Configuration currently distinguishes:

```text
AUTH_ACCESS_TOKEN_SECRET
AUTH_REFRESH_TOKEN_SECRET
```

These values are secrets.

They must not be:

```text
committed to Git
printed in logs
returned through APIs
stored in ConfigMaps
embedded in frontend code
included in error messages
```

Production secret values should be generated and distributed by the selected secret-management system.

---

# 6. Access and Refresh Credentials

Access-token credentials and refresh-token credentials should remain separate concerns.

Gold Crown Intl configuration already provides independent secret values and TTLs.

Production deployments should use independently generated secret values rather than intentionally sharing the same secret.

---

# 7. Session Security

Authenticated session/token material should be treated as equivalent to sensitive credentials while valid.

OWASP notes that an authenticated session identifier/token effectively binds authenticated state to subsequent HTTP traffic and access controls. 【2-35a2f9】【3-3cf97e】

Therefore session/token values must not appear in:

```text
application logs
URLs
analytics events
error payloads
audit metadata
notification metadata
```

unless an explicit secure design requires a controlled representation.

---

# 8. Passwords

Passwords must never be stored in plaintext.

Password handling belongs in the authentication/user security boundary.

The bootstrap-admin program must use the same approved password-hashing and user-creation path as normal application identity management.

It must not bypass the password layer using ad-hoc SQL.

OWASP recommends secure password storage and transmitting passwords only over TLS or another strong transport. 【4-8ad2f4】

---

# 9. Administrator Accounts

Administrator accounts are sensitive identities.

The initial bootstrap path uses:

```text
BOOTSTRAP_ADMIN_EMAIL
BOOTSTRAP_ADMIN_PASSWORD
BOOTSTRAP_ADMIN_FIRST_NAME
BOOTSTRAP_ADMIN_LAST_NAME
```

The bootstrap password:

```text
must not reach API pods
must not reach worker pods
must not be logged
must not be stored in ConfigMaps
```

Once the initial administrator is created, the temporary bootstrap credential should be removed or rotated according to the chosen deployment secret process.

---

# 10. Authorization

Authorization should operate on explicit permissions rather than simply trusting that authentication occurred.

Examples include distinctions such as:

```text
reporting.read
```

and:

```text
reporting.financial.read
```

The platform should avoid broad authorization such as:

```text
authenticated = allowed everywhere
```

Authentication responses include each accessible property's effective role
and permissions so the web client can hide unavailable pages and actions.
This projection is for presentation only; every API operation must continue to
enforce its own property-scoped permission. The operational dashboard uses
`dashboard.read`, while broader reporting and financial reporting retain their
separate permission boundaries.

The Central Hub uses the authenticated user's effective scope: platform
administrators can view all properties available to their administrator role,
organization owners and CEOs see only their organization memberships, and
housekeeping staff receive an assigned-task list filtered by the server.
CEO grants are read-only and do not include operational mutation permissions.

Reservation mutations should use operation-specific permissions:

```text
reservation.create  create a booking
reservation.update  edit or confirm a booking
reservation.cancel  cancel or delete an eligible booking
```

Property audit history is read-only and requires `audit.read`. Audit ingestion
must remain restricted to trusted system processes; ordinary staff permissions
must not grant permission to fabricate audit events.

---

# 11. Property Isolation

Property boundaries are security boundaries.

Many hotel resources should be scoped through:

```text
property_id
```

The access path should preserve this boundary:

```text
authenticated caller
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
property-scoped SQL
```

A valid resource ID must not automatically grant access to a resource belonging to another property.

---

# 12. Direct Object Reference Protection

For property-scoped resources, repository operations should generally constrain both:

```text
property ID
resource ID
```

where appropriate.

Conceptually:

```sql
WHERE property_id = $1
  AND id = $2
```

Authorization must still exist at the application layer.

Database filtering reinforces the boundary but does not replace authorization.

---

# 13. System-Level Operations

Some operations are more privileged than normal property operations.

Examples include:

```text
global notification template administration
internal worker lifecycle endpoints
cross-property administration
bootstrap operations
```

These should not automatically share ordinary property-user authorization.

---

# 14. Internal Worker APIs

Notification worker endpoints include operations such as:

```text
queue acquisition
start delivery
mark sent
mark failed
process email
```

These endpoints should be restricted to trusted internal/service identities if exposed over a network.

They are not ordinary public client APIs.

---

# 15. Financial Authorization

Financial information can require stronger authorization than ordinary operational data.

The reporting routes intentionally separate:

```text
operational reports
```

from:

```text
financial reports
```

The complete property report and revenue-bearing trend report should preserve the financial authorization boundary.

---

# 16. Input Validation

All external input is untrusted.

Validation occurs at appropriate layers:

```text
HTTP parsing
       │
       ▼
input validation
       │
       ▼
domain validation
       │
       ▼
database constraints
```

Each layer serves a different purpose.

Client-side frontend validation is for usability and must not replace server validation.

---

# 17. JSON Parsing

State-changing JSON handlers can use strict decoding.

Unknown fields should be rejected where supported instead of silently ignoring misspelled security-sensitive inputs.

Request body sizes should be bounded for endpoints accepting bodies.

---

# 18. SQL Injection Prevention

Repository queries should use bound parameters.

Prefer:

```sql
SELECT id
FROM reservations
WHERE property_id = $1
  AND id = $2
```

Do not concatenate raw request values into SQL.

When dynamic SQL structure is required, only controlled application-generated structure should be constructed dynamically.

Values remain parameters.

---

# 19. Database Constraints

Application validation does not eliminate concurrency.

Critical invariants should also use database constraints where appropriate.

Common mechanisms include:

```text
NOT NULL
UNIQUE
FOREIGN KEY
CHECK
```

For example, a service-side uniqueness check improves user feedback, while the database unique constraint provides the final concurrent consistency boundary.

---

# 20. Transactions

Business operations that must be atomic should use explicit database transactions.

```text
BEGIN
  │
  ▼
validate current durable state
  │
  ▼
apply state changes
  │
  ▼
COMMIT
```

Failure:

```text
BEGIN
  │
  ▼
error
  │
  ▼
ROLLBACK
```

---

# 21. Lock Duration

Do not unnecessarily hold database locks while calling external services.

Example notification flow:

```text
BEGIN
  │
mark PROCESSING
  │
COMMIT
  │
  ▼
external provider
  │
  ▼
BEGIN
  │
persist delivery result
  │
COMMIT
```

This does not eliminate every distributed failure mode, so delivery should also use durable lifecycle/idempotency semantics.

---

# 22. Idempotency

Operations vulnerable to duplicate submission or retry should use durable idempotency where appropriate.

Examples include:

```text
notification creation
payment operations
provider callbacks
asynchronous external requests
```

In-memory deduplication alone is insufficient when multiple application replicas exist.

---

# 23. Payment Security

Gold Crown Intl financial-domain records should not become a storage location for sensitive payment credentials.

The application should store only the provider/payment information required by its business model.

Never place full payment credentials in:

```text
logs
audit metadata
notifications
general JSON metadata
error messages
```

External payment integrations must define their own credential-handling boundary when implemented.

---

# 24. Money Integrity

Authoritative monetary values use integer minor units and explicit currency.

This reduces the risk of floating-point arithmetic errors.

Currency must remain explicit so that unrelated currencies are not silently combined in financial reporting.

---

# 25. Notification Security

Notification content may contain operational or guest-related information.

Notification records should not contain:

```text
SMTP passwords
provider API keys
OAuth tokens
authorization headers
database credentials
```

Provider credentials belong to infrastructure configuration.

---

# 26. Notification Retries

Notification retries use the persisted rendered notification content.

This helps prevent a queued message from unexpectedly changing because a template was modified after notification creation.

Retry logic should be bounded by:

```text
retryability
attempt count
maximum attempts
backoff
```

---

# 27. Logging Security

Structured logs may contain correlation data such as:

```text
request_id
property_id
user_id
reservation_id
payment_id
component
operation
status
duration
```

Logs must not contain:

```text
passwords
authentication tokens
session secrets
database passwords
Redis passwords
OAuth tokens
SMTP passwords
private keys
complete authorization headers
payment credentials
```

---

# 28. Guest Information in Logs

Guest personal information should not be placed into general application logs merely for convenience.

Prefer stable internal identifiers for correlation when possible.

Example:

```text
guest_id
```

rather than unrestricted personal details.

---

# 29. Error Handling

Public API errors must not expose implementation internals.

Unsafe examples:

```text
raw SQL errors
stack traces
filesystem paths
connection strings
provider payloads containing credentials
```

Internal logs may contain technical diagnostics where necessary, but still must not expose secret values.

---

# 30. Request Correlation

The server generates its own canonical request ID.

Client-provided request identifiers are not trusted as the primary server correlation identity.

This reduces client control over internal correlation/logging fields.

---

# 31. Security Headers

The HTTP layer applies defensive response headers including controls for:

```text
content sniffing
framing
content security policy
referrer policy
browser capability policy
```

HSTS should only be enabled when requests are actually served over HTTPS in the deployment architecture.

Security headers do not replace authentication, authorization, or TLS.

---

# 32. CORS

CORS controls whether browsers expose cross-origin responses to frontend code.

It is not an authentication mechanism.

It is not an authorization mechanism.

Production CORS should use the real Gold Crown Intl frontend origin rather than development or placeholder origins.

---

# 33. TLS

Passwords and authentication credentials should only cross external networks using appropriately protected transport. OWASP explicitly recommends transmitting passwords only over TLS or another strong transport. 【4-8ad2f4】

Gold Crown Intl production deployment must therefore establish:

```text
real hostname
TLS certificate
certificate renewal
private-key protection
trusted ingress/gateway
```

The current example hostname is not production configuration.

---

# 34. Secrets

Sensitive configuration includes:

```text
DB_PASSWORD
REDIS_PASSWORD
AUTH_ACCESS_TOKEN_SECRET
AUTH_REFRESH_TOKEN_SECRET
BOOTSTRAP_ADMIN_PASSWORD
future provider credentials
TLS private keys
```

These values must not be committed into source control.

---

# 35. Kubernetes Secrets

The repository includes:

```text
deploy/kubernetes/secret.example.yaml
```

This is only a template.

A production secret-management system still needs to be selected and integrated.

Plain example manifests must not become the production credential source.

---

# 36. Kubernetes Workload Isolation

Each workload receives only required secrets where practical.

```text
API
├── DB password
├── Redis password
└── authentication secrets
```

```text
Worker
├── DB password
└── Redis password
```

```text
Migration
└── DB password
```

```text
Bootstrap
├── DB password
└── bootstrap identity credentials
```

This boundary should remain narrow as new integrations are introduced.

---

# 37. Container Security

The Kubernetes manifests configure defensive workload settings such as:

```text
runAsNonRoot
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities: drop ALL
RuntimeDefault seccomp
```

Kubernetes documents security contexts as the mechanism for configuring privilege/access controls, including `allowPrivilegeEscalation` and read-only root filesystems. 【5-cbdf09】

These settings should not be weakened merely to work around an application defect.

---

# 38. Writable Filesystems

Runtime containers use an explicitly writable temporary directory where needed.

This allows the container's root filesystem to remain read-only while providing bounded temporary runtime storage.

Persistent business data must not depend on a pod's ephemeral filesystem.

---

# 39. Container Images

Application runtime images should not contain unnecessary build tooling or source material.

Images should be rebuilt regularly as dependencies/base images are updated and should eventually be identified by immutable deployment tags or digests.

Production deployment should not rely indefinitely on mutable:

```text
latest
```

tags.

---

# 40. PostgreSQL Security

Production PostgreSQL design should define:

```text
authenticated access
network restrictions
TLS requirements
roles/privileges
backup encryption
restore process
patching
monitoring
connection limits
```

Application credentials should have only the database privileges they require.

Administrative database credentials should not be used routinely by the application.

---

# 41. Redis Security

Production Redis design should define:

```text
authentication
network isolation
TLS where required
persistence expectations
failure semantics
operational monitoring
```

Do not expose Redis directly to untrusted networks.

---

# 42. Database Backups

Backups are a security and availability requirement because integrity includes the ability to recover from destructive events.

Before production:

```text
define backup schedule
define retention
protect backup credentials
encrypt backups where required
test restore
document recovery procedure
```

A backup that has never been restored in testing should not be assumed sufficient.

---

# 43. Migration Security

Schema migrations can have broad database privileges and potentially destructive effects.

Migration execution should therefore be controlled.

Review migrations for:

```text
unexpected data loss
unsafe defaults
privilege changes
incorrect constraints
cross-property data exposure
unbounded backfills
```

Production migrations should be tied to a reviewed release process.

---

# 44. Auditability

Security-sensitive changes should be auditable where appropriate.

Examples may include:

```text
authentication events
permission changes
administrator operations
financial state changes
sensitive configuration actions
```

Audit records should describe important events without duplicating secrets or unrestricted sensitive payloads.

---

# 45. Dependency Security

Go dependencies are managed through:

```text
go.mod
go.sum
```

Developers should review intentional dependency changes.

Container base images and third-party dependencies should be updated through a maintained patching process.

Automated dependency/security scanning may be added to CI.

---

# 46. Frontend Security Boundary

The frontend is an untrusted client from the backend's perspective.

Never rely only on the frontend to enforce:

```text
authorization
property isolation
financial permissions
workflow state
validation
```

The API must independently enforce these rules.

Frontend source code must never contain server-side secrets.

---

# 47. External Provider Security

Future provider integrations may include:

```text
email providers
payment providers
object storage
other hotel integrations
```

Each integration should have:

```text
dedicated credentials
minimum required scope
timeout policy
safe logging
error translation
credential rotation process
test/sandbox separation
```

Provider-specific secrets should not leak into generic domain metadata.

---

# 48. Rate Limiting

The shared error model includes rate-limited semantics, but production rate-limiting architecture still needs to be finalized.

Rate limits may be appropriate around:

```text
authentication
password recovery
public write endpoints
provider-triggering operations
expensive reports
```

Exact limits should be determined based on real application behavior and threat modeling rather than arbitrary numbers.

---

# 49. Authentication Hardening

Before production authentication should be reviewed against current application requirements, including controls around:

```text
password strength
credential storage
login throttling
session/token lifecycle
password recovery
sensitive-action reauthentication
MFA strategy
administrator access
```

OWASP's authentication guidance explicitly covers password strength, secure password storage, reauthentication, automated attack protection, and multi-factor authentication considerations. 【4-8ad2f4】

---

# 50. Incident Response

A production security plan should define what happens after suspected compromise.

At minimum, establish processes for:

```text
credential revocation
token invalidation
secret rotation
access review
audit preservation
containment
recovery
communication
post-incident review
```

The detailed incident-response procedure is an operational deliverable still to be established.

---

# 51. Security Testing

The following testing layers should be developed before production:

```text
authentication tests
authorization tests
cross-property access tests
SQL/persistence integration tests
session lifecycle tests
financial workflow tests
idempotency tests
concurrency tests
input validation tests
security-header tests
secret leakage checks
dependency scanning
container scanning
```

Security should not rely exclusively on manual review.

---

# 52. Property Isolation Testing

Tests should explicitly attempt invalid cross-property access.

For example:

```text
identity authorized for property A
           │
           ▼
requests resource from property B
           │
           ▼
must not receive property B resource
```

Positive tests alone are insufficient for authorization boundaries.

---

# 53. Financial Security Testing

Test that users lacking financial permissions cannot retrieve financial report data even if they have access to operational property reports.

The reporting route separation was designed to make this boundary explicit.

---

# 54. Notification Security Testing

Test:

```text
property isolation
template ownership
global template mutation restrictions
worker endpoint authorization
idempotency
retry limits
provider-error sanitization
```

Do not expose provider credentials through notification failure metadata.

---

# 55. Production Readiness Security Checklist

Before describing Gold Crown Intl as production-ready:

```text
[ ] complete authentication integration
[ ] complete authorization integration
[ ] cross-property access tests
[ ] administrator bootstrap secured
[ ] production secret manager selected
[ ] development credentials removed
[ ] authentication secrets rotated/generated
[ ] real TLS configured
[ ] real CORS origin configured
[ ] database networking restricted
[ ] Redis networking restricted
[ ] database backups configured
[ ] restore tested
[ ] audit behavior verified
[ ] notification provider secured
[ ] financial permissions verified
[ ] dependency scanning established
[ ] container scanning established
[ ] monitoring/alerting established
[ ] incident-response process documented
[ ] operational access/RBAC reviewed
```

---

# 56. Non-Goals

This architecture does not claim that:

```text
containers make the system impossible to compromise
Kubernetes automatically secures the application
TLS replaces authorization
CORS replaces authentication
database constraints replace domain validation
logging creates auditability by itself
```

Security depends on the combination of controls and their correct operation.

---

# 57. Reporting Security

Reporting can aggregate sensitive information across multiple operational domains.

A report may expose more information than any one source record.

Therefore reporting authorization should account for:

```text
property scope
operational permissions
financial permissions
time range
future export capabilities
```

Bulk export functionality, if added later, should receive its own security review.

---

# 58. Security Review Triggers

Perform explicit security review when introducing:

```text
new authentication methods
new administrator permissions
new payment provider
new external integration
file upload
public sharing
bulk export
new secret type
cross-property feature
new worker control endpoint
new ingress path
new externally reachable service
```

---

# 59. Security Principle

The central security rule is:

```text
Do not trust a boundary simply because
the request already passed another boundary.
```

Examples:

```text
authenticated
    does not mean
authorized

valid resource ID
    does not mean
property access

inside cluster
    does not mean
trusted

frontend validation
    does not mean
server validation

successful provider response
    does not mean
database state was persisted
```

---

# 60. Summary

Gold Crown Intl security is layered:

```text
TLS
 │
 ▼
HTTP Security Controls
 │
 ▼
Authentication
 │
 ▼
Authorization
 │
 ▼
Property Isolation
 │
 ▼
Domain Validation
 │
 ▼
Transactional Persistence
 │
 ▼
Database Constraints
 │
 ▼
Audit / Monitoring
```

No single layer should be treated as sufficient by itself.

The objective is to make security boundaries explicit, testable, least-privileged, and maintainable as Gold Crown Intl evolves.
