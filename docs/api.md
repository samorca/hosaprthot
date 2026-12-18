# Gold Crown Intl API

## 1. Overview

Gold Crown Intl exposes an HTTP API for the hotel and property management platform.

The API is implemented in Go using the standard HTTP stack and shared infrastructure under:

```text
internal/platform/httpserver
```

Business HTTP handlers and route registration remain inside their owning domains.

The API is currently under active development. This document distinguishes established API conventions from domain endpoints that still depend on final application composition.

---

# 2. Base Path

Versioned application endpoints use:

```text
/api/v1
```

The API root is:

```http
GET /api/v1
```

Platform health endpoints intentionally live outside the versioned business API:

```http
GET /healthz
GET /readyz
```

---

# 3. Transport

The deployed API is intended to be served over HTTPS.

Local development may use plain HTTP:

```text
http://localhost:8080
```

Example:

```bash
curl http://localhost:8080/api/v1
```

Production TLS termination depends on the deployed ingress/gateway infrastructure.

---

# 4. API Root

Request:

```http
GET /api/v1
```

The platform router currently returns a small API metadata response.

Conceptually:

```json
{
  "data": {
    "name": "gcirh",
    "version": "v1",
    "status": "available"
  }
}
```

The technical API name remains `gcirh` internally while the product identity is Gold Crown Intl.

---

# 5. Liveness

Endpoint:

```http
GET /healthz
```

Purpose:

```text
Is the API process alive enough to respond to HTTP requests?
```

This is designed as process liveness rather than a comprehensive dependency check.

Example:

```bash
curl http://localhost:8080/healthz
```

Expected response shape:

```json
{
  "data": {
    "status": "ok"
  }
}
```

---

# 6. Readiness

Endpoint:

```http
GET /readyz
```

Purpose:

```text
Should this application instance currently receive application traffic?
```

Readiness may inspect required platform dependencies such as PostgreSQL.

Example:

```bash
curl http://localhost:8080/readyz
```

Ready response:

```json
{
  "data": {
    "status": "ready"
  }
}
```

Readiness failure uses the standard error envelope.

---

# 7. Successful Response Envelope

Successful JSON responses use:

```json
{
  "data": {}
}
```

Collection endpoints may additionally contain metadata:

```json
{
  "data": [],
  "meta": {}
}
```

The shared response writer is implemented by:

```text
internal/platform/httpserver/response.go
```

---

# 8. Paginated Response Envelope

Paginated endpoints may return:

```json
{
  "data": [],
  "meta": {
    "page": 1,
    "page_size": 20,
    "total_items": 100,
    "total_pages": 5
  }
}
```

Exact pagination behavior is owned by the shared pagination package and each collection endpoint.

---

# 9. Error Envelope

Errors use the general shape:

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "request validation failed",
    "details": {},
    "request_id": "..."
  }
}
```

The public error intentionally excludes internal implementation details.

---

# 10. Error Codes and HTTP Status

The shared HTTP layer maps application error categories to HTTP semantics.

Current categories include concepts such as:

```text
invalid argument
validation failed
unauthenticated
forbidden
not found
conflict
already exists
precondition failed
rate limited
unavailable
internal
```

Clients should use both:

```text
HTTP status
```

and:

```text
stable application error code
```

when making programmatic decisions.

Clients should not depend on internal error strings.

---

# 11. Internal Errors

Unexpected internal failures are returned as a safe generic internal response.

The API must not expose:

```text
SQL statements
database credentials
stack traces
provider credentials
authentication secrets
internal filesystem paths
```

through the public error body.

Detailed diagnostics belong in server-side logs.

---

# 12. Request IDs

The HTTP middleware generates a server-controlled request identifier.

The response header is:

```http
X-Request-ID
```

The same identifier is associated with request-scoped logging.

Clients can provide the returned request ID when reporting failed API calls.

---

# 13. Incoming Request IDs

An incoming:

```http
X-Request-ID
```

is not automatically trusted as the API's canonical request identifier.

The server generates its own canonical value.

This prevents untrusted clients from controlling the primary server correlation identity.

---

# 14. JSON

Application request/response bodies use JSON where applicable.

Typical request header:

```http
Content-Type: application/json
```

Successful JSON responses use:

```http
Content-Type: application/json; charset=utf-8
```

---

# 15. Strict JSON Parsing

Where domain handlers use strict decoding, unknown fields may be rejected rather than silently ignored.

This is particularly useful for state-changing operations because a misspelled client field should not appear to succeed.

Example problematic request:

```json
{
  "recpient": "guest@example.com"
}
```

if the expected field is:

```json
{
  "recipient": "guest@example.com"
}
```

The handler should return a validation failure rather than silently dropping an important input.

---

# 16. Authentication

Protected business endpoints require authentication.

The authentication architecture is separate from domain handlers:

```text
Request
   │
   ▼
