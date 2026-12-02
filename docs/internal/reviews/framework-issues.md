# Framework integration findings — Phase 2

Reviewed `/srv/gomnium` as an external consumer on 2026-11-02. No framework code,
public API, tests, generated files or migration history was changed. No second
permission system, persistence layer or Phase 3 generator was introduced.

## F1 — Exact-root static hosting: adopted and regression-tested

Skeleton configures `HTTP.Static` at `/` with `public/index.html`, using Server's
supported exact-root registration. GET returns HTML directly; HEAD has no body.
`TestComposedServerHTTPAndShutdown` covers actual Server configuration and guards;
`TestPhase2HTTPAcceptance` additionally checks direct `/` over real HTTP sockets.
`TestSPAFallbackPreservesSecureGuard` covers independent protected failures.
There is no application root redirect or authorization-bypassing catch-all.

## F2 — Protected Salary: adopted and regression-tested

Salary uses `exposure:protected` with a named JSON field, preserving generated
trusted inventory. `Employee.MarshalJSON` always excludes Salary from ordinary
model JSON. Public projections require the existing `grid.RBACPolicy` and a
trusted authentication principal. Employee cannot discover/read/filter/sort it;
Manager has read only; Administrator has explicit read/create/update/filter/sort
permissions. Private inventory remains excluded even with an allow-all policy.

`tests/phase2_test.go` covers field and resource grants, DTO restrictions, safe
serialization, private query oracles and direct hidden-action enforcement.
`tests/acceptance_test.go` exercises role visibility over HTTP with actual Local
and SCS modules but test storage. The persistent PostgreSQL suite covers those
contracts too. The full PostgreSQL race suite and five repeated Phase 2 scenarios passed
(user-provided evidence recorded 2026-11-02); they were not rerun successfully by
this restricted agent.

## F3 — Disabled versus executable Grid actions: adopted and regression-tested

Employee Create/View/Edit/Delete actions have finalized binding-owned routes.
Effective permissions control advertisement; backend Secure/RBAC/field checks
protect direct invocation. `TestRoleMatrixAndHiddenOperationEnforcement` and
`TestPhase2HTTPAcceptance` verify those behaviors.
`TestEditAvailabilityRequiresBindingAndIndependentRouteProtection` retains the
regression for permanently disabled unbound actions: no routes, no callbacks,
with metadata permission still required. Executable/conditional actions require
valid finalized bindings. No framework extension is necessary.

## Logout and seed API findings

- `Accounts.RevokeSessions` revokes **all existing account receipts**, not only the
  current device. Skeleton intentionally follows the framework's documented
  account-wide logout lifecycle to reject tokens recreated by in-flight requests.
  Both account revocation and Browser.Logout now run independently. Any failure
  returns 503; invalid/expired authentication permits local cleanup but returns
  401. See README for the complete scope and partial-failure contract.
- Browser.Logout uses SCS Destroy; middleware expires the cookie on success. On a
  deletion failure, SCS idle-time handling may refresh the same existing token.
  Successful account revocation still rejects its receipt. Skeleton neither
  establishes a session nor fabricates cookie attributes during logout.
- RBAC administration exposes guarded per-operation transactions, exact grant
  revocation and parent replacement. It offers no public atomic batch/transaction
  API for the whole seed. Existing development grants have no ownership markers.
  **Option A (additive)** is explicit: no automatic grant deletion or ownership
  inferred from names. Runtime and CLI both gate seeding to development.
- README describes a fresh disposable database reset and exact-ID public
  RevokePermission/RevokeRole/SetParent/Inspect operations for preserving data.
  Removing a key from the matrix alone does not revoke existing inherited access.
  Seed orchestration is resumable, not globally atomic; serialize invocations and
  policy edits. Public generated RBAC models supply inventory lookup only.

## Other retained boundaries

- Serve/seed use `Runner.CheckReady` for all independently owned Atlas histories;
  only migrate applies DDL. No history/checksum was rewritten.
- Employee mutations remain Service-owned Ent transactions. Controllers classify
  unwrapped PostgreSQL SQLSTATE values into safe, distinct responses; they never
  retry automatically or expose SQL causes. See README's conflict table in prose.
- Authorization checks and application transactions are separate. Already
  authorized handlers may finish during revocation; subsequent requests check
  current receipts/grants. Directory access is not scoped by tenant/department.
- Count/page/relation reads can observe concurrent changes. No export, account
  recovery, production bootstrap, auditing ledger or automatic cleanup is added.

## Acceptance evidence and remaining gates

Evidence recorded 2026-11-02: the user reports PASS for the full Skeleton/Security/
integration race command and five repeated `TestPhase2PostgresAuthRBACAndCRUD`
runs (`201.862s`). See [verification record](verification-2026-11-02.md) for exact commands and
provenance. The separate original execution timestamp was not supplied.

| Contract | Implementation and regression evidence | Status |
| --- | --- | --- |
| F1 exact-root static hosting | Server/Router exact-root configuration; `TestComposedServerHTTPAndShutdown`, `TestPhase2HTTPAcceptance` | Adopted; regression-tested |
| F2 protected fields | `exposure:protected`, RBACPolicy, explicit DTO field authorization and safe JSON; `TestProtectedFieldOperations`, private query-oracle tests | Adopted; regression-tested |
| F3 disabled actions | Binding-owned routes; `TestRoleMatrixAndHiddenOperationEnforcement`; `TestEditAvailabilityRequiresBindingAndIndependentRouteProtection` | Adopted; regression-tested |
| Authenticated principal propagation | Authentication middleware/context; `TestLocalLoginSessionAndPrincipalPropagation`, `TestOptionsUsesTrustedRequestPrincipal` | Regression-tested |
| Employee CRUD | Service-owned transactions and strict DTOs; create/delete/update rollback tests, HTTP acceptance, persistent Phase 2 suite | Regression-tested |
| RBAC inheritance | Explicit additive seed and policy store; persistent effective-role/grant and ancestor-revocation checks | Trusted PostgreSQL evidence supplied |
| Migration readiness | `Runner.CheckReady`, explicit migrations; readiness failure test and both PostgreSQL suites | Regression-tested; no automatic DDL |
| Logout invalidation | Independent receipt revocation/SCS deletion; all partial failures tested, cross-device/runtime persistent checks | Regression-tested; documented account-wide scope |
| PostgreSQL conflict handling | Safe SQLSTATE classification with no automatic retries; `TestEmployeeDatabaseErrorsAreSafeAndNeverRetried` and synchronized real 40001 regression | Regression-tested; trusted PostgreSQL evidence supplied |

These statuses concern the selected implementation contracts, not unrestricted
framework or production acceptance. Framework runtime/source/tests/migrations
were not changed during CI finalization. No confirmed limitation requires a
framework runtime mutation for these contracts. Authoritative atomic seed
reconciliation would require a separately designed public transaction API and
ownership model; this additive seed does not claim it.

The historical restricted-agent check described the earlier environment. Current
Skeleton tests no longer restrict usernames or CI status; real PostgreSQL remains
required, and skipped/compilation-only results are not acceptance. Real HTTP
acceptance uses test storage. **Actual browser acceptance remains outstanding.**

CI tooling is retained. The historical framework patch and sibling source are
not included in this export; their application cannot be verified here. The current owner-requested workflow resolves latest framework main once per
pipeline and uses ai-docker; the owner must configure job-token access, preview
settings and branch protections, and verify real pipelines. See [CI/CD handoff](../../public/development/build-and-deploy.md).
