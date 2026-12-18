# Gold Crown Intl Configuration

## 1. Overview

Gold Crown Intl uses environment-based runtime configuration.

Shared application configuration is owned by:

```text
internal/platform/config/config.go
```

The major configuration groups are:

```text
APP_*
DEMO_DATA_ENABLED
HTTP_*
DB_*
REDIS_*
AUTH_*
CORS_*
LOG_*
```

The background worker additionally uses:

```text
WORKER_*
```

The administrator bootstrap command uses:

```text
BOOTSTRAP_ADMIN_*
```

Configuration should remain external to compiled application code.

---

# 2. Configuration Principles

Gold Crown Intl follows these configuration rules:

1. Non-secret configuration may be stored in environment files or Kubernetes ConfigMaps.
2. Passwords, signing keys, API keys, and similar credentials are secrets.
3. Production secrets must not be committed to Git.
4. Configuration should be validated during application startup.
5. Invalid configuration should prevent startup rather than silently selecting dangerous values.
6. Database connection strings containing passwords must not be logged.
7. API and worker workloads should receive only the secrets they require.

---

# 3. Application Configuration

## APP_NAME

Application/product name.

Default:

```text
gcirh
```

Gold Crown Intl deployments should normally configure:

```bash
APP_NAME=Gold Crown Intl
```

---

## APP_ENV

Runtime environment.

Supported values:

```text
development
test
staging
production
```

Example:

```bash
APP_ENV=development
```

Production:

```bash
APP_ENV=production
```

## DEMO_DATA_ENABLED

Controls whether the API loads the local development showcase on startup.
The default is `true` when `APP_ENV=development` and `false` otherwise.
Enabling it outside development is rejected.

Disable the showcase locally with:

```bash
DEMO_DATA_ENABLED=false
```

---

## APP_VERSION

Application version identifier.

Local default:

```text
dev
```

Example:

```bash
APP_VERSION=v1.0.0
```

---

## APP_TIMEZONE

Application timezone.

The configured value must be recognized by Go's timezone database.

Example:

```bash
APP_TIMEZONE=Africa/Johannesburg
```

The application should still use explicit timestamps and UTC where appropriate for persistence and distributed processing.

---

# 4. HTTP Configuration

## HTTP_HOST

Address on which the HTTP server listens.

Default:

```text
0.0.0.0
```

Example:

```bash
HTTP_HOST=0.0.0.0
```

---

## HTTP_PORT

HTTP listening port.

Default:

```text
8080
```

Valid range:

```text
1-65535
```

Example:

```bash
HTTP_PORT=8080
```

---

## HTTP_READ_TIMEOUT

Maximum HTTP request-read duration.

Default:

```text
15s
```

Example:

```bash
HTTP_READ_TIMEOUT=15s
```

---

## HTTP_READ_HEADER_TIMEOUT

Maximum duration allowed while reading HTTP request headers.

Default:

```text
5s
```

Example:

```bash
HTTP_READ_HEADER_TIMEOUT=5s
```

---

## HTTP_WRITE_TIMEOUT

Maximum HTTP response-write duration.

Default:

```text
30s
```

Example:

```bash
HTTP_WRITE_TIMEOUT=30s
```

---

## HTTP_IDLE_TIMEOUT

Maximum idle HTTP connection duration.

Default:

```text
60s
```

Example:

```bash
HTTP_IDLE_TIMEOUT=60s
```

---

## HTTP_SHUTDOWN_TIMEOUT

Maximum graceful HTTP shutdown period.

Default:

```text
15s
```

Example:

```bash
HTTP_SHUTDOWN_TIMEOUT=15s
```

---

# 5. PostgreSQL Configuration

Gold Crown Intl uses PostgreSQL as its primary datastore.

## DB_HOST

PostgreSQL hostname.

Local default:

```text
localhost
```

Example for direct host development:

```bash
DB_HOST=localhost
```

Inside Docker Compose:

```bash
DB_HOST=postgres
```

The correct value depends on the network context.

---

## DB_PORT

PostgreSQL port.

Default:

```text
5432
```

Example:

```bash
DB_PORT=5432
```

---

## DB_USER

PostgreSQL username.

Default:

```text
gcirh
```

Example:

```bash
DB_USER=gcirh
```

---

## DB_PASSWORD

PostgreSQL password.

Example:

```bash
DB_PASSWORD=replace-with-secret
```

This is sensitive.

Never commit a production value.

---