Authentication Middleware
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

Operational staff with an active staff profile and assigned employee number can
sign in with `POST /api/v1/auth/staff-pin/login` using `employee_id` and `pin`.
First, they must sign in with their existing password and set their own PIN via
authenticated `POST /api/v1/auth/staff-pin`, passing `employee_id`,
`current_password` and `pin`. PINs are 8–12 digits; employee IDs used for PIN
login must be globally unique, case-insensitive, and contain only letters,
digits, `.`, `_` or `-`. Managers and organization-level accounts cannot use
PIN login. Password login remains available.

`GET /api/v1/auth/sessions` returns the authenticated user's sign-in sessions,
including the authentication method, creation time, network IP and user agent.
The IP is the directly connected peer and can be a reverse proxy, not the
employee's geographic location. No geolocation lookup is performed.

---

# 17. Authorization

Authentication does not automatically grant access to every property or operation.

Authorization may depend on:

```text
identity
role
permission
property
operation
resource
```

For example:

```text
reporting.read
```

and:

```text
reporting.financial.read
```

are conceptually different authorities.

---

# 18. Property-Scoped APIs

Many business endpoints are property scoped.

The established routing convention is:

```text
/api/v1/properties/{propertyID}/...
```

This makes the property boundary explicit in the URL as well as in service/repository authorization.

Possession of a resource identifier must not bypass the property boundary.

---

# 19. Reporting API

`GET /api/v1/organizations/{organizationID}/reports/operational` requires
the organization-scoped `report.read` permission and RFC3339 `from` and `to`
parameters. It returns one row per associated, non-deleted property. Room
counts and occupancy reflect current room status at `as_of`, not historical
room-nights: occupancy is occupied active rooms divided by active rooms
excluding out-of-order rooms, or null when the denominator is zero. Ready rooms
are active rooms currently marked available. Housekeeping completions,
average elapsed minutes for completed tasks with a start time, and resolved
maintenance orders are filtered by their completion timestamps in the
inclusive reporting period.

The reporting package establishes the following property-scoped routes.

Every report requires an explicit reporting period:

```text
from
to
```

using RFC3339 timestamps.

Example:

```text
?from=2026-12-01T00:00:00Z&to=2026-12-07T23:59:59Z
```

---

## Dashboard Report

```http
GET /api/v1/properties/{propertyID}/reports/dashboard
```

Contains non-financial operational summary information and is protected by the
property-scoped `dashboard.read` permission. This is separate from
`report.read`, which is required for broader operational reports. Staff-facing
navigation and dashboard sections use the effective permissions returned for
the selected property; the API remains authoritative for every request.

The staff dashboard presents attention items, active work, and completed work,
with links to the responsible workflow. Its task and reservation counts refer
to records created during the property-local day, not the entire open backlog.

After sign-in, the web Central Hub shows role-appropriate workspace cards.
Selecting a workspace reveals its available tools; inventory is under Operations.
Where permissions allow, Front Desk and Operations cards show today's
property-scoped operational counts, and Finance shows gross payments received
today by currency. The figures come from the normal reporting API for both
showcase and live properties, refresh every minute, and are not sample values.
The finance metric requires both `report.read` and `reporting.financial.read`;
the property-wide cleaning metric requires `housekeeping.team.read`.
The existing role-specific operational dashboards remain available through
“View my operational dashboard”. Owner and CEO overviews use the organization
operational report. CEO memberships remain read-only, and organization owners
are limited to their own organization memberships.

