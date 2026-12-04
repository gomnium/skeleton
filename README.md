# Gomnium Skeleton — Phase 2

[![Go coverage](https://raw.githubusercontent.com/gomnium/Skeleton/coverage-badge/go-coverage.svg)](https://github.com/gomnium/Skeleton/actions/workflows/ci.yml)

A reference application consuming Gomnium's **public** Auth, RBAC, Controller,
Grid, ORM/Ent, Database, Router, Migration and Server APIs. One Go server serves the Vue 3 and Vuetify 4 TypeScript directory app and PostgreSQL APIs.
Directory, Projects and Settings each contribute an application to the left rail.
The Go configuration selects and orders the installed plugins. See [Application plugins](docs/public/plugins.md) for the architecture, a Settings-only configuration and instructions for adding another application.

The [documentation homepage](docs/public/index.md) introduces the starter, its guides and the application architecture.

## Run with Docker

From a fresh clone, run `docker compose up --build -d --wait app` and open http://127.0.0.1:8080. Docker builds the Go server and Vue frontend, starts PostgreSQL and applies migrations. The [Compose guide](docs/public/development/build-and-deploy.md) covers demo logins, persistent data and deploying a tagged checkout from private GitLab.

## Run on macOS

Clone or fork this repository for the complete example application. From a new checkout, run the launcher. It fetches missing sibling dependencies and reuses existing working trees. Substitute your fork URL if needed.

```sh
git clone https://github.com/gomnium/skeleton.git
cd skeleton
./Start-Gomnium.command --dev
```

Development mode uses Air for Go changes and Vite for Vue changes. It opens `http://127.0.0.1:5173` when the local API is ready. To run the production bundle locally instead, double-click `Start-Gomnium.command` in Finder or run it without arguments.

On the first run, Homebrew installs Go, Node 22 and PostgreSQL 18. The launcher builds the frontend and backend, migrates and seeds a private development database, and opens the app when its readiness check passes.

Sign in as `administrator` to try all employee actions. The local sign-in page displays the generated passwords for the `administrator` and `employee` accounts. The `employee` and `manager` accounts have their own password files alongside it in `~/Library/Application Support/Gomnium Skeleton/local-dev/`. Your demo data and passwords survive restarts. Press Ctrl+C in the launcher window to stop the app and its database. To use a different HTTP port, run `GOMNIUM_MAC_PORT=8081 ./Start-Gomnium.command`.

Choose an application from the left icon rail. The adjacent menu lists the pages available to your account. In **Settings**, open **Dashboard** for database, cache and scheduler metrics, or **Scheduler** for job details. In **Directory → Employees**, click **Quick filter** and try a last name, a birth date range, a status, or multiple skills. Click column headings to sort by several fields.

The globe switches languages and remembers the choice in this browser. English and German are included. Open the account icon for Profile and Sign out. Employees uses the default right-hand action column. Projects configures the left side in its Go grid definition.

The Mac launcher publishes the backend dictionaries during `make frontend`. To add a language, add `locales/<BCP-47-tag>.json` with its display name and messages, increment `revision` in `locales/publication.json`, and run `make locale-publish` from the skeleton root. Commit the generated manifest and hashed catalogs under `public/assets/locales/` alongside the source changes. The browser reads the manifest to discover available languages. Missing messages use Gomnium's published fallback. The build takes its initial UI copy from the same default catalog. Vuetify loads its matching component language pack on demand. Only put public UI text in these files.


## Build the web application

Keep `gomnium`, `skeleton` and `vue` in sibling checkout directories.
Check out the frontend commit specified by `VUE_REVISION` in `internal/tooling/framework-revision.env`. Use Node 22.12+ and npm. From the skeleton root:

```sh
make frontend
```

This builds the library and its declarations, checks the application's Vue templates and TypeScript,
and writes the browser bundle into `public/assets/directory/`. The Go server serves it at
`http://127.0.0.1:8080/` with the standard development origin. Run this target again after
updating either frontend. It refreshes the local library package from the sibling checkout.

For development with your own database, initialize it as described below, set `GOMNIUM_ORIGIN=http://127.0.0.1:5173` in `.env`, then run `make dev-api` and `make dev-ui` in separate terminals. Open `http://127.0.0.1:5173`. Vite proxies API requests to the backend. The browser checks run against the production bundle with fixture API responses:

```sh
make frontend
cd frontend
npm test
npx playwright install chromium
npm run test:browser
```

Phase 2 hardening is implemented. Verification statements below describe the
2026-11-02 baseline, not a fresh certification of this cleaned source export.
Rerun all checks against the matching sibling framework before adoption; actual
browser verification remains outstanding.
See [verification record](docs/internal/reviews/verification-2026-11-02.md) for dated evidence and
[framework issue register](docs/internal/reviews/framework-issues.md) for F1/F2/F3 and remaining limits.

## Initialize an isolated development database

Requirements: Go 1.27.0 or later, PostgreSQL 18, the sibling `/srv/gomnium` checkout (the
`go.mod` replacement points there), and an existing empty development database.
Use your own PostgreSQL account and URL; the application never creates a database.

```bash
cp .env.example .env
# Edit .env privately; supply DATABASE_URL and all three demo passphrases.
# Keep .env out of version control. Air loads it; go run needs explicit export:
set -a
. ./.env
set +a

go mod download
go run . migrate
go run . seed
go run . serve
```

Open `http://127.0.0.1:8080/`. Default demonstration identifiers are `employee`,
`manager`, and `administrator`. Passwords have **no defaults**: supply distinct
15..1024 byte passphrases through `GOMNIUM_DEMO_EMPLOYEE_PASSWORD`,
`GOMNIUM_DEMO_MANAGER_PASSWORD`, and `GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD`.
Optional `GOMNIUM_DEMO_{EMPLOYEE,MANAGER,ADMINISTRATOR}_LOGIN` values replace those
identifiers; an identifier may be a username or an email address. Matching is
exact and case sensitive; there is no automatic email aliasing, merging or signup.
Do not put actual passwords into source, command arguments, examples or logs.

`seed` is accepted only with `app.environment=development`; it never runs during
startup. It verifies existing credentials instead of resetting them, selects the
explicit development administrator's Auth UUID, and uses RBAC's one-time operator
`Bootstrap`. Every subsequent role, parent, grant and assignment mutation uses
RBAC's authenticated storage APIs. Bootstrap never runs during login or serving.
Reinitializing a populated policy under another administrator fails closed.
The development seed uses **Option A: additive RBAC initialization**. It creates
missing roles, permission definitions, direct grants and demo assignments, and
reapplies Manager → Employee and Administrator → Manager parent links. It does
not remove old permission grants, extra assignments, other parent links, roles,
permission definitions or users. Removing a key from `Grants` does **not** revoke
it in an existing database, including access inherited by descendants. Do not use
a previously seeded database as proof that a reduced policy is effective.

There are no durable ownership markers for existing demo grants. The guarded RBAC
store provides per-operation transactions, with no public batch transaction for
an atomic reconciliation. Deleting rows by role/permission names would risk
operator data, so this seed deliberately does not claim authoritative ownership.
Both the CLI and Runtime reject production seeding before account access.
Role/grant/user initialization is resumable and repeatable, not one cross-module
transaction: a failure can leave earlier successful operations committed. Rerun
with the same credentials after resolving the cause. Serialize seed invocations
and policy edits; concurrent seed orchestration is unsupported, even though each
framework mutation is guarded and transactional.

After reducing the development policy, the reproducible reset is to provision a
**new empty disposable development database**, point `DATABASE_URL` to it, and run
`go run . migrate` followed by `go run . seed`. Keep the old database intact until
its unrelated data is accounted for; the seed never drops/resets databases.
To preserve existing data instead, use a trusted operator program with a currently
authenticated management principal and the framework's public APIs:
`PolicyStore.RevokePermission(ctx, actor, exactRoleUUID, exactPermissionUUID)`,
`RevokeRole` for extra direct assignments, and `SetParent(..., uuid.Nil)` to detach
an obsolete inherited source. Inventory exact IDs using the public RBAC ORM graph
and `Inspect`; revoke at each granting ancestor/other assigned role and verify
effective access afterwards. Removing a permission definition is unnecessary.
Do not remove the last management grant; there is no implicit recovery bypass.
A subsequent seed re-adds any grants still present in the declared matrix.
For inventory lookup only, seed uses RBAC's public generated ORM graph because
its management API has no general role/permission lookup. Runtime does not expose
that graph or provide a policy administration endpoint.

Business fixtures run in one serializable Ent transaction: 8 departments, 100
employees, 20 projects and two project assignments per employee. Names, emails,
dates and exact Decimal values are deterministic. Existing scalar values survive
reruns; development project assignments are reconciled. Auth UUIDs, random password
salts and authentication timestamps intentionally are not deterministic. Seed
counts and persistence for this changed baseline require fresh trusted PostgreSQL execution.

## Authentication and permissions

`security.New` composes `auth/store/orm`, the Local Argon2id provider, Auth Service,
PostgreSQL SCS sessions, authentication middleware and the RBAC Authorizer. Server
wraps its finalized handler with SCS. Router installs authentication middleware
before the Secure guard; route middleware then requires exact permissions.
Every protected request resumes and validates the persisted Auth account,
identity and receipt. Client IDs, role names, headers and request parameters never
supply authority. Test identity headers occur **only in test doubles**.

| Actor | Directory and options | Salary read | Salary create/update | Salary filter/sort | Employee CRUD |
| --- | --- | --- | --- | --- | --- |
| Guest | Denied | Denied | Denied | Denied | Denied |
| Employee | Read | Denied | Denied | Denied | List/details |
| Manager, inherits Employee | Read | Granted | Denied | Denied | List/details |
| Administrator, inherits Manager | Read | Inherited | Explicitly granted | Explicitly granted | Create/read/update/delete |

The fixed policy in [security/policy.go](security/policy.go) uses these exact keys:

- Resource operations: `employees:read/create/update/delete`,
  `departments:read`, `projects:read` (each suffix is a separate key).
- Fixed public field inventories: `employees.data:read/create/update`,
  `departments.data:read`, `projects.data:read`. New fields remain denied.
- Salary: independent `employees.salary:read/create/update/filter/sort` grants.
- Project assignment writes: `employees.projects:create/update`; these authorize
  explicit Ent edge operations, separately from relation-option reads.
- `policy:manage` is granted only through operator bootstrap to Administrator.
  Roles have no intrinsic power; runtime Controllers/Services compare no role names.

No role has export grants. No export endpoint exists. Salary is a scalar and has
no relation-options endpoint. Department/project selectors require the parent
edge and target resource/ID/label grants and use bounded projections.
This is a whole-directory demonstration policy: permitted readers can access all
employee records. Tenant/owner-specific record scopes are future application work.

Production requires an explicit HTTPS `GOMNIUM_ORIGIN` matching the browser origin.
HTTP is allowed only for literal localhost development. SCS enforces HttpOnly,
SameSite Lax, production Secure `__Host-` cookies, hashed stored tokens, login token
rotation, an eight-hour maximum lifetime and 30-minute idle timeout. Unsafe methods,
including login and Grid POST queries, require the **exact Origin**. Curl clients
must send it too. Cookies/CSRF policy comes from the framework; no custom tokens
or session parser are used. The UI explicitly says “Log out everywhere”: logout intentionally revokes
**all existing device authentication receipts for that account**, then attempts
to destroy the current SCS token. Other devices retain cookies which fail their
next authentication check; a new login can establish a new receipt. This follows
Gomnium's documented account-wide lifecycle: a request that loaded an old token
before logout could save it later, but its receipt remains revoked.

Both operations are attempted independently, even when revocation fails. A 204
requires both to succeed; either failure returns safe `503 logout_unavailable`.
If revocation fails but browser deletion succeeds, that token is gone but other
devices may remain authenticated. If browser deletion fails after revocation,
the old token may remain stored/refreshed by SCS idle-time handling but fails
future receipt validation. If both fail, invalidation is not guaranteed: 503 must
never be treated as successful logout. Store causes/tokens are never returned.

Logout is publicly routed only to permit expired/invalid sessions to reach SCS
cleanup; the framework still enforces exact Origin. Only a trusted authenticated
principal authorizes account revocation. Missing/invalid/expired authentication
clears local state and returns 401, without claiming account-wide success.
Repeated logout leaves the token unusable and returns 401 after the first 204.
No binding or session establishment occurs during logout; SCS preserves cookie
security attributes when expiring it. HTTPS uses the Secure, HttpOnly, host-only
`__Host-gomnium` cookie. An already-authorized request may complete while logout or
permission revocation occurs; later requests revalidate.

Local limits expensive Argon2 work to two concurrent operations per provider.
Before Internet deployment, configure ingress rate/admission controls and TLS,
least-privilege database credentials and an explicit bootstrap process for real
accounts. Production credentials are never seeded. Account recovery, password
change UI, invitations and an RBAC administration UI are outside this example.
Expired SCS rows and authentication receipts need an explicit operator cleanup job;
expiry already denies them. No background cleanup/scheduler job is installed.

## Protected fields and CRUD

Salary uses `orm:"exposure:protected;min:0;default:0.00" json:"salary"`.
Keeping `json:"-"` would permanently exclude it from generated Grid projections,
regardless of permission. Instead, `Employee.MarshalJSON` always emits a fixed safe
public projection without Salary. Generated `ORMRow` is a trusted projection API
that can contain Salary; callers authorize before selecting or serializing it.
Never log or serialize arbitrary ORM projections or native Ent models.

Grid uses the framework's `RBACPolicy`, protected-principal opt-in, operation-specific
field checks and request-local bulk evaluation. Ordinary users cannot discover
Salary metadata, read it, or infer it via filtering/sorting. Managers can read it
without edit/filter/sort permissions. Unknown/private/sensitive fields remain
ineligible. Detail selects only approved scalars and conditionally selects Salary
after field authorization. Employee detail relation summaries also require target
resource grants; department/project details guard their related employee summaries.
Errors never echo submitted salaries or SQL causes.

Create/update decode an explicit `EmployeeInput` DTO, reject unknown fields, IDs,
timestamps, roles, nested persistence objects and private-field assignment, then
check resource and supplied-field permissions. Scalar nulls reject; PATCH omission
preserves values, while nullable `birth_date` and `department_id` accept null.
`project_ids: []` clears assignments; omission preserves them. Names, email, enums,
canonical skills, exact nonnegative `numeric(12,2)` Salary, dates and bounded unique
relation IDs are validated. Missing department/project references return 422.

Each create/update and its relation changes share one serializable Ent transaction;
delete also uses a transaction. Commit failures return no success response or ID.
Employee writes use **Option B: explicit conflict responses**, with no automatic
retry. SQLSTATE `40001` returns `409 serialization_conflict`, `40P01` returns
`409 deadlock_conflict`, `23505` returns `409 unique_conflict`, and `23503` returns
`422 invalid_relation`. Ent-wrapped driver errors are classified by SQLSTATE, never
SQL message text. Other constraints retain `409 conflict`; unexpected failures
remain generic 500. Clients may explicitly retry a serialization/deadlock conflict
after refreshing; every request repeats authorization, validation and transaction
reads. Cancellation is propagated; failed transactions roll back. This avoids
implicitly replaying writes or extending the contract to future side effects.
Salary values use exact JSON strings, never floats.
Updates maintain `updated_at`; clients cannot assign timestamps.

Grid Create/View/Edit/Delete metadata is generated from effective permissions and
actual finalized Controller bindings. Forbidden actions are omitted; enabled
actions are executable. Permanently disabled unbound descriptors remain covered
by the F3 regression test. Calling hidden operations directly still requires
backend authorization. Grid keys are transparent identities, not credentials.

## HTTP contracts

Application/Grid JSON contracts have version `1`. Existing `/api` routes retain
their paths and now require authentication. Native Router/SCS middleware may emit
plain-text 401/403/404/405/503 errors; Controller errors use safe JSON
`{"status":422,"code":"invalid_fields","message":"Unprocessable Entity"}`.
Clients use HTTP status first. No raw database errors are returned.

| Method | Path | Access/result |
| --- | --- | --- |
| GET/HEAD | `/` | Direct exact-root homepage, no redirect |
| GET/HEAD | `/index.html`, `/assets/...` | Public static assets |
| GET/HEAD | `/health/live`, `/health/ready` | Public safe health |
| POST | `/api/auth/login` | Public, exact Origin; `{identifier,password}`, 204 |
| POST | `/api/auth/logout` | Exact Origin; trusted principal: account-wide logout 204; invalid/expired: local cleanup and 401; failure: 503 |
| GET | `/api/auth/me` | Authenticated ID and current effective permission keys |
| GET | `/api/{employees,departments,projects}/grid/list` | Secure bounded Grid page |
| GET | `/api/{resource}/grid/record/id/{id}` | Secure approved detail projection |
| GET | `/api/{resource}/grid/schema` | Secure authorized Grid schema |
| POST | `/api/{resource}/grid/query` | Secure bounded query, exact Origin |
| POST | `/api/employees/grid/{department_options,project_options}` | Secure bounded options |
| POST | `/api/employees/grid/create` | `employees:create`, strict DTO; 201 `{version,id}` |
| PATCH | `/api/employees/grid/record/id/{id}` | `employees:update`, strict DTO; 200 `{version,id}` |
| DELETE | `/api/employees/grid/record/id/{id}` | `employees:delete`; 204 |

The directory and project grids share one wildcard route per resource. GET on
`schema` returns the table view. GET on `schema/view/{detail,create,update}`
requests the corresponding field projection. Role grants continue to refer to
individual operations and HTTP methods within each wildcard.

CRUD adds field checks after resource authorization. Missing/invalid session is
401, insufficient permission 403, malformed JSON/ID/query 400, invalid fields or
relations 422, missing employee 404, conflicting constraints 409 and operational
failure 500/503. Login errors never distinguish unknown from incorrect credentials.

Employee Grid defaults to 10 rows (allowed 10/25/50/100), LastName then FirstName
and a private stable primary-key tie-breaker. Filters, search and sorting execute
through native Ent in PostgreSQL; query AST/text/sort bounds come from Grid.
Detail relation summaries cap at 100 records and report `hasMore`. Options use
ID/label-only projections and bounded pagination. Count/fetch and separate
permission checks do not promise one cross-operation snapshot.

The directory presents the signed-in account, its permissions, authorized columns,
row actions, detail views and employee forms. Vue escapes interpolated values.
Relation selectors fetch bounded pages on demand. A partial project detail collection
disables editing of project assignments while permitting changes to unrelated
fields. The backend checks permissions on every write.
SPA HTML navigation never replaces protected failures, API misses, 405 responses,
missing assets or unsafe requests. `/health` and `/private` remain excluded.

## Migrations, generation and verification

`go run . migrate` explicitly applies the Skeleton, Auth, SCS and RBAC histories,
in that order. Each framework history has its own checksum and revision ledger.
No schema changes, seed or bootstrap occur in normal startup. Both serve/seed
check `Runner.CheckReady` against the entire immutable history; there is no
hardcoded migration version. Startup refuses pending, partial or altered history.
Use DDL credentials for migrate and limited DML credentials for runtime.

The application history remains `migrations/00001_initial.sql` and `atlas.sum`.
Changing Salary's exposure affects generated metadata/serialization, not SQL;
no historical migration or framework history was rewritten. Further schema changes
require reviewed forward Atlas migrations. `migrations/generate.go` checks the
initial history offline against generated Ent; it deliberately does not rewrite
an evolved schema. Live drift checks need an independent migrated reference.

```bash
go run models/generate.go -check
go run migrations/generate.go -check
go vet ./...
go test ./... -count=1
go test -race ./... -count=1
go test -race -tags=integration ./... -count=1 -timeout=10m
go build .
```

Ordinary tests compose real framework modules with test-only storage doubles or
SQL mocks. The integration tag runs **real PostgreSQL 18 Testcontainers**, applies
all histories, repeats seeds, checks inherited persistent grants, logs in through
HTTP cookies, checks cross-manager auth persistence/revocation/expiry, Salary
access, CRUD, relation validation, native constraints and Phase 1 regressions.
There is no username or CI-status restriction. Docker/PostgreSQL must actually
be available; compiled tagged tests alone are not live coverage.

Contract examples: [Employee schema](tests/testdata/employees-schema.json) and
[Employee page](tests/testdata/employees-page.json), captured for an Employee
principal using mock SQL, without Salary. Refresh only after reviewing intentional
contract changes with `UPDATE_API_EXAMPLES=1 go test ./tests`.

Keep Go caches outside the source tree to avoid recursive package discovery:

```bash
export GOPATH="${HOME}/.cache/gomnium-skeleton/go"
export GOMODCACHE="$GOPATH/pkg/mod"
export GOCACHE="${HOME}/.cache/gomnium-skeleton/build"
export GOFLAGS="-mod=readonly -buildvcs=false"
```

The original export does not include `tmp/go.mod`; do not depend on it.
The application serves its own UI, not a documentation server. No documentation
site builder or documentation server is needed by this skeleton.

Air remains optional: install `github.com/air-verse/air@v1.67.4` into a writable
`GOBIN` and run `air`. `.air.toml` watches authored code/assets/config, loads `.env`,
uses interrupts and preserves graceful Server shutdown. Generators remain explicit;
sibling framework changes are not watched. The tagged Air test's mock SQL fixture
checks reload/process behavior and public hosting; it is not a persistence test.

## Public framework references and Phase 3

- [Auth](https://github.com/gomnium/gomnium/blob/main/auth/README.md), [Local](https://github.com/gomnium/gomnium/blob/main/auth/local/README.md),
  [SCS](https://github.com/gomnium/gomnium/blob/main/auth/session/postgres/README.md), [RBAC administration](https://github.com/gomnium/gomnium/blob/main/auth/rbac/README.md#administration-and-bootstrap).
- [Grid](https://github.com/gomnium/gomnium/blob/main/grid/README.md), [field authorization](https://github.com/gomnium/gomnium/blob/main/grid/policy.go),
  [Controller](https://github.com/gomnium/gomnium/blob/main/controller/README.md), [ORM](https://github.com/gomnium/gomnium/blob/main/orm/README.md).
- [Router](https://github.com/gomnium/gomnium/blob/main/router/README.md), [Database migrations](https://github.com/gomnium/gomnium/blob/main/database/README.md#atlas-versioned-migrations),
  [Server](https://github.com/gomnium/gomnium/blob/main/server/README.md).

No Gomnium source/public API changed in Phase 2. Existing module documentation
already describes the consumed contracts; the sibling checkout is read-only here.
F1/F2/F3 are all adopted and regression-tested in Skeleton. The user-supplied
prior PostgreSQL race run passed (tests 44.567s). The changed
baseline still needs its updated tagged suite executed by trusted dev/CI; the
current local validation did not execute PostgreSQL. HTTP acceptance over real
sockets passes with test storage; real browser verification remains outstanding.
See [verification record](docs/internal/reviews/verification-2026-11-02.md) for dated results and exact limits. Phase 3
should first close those gates, then add tenant/record scopes, explicit operational cleanup/auditing, and purposeful
Locale/Cache/Mailer/Scheduler integration. A future UI generator remains separate.

Original code is [MIT](LICENSE). Dependencies retain upstream licenses; inherited
exceptions remain HashiCorp HCL v2 (MPL-2.0) and go-textseg/v15 (Unicode-DFS-2016).
Air is a separate GPL-3.0 development executable, never a production Go import.

## Local verification and GitHub Actions

Run `make verify`, `make coverage` and `make integration` with the sibling framework checkout. Integration tests require Docker and start disposable PostgreSQL instances. GitHub Actions also builds and tests the Vue interface and smoke-tests the packaged application. See [CI and deployment](docs/public/development/build-and-deploy.md) for the workflow, artifacts and private deployment instructions.