## DB_NAME

PostgreSQL database name.

Default:

```text
gcirh
```

Example:

```bash
DB_NAME=gcirh
```

---

## DB_SSLMODE

PostgreSQL SSL mode.

Supported values in the shared configuration are:

```text
disable
allow
prefer
require
verify-ca
verify-full
```

Local development commonly uses:

```bash
DB_SSLMODE=disable
```

A deployed environment should select the value appropriate to its PostgreSQL infrastructure.

---

## DB_MAX_OPEN_CONNS

Maximum configured connection count used to size the application pool.

Default:

```text
25
```

Example:

```bash
DB_MAX_OPEN_CONNS=25
```

This should eventually be sized against:

```text
number of application replicas
PostgreSQL connection capacity
worker concurrency
expected workload
```

rather than increased arbitrarily.

---

## DB_MAX_IDLE_CONNS

Configured minimum/idle connection level used by the current PostgreSQL pool composition.

Default:

```text
10
```

Example:

```bash
DB_MAX_IDLE_CONNS=10
```

This value must not exceed:

```text
DB_MAX_OPEN_CONNS
```

---

## DB_CONN_MAX_LIFETIME

Maximum lifetime of a pooled PostgreSQL connection.

Default:

```text
30m
```

Example:

```bash
DB_CONN_MAX_LIFETIME=30m
```

---

## DB_CONN_MAX_IDLE_TIME

Maximum connection idle time.

Default:

```text
5m
```

Example:

```bash
DB_CONN_MAX_IDLE_TIME=5m
```

---

# 6. PostgreSQL DSN

The application constructs its PostgreSQL connection string from the configured database values.

The DSN contains the database password.

Therefore:

```text
DO NOT LOG THE DATABASE DSN
```

Do not include it in:

```text
normal logs
error responses
debug endpoints
metrics labels
audit records
```

---

# 7. Redis Configuration

## REDIS_HOST

Redis hostname.

Default:

```text
localhost
```

Inside Docker Compose:

```bash
REDIS_HOST=redis
```

---

## REDIS_PORT

Redis port.

Default:

```text
6379
```

Example:

```bash
REDIS_PORT=6379
```

---

## REDIS_PASSWORD

Redis authentication password.

Example:

```bash
REDIS_PASSWORD=replace-with-secret
```

Treat this as confidential.

---

## REDIS_DB

Redis logical database number.

Default:

```text
0
```

Example:

```bash
REDIS_DB=0
```

The configured value must not be negative.

---

## REDIS_DIAL_TIMEOUT

Redis connection timeout.

Default:

```text
5s
```

Example:

```bash
REDIS_DIAL_TIMEOUT=5s
```

---

## REDIS_READ_TIMEOUT

Redis read timeout.

Default:

```text
3s
```

Example:

```bash
REDIS_READ_TIMEOUT=3s
```

---

## REDIS_WRITE_TIMEOUT

Redis write timeout.

Default:

```text
3s
```

Example:

```bash
REDIS_WRITE_TIMEOUT=3s
```

---

# 8. Authentication Configuration

Authentication credentials must be treated as secrets.

## AUTH_ACCESS_TOKEN_SECRET

Secret material used by the access-token implementation.

Example:

```bash
AUTH_ACCESS_TOKEN_SECRET=replace-with-secret
```

Do not commit the real value.

---

## AUTH_REFRESH_TOKEN_SECRET

Secret material used by the refresh-token implementation.

Example:

```bash
AUTH_REFRESH_TOKEN_SECRET=replace-with-independent-secret
```

Access and refresh secrets should not intentionally share the same production value.

---

## AUTH_ACCESS_TOKEN_TTL

Access-token lifetime.

Current configuration default:

```text
15m
```

Example:

```bash
AUTH_ACCESS_TOKEN_TTL=15m
```

---

## AUTH_REFRESH_TOKEN_TTL

Refresh-token lifetime.

Current configuration default:

```text
168h
```

Equivalent to the currently configured seven-day default.

Example:

```bash
AUTH_REFRESH_TOKEN_TTL=168h
```

---

## AUTH_ISSUER

Authentication token issuer identity.

Default technical value:

```text
gcirh
```

Gold Crown Intl deployment example:

```bash
AUTH_ISSUER=goldcrownintl
```

---

# 9. CORS Configuration

CORS controls browser cross-origin access.

CORS is not authentication.

CORS is not authorization.

---

## CORS_ALLOWED_ORIGINS