Workspaces are navigation, not an authorization boundary: backend permissions
control real modules and API requests. Permissions from multiple assigned roles
are additive. The dashboard API omits unauthorized sections: reservation, stay
and occupancy summaries require `reservation.read`; property-wide cleaning
requires `housekeeping.team.read`; maintenance requires `maintenance.read`.
The broader `report.read` permission grants all operational summary sections.
On the development showcase property, unavailable tools have explicitly
labelled fictional interactive previews. These previews are temporary browser
state only; they do not save HR, financial, marketing or operational records.

Housekeepers use the authenticated-user task list:

```http
GET /api/v1/properties/{propertyID}/housekeeping/tasks/mine
```

The server filters this result to the signed-in user's assignments and ignores
any caller-supplied assignee filter.
Property-wide task listings at
`GET /api/v1/properties/{propertyID}/housekeeping/tasks` require
`housekeeping.team.read`, which is not granted to the housekeeper role.

## Dining menus

`GET /api/v1/public/properties/{slug}/menu` lists a published property's menu.
Photo content is available at `GET /api/v1/public/properties/{slug}/menu/{itemID}/photo`.
Both check that the property remains publicly visible; archived dishes are hidden.
Unavailable dishes remain visible and are marked unavailable. Public menu
responses are paginated with `page`, `page_size`, and `meta.has_next`.

Property staff with `dining.menu.manage` can use
`GET/POST /api/v1/properties/{propertyID}/menu`, `PUT .../menu/{itemID}`,
`POST .../menu/{itemID}/archive`, and `GET/POST .../menu/{itemID}/photo`.
Dish inputs require `name`, `category`, `currency`, integer `price_minor`,
and `available`; `description` and `allergens` are optional. Creation requires
the current property currency. Editing preserves the dish's stored currency.
Photos are public JPEG or PNG files up to 5 MiB and 20 megapixels. Archiving
hides a dish rather than deleting it. Menu browsing does not place orders or
collect payment.

The staff Kitchen & Dining page provides a property-specific menu link and QR
code. The link must be reachable by guests and the property must be public.
Photos may contain embedded metadata; staff should remove any information they
do not wish to publish.

## Property Activity History

```http
GET /api/v1/properties/{propertyID}/audit/events
```

Returns append-only audit events for a property and requires `audit.read` in
that property scope. Event records include the actor label when available,
action, resource type, outcome, timestamp, request/device context, and any
domain-specific before/after state that was recorded.

Audit ingestion and cross-property investigation endpoints are not intended
for ordinary staff clients.

## Reservation Mutation Permissions

Staff reservation endpoints use separate property-scoped capabilities:

| Operation | Permission |
|---|---|
| Create a reservation | `reservation.create` |
| Edit, change the stay, or confirm | `reservation.update` |
| Cancel or delete an eligible reservation | `reservation.cancel` |

This keeps a front-desk role from receiving cancellation controls merely
because it can create bookings.

---

## Complete Property Summary

```http
GET /api/v1/properties/{propertyID}/reports/summary
```

Contains operational and financial reporting information.

This endpoint should therefore require the financial reporting authorization boundary in addition to normal report access.

---

## Operational Report

```http
GET /api/v1/properties/{propertyID}/reports/operational
```

Contains combined non-financial operational metrics as top-level `rooms`,
`occupancy`, `reservations`, `stays`, `housekeeping`, and `maintenance`
objects. `occupancy.occupancy_rate` is a percentage.

---

## Reservation Report

```http
GET /api/v1/properties/{propertyID}/reports/reservations
```

---

## Stay Report

```http
GET /api/v1/properties/{propertyID}/reports/stays
```

---

## Occupancy Report

```http
GET /api/v1/properties/{propertyID}/reports/occupancy
```

---

## Room Report

```http
GET /api/v1/properties/{propertyID}/reports/rooms
```

---

## Housekeeping Report

```http
GET /api/v1/properties/{propertyID}/reports/housekeeping
```

---

## Maintenance Report

```http
GET /api/v1/properties/{propertyID}/reports/maintenance
```

---

## Financial Report

```http
GET /api/v1/properties/{propertyID}/reports/financial
```

This requires the financial-reporting authorization boundary. The response
contains a `summaries` array with one entry per currency; each entry has
separate `invoices` and `payments` objects with amounts in minor currency units.

---

## Trend Report

```http
GET /api/v1/properties/{propertyID}/reports/trends
```

The current trend model includes:

```text
occupancy
reservations
revenue
```

Because it contains revenue data, it belongs behind the financial reporting boundary.

---

# 20. Notification API

The notification package establishes property-level notification routes.

Base:

```text
/api/v1/properties/{propertyID}/notifications
```

---

## List Notifications

```http
GET /api/v1/properties/{propertyID}/notifications
```

---

## Get Notification

```http
GET /api/v1/properties/{propertyID}/notifications/{notificationID}
```

---

## Create Rendered Notification

```http
POST /api/v1/properties/{propertyID}/notifications
```

This creates a durable notification using already-rendered content.

---

## Create Notification from Template

```http
POST /api/v1/properties/{propertyID}/notifications/from-template
```

The template is rendered once and the rendered message is persisted.

---

## Cancel Notification

```http
POST /api/v1/properties/{propertyID}/notifications/{notificationID}/cancel
```

---

## Delete Eligible Notification

```http
DELETE /api/v1/properties/{propertyID}/notifications/{notificationID}
```

Deletion remains constrained by notification lifecycle policy.

---

# 21. Property Notification Templates

Base:

```text
/api/v1/properties/{propertyID}/notification-templates
```

Routes include:

```http
GET /api/v1/properties/{propertyID}/notification-templates
```

```http
GET /api/v1/properties/{propertyID}/notification-templates/{templateID}
```

```http
POST /api/v1/properties/{propertyID}/notification-templates
```

```http
PUT /api/v1/properties/{propertyID}/notification-templates/{templateID}
```

```http
DELETE /api/v1/properties/{propertyID}/notification-templates/{templateID}
```

Property administrators must not be able to mutate global templates merely because those templates are readable as fallback templates.

---

# 22. System Notification Templates

System/global notification templates use:

```text
/api/v1/notifications/templates
```

Routes include:

```http
GET /api/v1/notifications/templates
GET /api/v1/notifications/templates/{templateID}

POST /api/v1/notifications/templates

PUT /api/v1/notifications/templates/{templateID}

DELETE /api/v1/notifications/templates/{templateID}
```

These routes should have a stronger system/global authorization boundary than ordinary property template management.

---

# 23. Notification Worker Endpoints

Internal delivery operations use:

```text
/api/v1/notifications/delivery
```

Established routes include:

```http
POST /api/v1/notifications/delivery/acquire
```

```http
POST /api/v1/notifications/delivery/{notificationID}/start
```

```http
POST /api/v1/notifications/delivery/{notificationID}/sent
```

```http
POST /api/v1/notifications/delivery/{notificationID}/failed
```

```http
POST /api/v1/notifications/delivery/{notificationID}/process-email
```

These are internal/service operations.

They should not receive the same authorization policy as ordinary hotel-user endpoints.

---

# 24. Notification Delivery States

The API representation is based on the notification lifecycle:

```text
PENDING
   │
   ▼
PROCESSING
   │
   ├── SENT
   │
   └── FAILED
         │
         └── retry when eligible
```

Eligible notifications may also become:

```text
CANCELLED
```

Clients should not invent state transitions by directly editing notification state.

State transitions are owned by the notification service.

---

# 25. Reporting Periods

Reporting routes require:

```text
from=<RFC3339>
to=<RFC3339>
```

Example:

```bash
curl \
  'http://localhost:8080/api/v1/properties/PROPERTY_ID/reports/occupancy?from=2026-12-01T00:00:00Z&to=2026-12-07T23:59:59Z'
```

The reporting service also constrains reporting periods according to service policy.

---

# 26. Financial Values

Financial APIs use exact minor-unit values.

Conceptually:

```json
{
  "currency": "USD",
  "gross_collected_minor": 15000
}
```

Clients should not interpret the integer as a binary floating-point currency amount.

Currency must remain explicit.

---

# 27. Multiple Currencies

A financial response may contain more than one currency summary.

Conceptually:

```json
{
  "data": {
    "summaries": [
      {
        "currency": "USD"
      },
      {
        "currency": "ZAR"
      }
    ]
  }
}
```

The API does not imply that these values can be added together.

Currency conversion requires an explicit conversion model that is not currently part of the reporting architecture.

---

# 28. Cache Control