Comma-separated browser origins permitted by the application configuration parser.

Local example:

```bash
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173,http://127.0.0.1:5173
```

Production should use the real Gold Crown Intl web application origin.

Do not leave an invented placeholder hostname in production.

---

## CORS_ALLOWED_METHODS

Example:

```bash
CORS_ALLOWED_METHODS=GET,POST,PUT,PATCH,DELETE,OPTIONS
```

---

## CORS_ALLOWED_HEADERS

Example:

```bash
CORS_ALLOWED_HEADERS=Accept,Authorization,Content-Type,X-Request-ID
```

---

## CORS_ALLOW_CREDENTIALS

Default:

```text
true
```

Example:

```bash
CORS_ALLOW_CREDENTIALS=true
```

CORS configuration must still be combined with proper authentication and authorization.

---

# 10. Logging Configuration

## LOG_LEVEL

Supported operational values include:

```text
debug
info
warn
warning
error
```

Example for development:

```bash
LOG_LEVEL=debug
```

Example for deployed environments:

```bash
LOG_LEVEL=info
```

---

## LOG_FORMAT

Common values:

```text
text
json
```

Development example:

```bash
LOG_FORMAT=text
```

Deployment example:

```bash
LOG_FORMAT=json
```

---

# 11. Worker Configuration

The worker command additionally reads worker-specific variables.

## WORKER_POLL_INTERVAL

Time between polling cycles.

Current default:

```text
5s
```

Example:

```bash
WORKER_POLL_INTERVAL=5s
```

The value must be positive.

---

## WORKER_BATCH_SIZE

Maximum work batch size.

Current default:

```text
50
```

Current worker configuration rejects values greater than:

```text
500
```

Example:

```bash
WORKER_BATCH_SIZE=50
```

---

## WORKER_SHUTDOWN_TIMEOUT

Worker shutdown timeout configuration.

Current default:

```text
15s
```

Example:

```bash
WORKER_SHUTDOWN_TIMEOUT=15s
```

---

# 12. Payments, Email, and Reservation Holds

## PAYSTACK_SECRET_KEY

Paystack secret key used by the API to initialize hosted checkout, verify
transactions, and process refunds. Keep it in the deployment secret store; do
not expose it to the browser or commit it to source control.

## PAYSTACK_CALLBACK_URL

Absolute HTTPS URL Paystack redirects the guest to after checkout. HTTP is
accepted only for localhost in development. Both Paystack variables must be
configured to enable Paystack. Point the callback to the web application's
`/payment/complete` page. This page does not itself verify payment.

Configure Paystack's webhook URL separately as:

```text
https://your-api-host/api/v1/webhooks/paystack
```

## BREVO_API_KEY

Brevo API key used by the worker for transactional email delivery.

## BREVO_SENDER_EMAIL and BREVO_SENDER_NAME

Verified sender address and display name. The sender email is required when a
Brevo API key is configured.

## RESERVATION_HOLD_DURATION

How long a pending reservation holds inventory while payment is outstanding.
The default is `30m`; supported values are from `5m` to `24h`. The worker
cancels expired pending holds and removes their inventory nights.

Example:

```bash
PAYSTACK_SECRET_KEY=replace-with-secret
PAYSTACK_CALLBACK_URL=https://book.example.com/payment/complete
BREVO_API_KEY=replace-with-secret
BREVO_SENDER_EMAIL=reservations@example.com
BREVO_SENDER_NAME=Example Hotel
RESERVATION_HOLD_DURATION=30m
```

---

# 13. Guest Identity Protection

Guest passport identity fields and scanned passport documents, along with
restricted staff identity/emergency details, staff photos, and staff documents,
are encrypted with AES-256-GCM before persistence. Database backups therefore
contain ciphertext, but must still be protected using encrypted backup storage
and access-controlled backup credentials. Back up the encryption keys
separately through the organization's secret-management system; a database
backup without the corresponding keys cannot recover these records.

Staff directory fields and photos are visible to staff with organization
directory access. Sensitive staff details and documents are restricted to
organization owners, group administrators, and compliance staff. Staff
documents are retained until an authorized manager deletes them; configure
your organization's retention process accordingly.

## GUEST_IDENTITY_ACTIVE_KEY_ID

The key ID used for newly written identity records. Use a new ID when rotating
the active encryption key.

## GUEST_IDENTITY_ENCRYPTION_KEYS