Sensitive reporting and notification responses are intended to use private/non-store cache behavior where implemented by their handlers.

This reduces accidental storage of operational or financial responses in shared caches.

---

# 29. Security Headers

The HTTP platform applies baseline browser-oriented response security headers.

The JSON API uses a restrictive content security policy because it does not need browser-executable resources.

This does not replace:

```text
TLS
authentication
authorization
CORS
input validation
safe output handling
```

---

# 30. CORS

CORS is configured through:

```text
CORS_ALLOWED_ORIGINS
CORS_ALLOWED_METHODS
CORS_ALLOWED_HEADERS
CORS_ALLOW_CREDENTIALS
```

Local development commonly permits the configured local web origins.

Production must use the actual Gold Crown Intl frontend origin.

CORS is a browser policy and must not be treated as authorization.

---

# 31. Pagination

Collection endpoints may support shared pagination parameters.

The exact parameter names and limits should be documented from the shared pagination implementation and domain handlers when final API composition is verified.

Clients should use returned metadata rather than assuming collection size.

---

# 32. Time Format

HTTP timestamps should use RFC3339 where the handler expects textual timestamps.

Example:

```text
2026-12-07T20:00:00Z
```

Clients should send explicit timezone information rather than ambiguous local times.

---

# 33. Content Validation

Domain validation remains authoritative even when client-side validation exists.

A web application preventing invalid input is useful for usability, but the API must independently enforce business invariants.

---

# 34. Idempotency

Where supported by a domain operation, clients should supply the documented idempotency key rather than relying on network behavior to prevent duplicate processing.

Notification creation already has a durable idempotency concept.

Payment operations should similarly preserve explicit idempotency boundaries where appropriate.

---

# 35. HTTP Method Semantics

General route conventions are:

```text
GET
    retrieve

POST
    create resource or request explicit action

PUT
    replace/update according to domain contract

DELETE
    delete according to domain policy
```

Action endpoints such as:

```text
/cancel
/start
/sent
/failed
```

use POST because they represent domain lifecycle actions rather than arbitrary field updates.

---

# 36. API Versioning

Current API prefix:

```text
/api/v1
```

Breaking public API changes should not silently redefine established contracts.

When compatibility cannot reasonably be maintained, API versioning strategy should be considered deliberately.

---

# 37. API and Domain Boundaries

HTTP URLs should not determine the internal architecture.

For example:

```text
HTTP
   │
   ▼
Reservation Handler
   │
   ▼
Reservation Service
   │
   ▼
Reservation Repository
```

Handlers translate HTTP into application operations.

They do not replace domain services.

---

# 38. Internal vs Public APIs

Not every handler is intended for public internet clients.

Examples of internal operations:

```text
notification queue acquisition
marking provider delivery state
worker processing endpoints
system/global administration
```

Route registration must preserve this distinction through authentication, authorization, and network exposure where appropriate.

---

# 39. API Logging

Request logs may include:

```text
request ID
HTTP method
path
status
duration
request size
response size
remote address
```

---

## Reservation Payment Links and Paystack Webhooks

Guests can send `payment_choice: "reserve"` to the public reservation creation
endpoint to confirm without payment, or `"online"` to start hosted checkout.
The response contains the reservation and a `checkout` status. `redirect`
includes an HTTPS `checkout_url`; confirmation follows a verified webhook, not
the browser return. If checkout or confirmation fails after the reservation is
created, the response retains its reference and reports `failed` or
`confirmation_failed`; guests should contact the hotel instead of rebooking.
Omitting the choice retains the existing pending-request behavior.

The development showcase records a clearly labelled simulated payment and
confirms the demo reservation without contacting a payment provider.
Before accepting live payments, configure and test Paystack and its webhook.
The existing reservation hold can expire while checkout remains open: a later
successful payment requires manual reconciliation or refund if the reservation
has already been cancelled. Public booking also needs deployment-level abuse
controls before exposure to the internet.

Staff can create a hosted payment link from a pending reservation:

```http
POST /api/v1/properties/{propertyID}/reservations/{reservationID}/payment-link
```

The request accepts `provider` and an optional `customer_email`. When omitted,
the reservation guest's saved email is used. The payment amount and currency
are taken from the reservation's pricing snapshot. The response includes
`checkout_url` and `payment_request_email_queued`; the email is durably queued
for Brevo delivery by the worker.