A JSON object mapping key IDs to base64-encoded 32-byte AES keys. Keep prior
keys in this map while records remain encrypted with them. When the active key
changes, the background worker re-encrypts guest identity and staff profile
records in batches and audits each successful rotation. Keep the prior keys
configured until rotation is complete; removing a key too early makes its
records unreadable. Never commit actual key material or print it in logs.

Generate key material with:

```bash
openssl rand -base64 32
```

Example shape (replace the placeholder with generated key material):

```text
{"key-v1":"BASE64_ENCODED_32_BYTE_KEY"}
```

## GUEST_IDENTITY_RETENTION_PERIOD

Retention duration after the identity record is last created or updated.
Default: `61320h` (approximately seven years); allowed range: 24 hours to ten
years. The worker permanently removes expired encrypted identity data and
records the purge in the immutable audit log.

Identity encryption keys are required in staging and production. Configure
these settings on both the API and worker. Retention deletion and key rotation
run in the background worker.

---

# 14. Bootstrap Configuration

The administrator-bootstrap executable reads:

```text
BOOTSTRAP_ADMIN_EMAIL
BOOTSTRAP_ADMIN_PASSWORD
BOOTSTRAP_ADMIN_FIRST_NAME
BOOTSTRAP_ADMIN_LAST_NAME
```

Example:

```bash
BOOTSTRAP_ADMIN_EMAIL=admin@example.com
BOOTSTRAP_ADMIN_PASSWORD=replace-with-secure-value
BOOTSTRAP_ADMIN_FIRST_NAME=Example
BOOTSTRAP_ADMIN_LAST_NAME=Administrator
```

The property-bootstrap executable reads:

```bash
BOOTSTRAP_PROPERTY_NAME=Gold Crown International Hotel
BOOTSTRAP_PROPERTY_SLUG=gold-crown-international-hotel
BOOTSTRAP_PROPERTY_TIMEZONE=Africa/Johannesburg
BOOTSTRAP_PROPERTY_CURRENCY=ZAR
BOOTSTRAP_PROPERTY_CITY=Johannesburg
BOOTSTRAP_PROPERTY_COUNTRY_CODE=ZA
```

Administrator values are used only during administrator bootstrap. Property
values are used by `scripts/bootstrap-property.sh`; the property has one
canonical reporting currency, with transaction-level currencies handled by
their owning domain.

The administrator password should not be injected into normal API or worker workloads.

## Public booking website

The web application uses the organization slug to discover all published
branches. Room types, rates, and availability are loaded from the API for each
selected branch; do not configure a property ID or rate-plan ID in the browser.

```bash
VITE_PUBLIC_ORGANIZATION_SLUG=gold-crown-intl
```

If omitted, the public site uses `gold-crown-intl`, the organization slug
created by the default database migration. Set this variable explicitly when
using another organization or after changing the default organization's slug.
Guest search uses each published property's address for its rooms and
apartments. Set the property's address in the staff portal; room types do not
currently have independent addresses. Location searches match address lines,
city, region, postal code, and country code as well as the property name.

In the staff portal, organization owners, group administrators and managers
assigned to an active branch can use **Website photos** to upload and remove
images for the hero, rooms, dining, events and spa sections. The homepage is
shared: an authorized branch manager can also remove images uploaded by staff
at another branch. Uploads are published immediately. Select multiple files
to upload together (up to 20 at a time); the same description is applied to
each. Public galleries display up to 20 photos per section. Rooms and
apartments share the rooms gallery, dining and bars share the dining gallery,
and pool and entertainment share the events gallery; photos are not linked to
individual room types. The hero cycles automatically, with manual and pause
controls. Each file must be a JPEG or PNG of at most 5 MiB, 20 megapixels and
10,000 pixels per side.
Photos and any embedded metadata are publicly accessible, so remove private
metadata before uploading.

Uploaded images are stored in PostgreSQL. Monitor database capacity and include
the database in tested backups and restores. Deploy migration
`000032_create_website_images` before deploying the updated API, and rebuild
the web application after configuring `VITE_PUBLIC_ORGANIZATION_SLUG`. The
slug must identify the group whose photos should appear on the public homepage.