Paystack sends signed events to:

```http
POST /api/v1/webhooks/paystack
```

The handler validates the Paystack signature and re-verifies the transaction
with Paystack before changing payment state. A successful payment linked to a
reservation confirms that reservation. Repeated provider events are handled
idempotently. Confirmation, a reminder scheduled 24 hours before arrival, and
check-in information are queued using the property's configured timezone.

Request or response bodies should not be indiscriminately logged.

Authorization headers, tokens, passwords, and sensitive guest/payment fields must not be exposed through routine access logging.

---

# 40. Unknown Routes

Unknown API routes should return a normal safe not-found error.

They should not return server internals or route debugging information in production.

---

# 41. Future API Documentation

Once all domain routes are fully composed, this document should be expanded with the definitive endpoints for:

```text
authentication
users
properties
rooms
pricing
availability
reservations
guests
stays
housekeeping
maintenance
billing
payments
audit
```

The public multi-property booking directory and availability search are
registered:

```text
GET  /api/v1/public/organizations/{organizationSlug}/properties
POST /api/v1/public/organizations/{organizationSlug}/availability/search
```

The property directory accepts pagination and an optional `location` search
term. Availability search accepts `property_slug` and/or `location`, plus
`check_in`, `check_out` (`YYYY-MM-DD`), `adults`, `children`, and `rooms`.
Results include published properties and available room-type offers with the
applicable public rate plan, per-room accommodation subtotal, currency,
occupancy capacity, and remaining inventory. Search results are indicative;
reservation creation revalidates availability and pricing.

The public room-request endpoint is currently registered:

```text
POST /api/v1/public/properties/{propertyID}/reservations
```

It accepts room type, rate plan, stay dates, occupancy, guest contact details,
travel-from/travel-to countries, and optional special requests. The server
rechecks availability and pricing and creates a `PENDING` reservation; staff
must confirm it before payment instructions are sent.

Do not add guessed endpoint contracts here before verifying their actual registered routes.

---

# 42. OpenAPI

A generated/maintained OpenAPI contract may be introduced later.

If added, it should reflect the implemented handlers rather than becoming an independent description that silently diverges from application behavior.

A future pipeline may validate generated/declared API contracts during CI.

---

# 43. Local API Testing

Start the API:

```bash
make api
```

or the complete development environment:

```bash
make dev
```

Check liveness:

```bash
curl http://localhost:8080/healthz
```

Check readiness:

```bash
curl http://localhost:8080/readyz
```

Check API root:

```bash
curl http://localhost:8080/api/v1
```

---

# 44. Container API Testing

Start Docker Compose:

```bash
make compose-up-build
```

Inspect:

```bash
make compose-ps
```

Follow API logs:

```bash
docker compose logs -f api
```

Then test:

```bash
curl http://localhost:8080/healthz
```

---

# 45. Current Status

The HTTP infrastructure and several domain route definitions have been established, but the API composition root still requires full wiring across the domain packages.

Therefore:

```text
documented route contract
        !=
guarantee that every route is currently registered
```

until `cmd/api/main.go` has been completed and integration-tested.

This distinction should remain explicit during development.

---

# 46. API Design Rules

### Rule 1

Never expose raw infrastructure errors.

### Rule 2

Generate a server-controlled request ID.

### Rule 3

Property-scoped resources preserve the property boundary.

### Rule 4

Authentication and authorization remain distinct.

### Rule 5

Financial authorization can be stricter than operational-report authorization.

### Rule 6

State transitions go through domain services.

### Rule 7

Money includes explicit currency and exact minor-unit values.

### Rule 8

Internal worker APIs are not ordinary public user APIs.

### Rule 9

CORS is not security authorization.

### Rule 10

API documentation must describe implemented contracts, not guessed future endpoints.

---

# 47. Summary

Gold Crown Intl's API architecture is:

```text
HTTP Request
     │
     ▼
Platform Middleware
     │
     ▼
Authentication / Authorization
     │
     ▼
Domain Route
     │
     ▼
Handler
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

Public API behavior is expressed through stable response envelopes and application errors, while database details, provider credentials, stack traces, and other internal implementation information remain server-side.