When no uploaded image is available, illustrative fallback photographs in
`web/public/images` are sourced from [Unsplash](https://unsplash.com/license): the
[resort](https://images.unsplash.com/photo-1566073771259-6a8506099945),
[restaurant](https://images.unsplash.com/photo-1517248135467-4c7edcad34c4),
[wellness](https://images.unsplash.com/photo-1540555700478-4be289fbecef),
[hotel](https://images.unsplash.com/photo-1542314831-068cd1dbfeeb),
[apartment by Lisa Anna](https://unsplash.com/photos/an-empty-kitchen-and-living-room-in-an-apartment-PfeKrK-V_XA),
[bar by Taylor Friehl](https://unsplash.com/photos/a-bartender-pours-cocktails-at-a-dimly-lit-bar-ZI6ZYl8FypE),
and [bedroom by Sidath Vimukthi](https://unsplash.com/photos/hotel-room-with-canopy-bed-BVsoS63DmUE).
These images are illustrative, not photographs of the hotel's actual facilities.
The homepage's illustrative photo gallery also uses
[apartment by Marc Wieland](https://unsplash.com/photos/modern-bedroom-with-desk-bed-and-city-view-f_mWO1Spf4w),
[pool by Valentin](https://unsplash.com/photos/swimming-pool-with-lounge-chairs-DHKGFss1Yk4),
and [bar by Adrien Olichon](https://unsplash.com/photos/hotel-lobby-bar-with-chandelier-f1JeYZ4B_XI).
These gallery examples are static; uploaded website photos appear in the
section carousels, not in this gallery.

The guest site supports branch paths such as
`book.hotelgroup.com/johannesburg` and branch subdomains such as
`johannesburg.hotelgroup.com`. Point those hostnames at the same web
application; the branch slug is resolved against published property records.
The API revalidates availability and pricing when a guest submits a request.

---

# 13. Local `.env`

A convenient development file may be:

```text
.env
```

Example:

```bash
APP_NAME=Gold Crown Intl
APP_ENV=development
APP_VERSION=dev
APP_TIMEZONE=Africa/Johannesburg

HTTP_HOST=0.0.0.0
HTTP_PORT=8080
HTTP_READ_TIMEOUT=15s
HTTP_READ_HEADER_TIMEOUT=5s
HTTP_WRITE_TIMEOUT=30s
HTTP_IDLE_TIMEOUT=60s
HTTP_SHUTDOWN_TIMEOUT=15s

DB_HOST=localhost
DB_PORT=5432
DB_USER=gcirh
DB_PASSWORD=gcirh_development
DB_NAME=gcirh
DB_SSLMODE=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=10
DB_CONN_MAX_LIFETIME=30m
DB_CONN_MAX_IDLE_TIME=5m

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=gcirh_redis_development
REDIS_DB=0
REDIS_DIAL_TIMEOUT=5s
REDIS_READ_TIMEOUT=3s
REDIS_WRITE_TIMEOUT=3s

AUTH_ACCESS_TOKEN_SECRET=replace-this-development-secret
AUTH_REFRESH_TOKEN_SECRET=replace-this-development-secret-too
AUTH_ACCESS_TOKEN_TTL=15m
AUTH_REFRESH_TOKEN_TTL=168h
AUTH_ISSUER=goldcrownintl

CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173,http://127.0.0.1:5173
CORS_ALLOWED_METHODS=GET,POST,PUT,PATCH,DELETE,OPTIONS
CORS_ALLOWED_HEADERS=Accept,Authorization,Content-Type,X-Request-ID
CORS_ALLOW_CREDENTIALS=true

LOG_LEVEL=debug
LOG_FORMAT=text

WORKER_POLL_INTERVAL=5s
WORKER_BATCH_SIZE=50
WORKER_SHUTDOWN_TIMEOUT=15s
```

This example contains development-only credentials.

Do not treat these values as production defaults.

---

# 14. Docker Compose Configuration

Inside Docker Compose, service discovery uses Compose service names.

Therefore:

```text
PostgreSQL host = postgres
Redis host      = redis
```

rather than:

```text
localhost
```

The API container's own `localhost` refers to the API container.

The worker container's own `localhost` refers to the worker container.

---

# 15. Kubernetes ConfigMap

Non-confidential Kubernetes configuration currently lives in:

```text
deploy/kubernetes/configmap.yaml
```

Typical entries include:

```text
APP_NAME
APP_ENV
HTTP_PORT
DB_HOST
DB_NAME
REDIS_HOST
AUTH_ISSUER
CORS settings
logging settings
worker settings
```

Do not place credentials into this ConfigMap.

---

# 16. Kubernetes Secrets

The repository includes:

```text
deploy/kubernetes/secret.example.yaml
```

This is documentation/template material.

It must not contain real production secret values.

Confidential configuration includes:

```text
DB_PASSWORD
REDIS_PASSWORD
AUTH_ACCESS_TOKEN_SECRET
AUTH_REFRESH_TOKEN_SECRET
BOOTSTRAP_ADMIN_PASSWORD
```

Production secret creation should be handled by the selected deployment/secret-management process.

---

# 17. Secret Distribution

Not every workload needs every secret.

The intended distribution is:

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
Migration Job
└── DB_PASSWORD
```

```text
Bootstrap Job
├── DB_PASSWORD
├── BOOTSTRAP_ADMIN_EMAIL
├── BOOTSTRAP_ADMIN_PASSWORD
├── BOOTSTRAP_ADMIN_FIRST_NAME
└── BOOTSTRAP_ADMIN_LAST_NAME
```

This should remain least-privilege where practical.

---

# 18. Production Configuration

Before a production deployment, explicitly review:

```text
APP_ENV
APP_VERSION
APP_TIMEZONE

DB_HOST
DB_SSLMODE
database connection sizing

Redis authentication

authentication signing secrets
authentication TTLs

CORS_ALLOWED_ORIGINS

LOG_LEVEL

worker concurrency/polling

public hostname
TLS
```

Do not deploy with development placeholder credentials.

---

# 19. Configuration Validation

The shared configuration package validates configuration before application startup.

Examples of invalid configuration include:

```text
unsupported APP_ENV
invalid HTTP port
invalid PostgreSQL port
empty DB user
empty DB name
unsupported DB_SSLMODE
invalid connection counts
invalid timezone
non-positive timeout values
```

Startup failure is preferable to silently running with invalid infrastructure configuration.

---

# 20. Configuration and Logging

Configuration values must be categorized before logging them.

Safe examples often include:

```text
environment
application version
HTTP listen address
non-secret timeout durations
log level
```

Unsafe examples include:

```text
DB_PASSWORD
database DSN containing password
REDIS_PASSWORD
AUTH_ACCESS_TOKEN_SECRET
AUTH_REFRESH_TOKEN_SECRET
BOOTSTRAP_ADMIN_PASSWORD
```

Do not log entire configuration structures because they contain secrets.

---

# 21. Configuration and Errors

Error messages should identify the configuration key when useful without echoing its secret value.

Prefer:

```text
DB_PASSWORD is required
```

over:

```text
invalid DB_PASSWORD: actual-secret-value
```

---

# 22. Adding New Configuration

When adding a new configuration setting:

1. Determine which component owns it.
2. Decide whether it is sensitive.
3. Add parsing and validation.
4. Add a safe default only when appropriate.
5. Document it here.
6. Add it to local/deployment configuration where necessary.
7. Give only the required workloads access.
8. Update tests.

Not every domain-specific setting needs to be added to the global platform configuration.

Domain-specific configuration should remain with the domain that owns it when practical.

---

# 23. Naming Convention

Use uppercase environment variable names with clear prefixes.

Examples:

```text
DB_*
AUTH_*
WORKER_*
```

Avoid ambiguous names such as:

```text
PASSWORD
HOST
TIMEOUT
```

because they do not identify which subsystem they configure.

---

# 24. Duration Values

Go configuration durations use normal Go duration syntax.

Examples:

```text
500ms
5s
15m
24h
168h
```

Invalid duration strings should fail configuration loading rather than being silently interpreted.

---

# 25. Boolean Values

Examples include:

```bash
CORS_ALLOW_CREDENTIALS=true
```

Use explicit Boolean values in deployed configuration.

---

# 26. Environment Differences

Typical differences may look like:

```text
Development
├── APP_ENV=development
├── local PostgreSQL
├── DB_SSLMODE=disable
├── LOG_LEVEL=debug
└── local CORS origins
```

```text
Production
├── APP_ENV=production
├── managed/deployed PostgreSQL
├── appropriate TLS/SSL database mode
├── LOG_LEVEL=info
├── real web origin
└── externally managed secrets
```

The exact production values depend on the selected operational environment.

---

# 27. Summary

Gold Crown Intl configuration follows this boundary:

```text
source code
     │
     │ reads
     ▼
environment configuration
     │
     ├── non-secret settings
     │
     └── secret settings
             │
             ▼
      external secret source
```

The most important rules are:

```text
validate configuration at startup
do not hard-code production credentials
do not log secrets
do not commit production secrets
give each workload only the secrets it requires
```
