> Historical evidence, recorded 2026-11-02. Not rerun during the 2026-11-15
> cleanup. Temporary paths, staged patches, reports and optional AI review
> commands below describe the original environment; those artifacts are not
> supplied in this cleaned archive. Use the [README](../../../README.md) and [build and deployment guide](../../public/development/build-and-deploy.md) for current steps.
> No current Go, PostgreSQL, browser or GitLab pipeline pass is claimed.

# Phase 2 hardening verification — 2026-11-02

Environment: Go **1.27.3 linux/arm64**, Debian GNU/Linux 13.7, restricted user
`agent`, workspace `/srv/gomnium-skeleton`, framework `/srv/gomnium`.
No sudo, user switching, Docker/OS permission changes, commits or deployment.
Framework tooling changes are staged in a temporary copy; the original is unchanged.

## Trusted Phase 2 PostgreSQL baseline supplied for this task

Evidence recorded **2026-11-02**. These are actual results supplied by the user,
not executions independently performed by this restricted agent. The task does
not supply a separate original command timestamp; the record date is explicit
rather than inventing one. No application Go source or existing test was changed
by this infrastructure finalization.

```bash
cd /srv/gomnium-skeleton
go test -race -tags=integration ./... -count=1 -timeout=10m
```

**PASS:** Skeleton package, Security package, integration tests and race detector.
The Phase 2 PostgreSQL scenario also passed **five consecutive executions**:

```bash
go test -race -tags=integration ./tests \
  -run '^TestPhase2PostgresAuthRBACAndCRUD$' \
  -count=5 -timeout=15m
# ok github.com/gomnium/gomnium-skeleton/tests 201.862s
```

This supersedes the previous statement that the expanded persistent suite lacked
trusted execution evidence. The earlier `tests 44.567s` user-supplied run remains
historical evidence; it is not the duration of the latest full-suite command.
PostgreSQL 18-alpine is created with Testcontainers, random mapped ports, explicit
migrations and cleanup. No skipped test is counted as successful acceptance.

## Infrastructure finalization execution — 2026-11-02

Environment: Go 1.27.3 linux/arm64, restricted `agent`. Existing ignored development
caches were reused without deleting working data. CI caches are configured outside
source. Full logs and generated test/coverage reports are now under ignored
`internal/reports/`; older `tmp/phase2-hardening/` evidence was preserved.

| Command/check | Actual result |
| --- | --- |
| Skeleton `make verify` | Passed formatting, vet, unit, race, generation and build; 113 unit and 113 race test outcomes, no skips |
| Skeleton `go test ./... -count=1` | Passed |
| Skeleton `go test -race ./... -count=1` | Passed; no race reports |
| Skeleton `make coverage` | Passed; unit-only raw/handwritten profiles, HTML and concise summary generated |
| Skeleton `go test -race -tags=integration ./... -count=1 -timeout=10m` | Failed at the retained restricted-agent guard in both PostgreSQL scenarios; no Docker access/container execution |
| Framework `make verify` / `make coverage` | See finalization results below: executed only in the temporary source copy because `/srv/gomnium` is not writable |
| Shell scripts, review JSON schema and both CI YAML files | Syntax/JSON/YAML parsing and basic job structure checked locally; GitLab server CI Lint and real runner execution remain unverified |
| Independent authenticated AI review | Not run; manual entry point/schema prepared, no credentials used |
| Actual browser acceptance | Not performed; still required |

The integration failure is a fixture policy rejection, not evidence of a Docker
socket permissions problem. No guard was removed, no permissions changed, and no
compilation-only run or skip is counted as PostgreSQL success. User-reported trusted
passes above and the agent's restricted rerun are separate evidence.

## Verified security and HTTP behavior

- Logout independently attempts account-wide receipt revocation and current SCS
  deletion. All four success/failure combinations are tested using the real
  Controller/framework store and session manager. Failures are safe 503 responses.
  Cleanup still runs after revocation failure; a deleted token cannot access a
  protected endpoint. The test checks no new session token is created, including
  SCS refreshing the existing token after a failed deletion.
- Missing, invalid, expired and repeated logout clears local state, preserves
  Secure/HttpOnly/host-only/Path/SameSite attributes, creates no session and returns
  401. Only trusted authentication context authorizes account-wide revocation.
- Simulated SQLSTATE 40001/40P01/23505/23503 and unexpected database errors are
  tested at transaction begin, insert, commit and delete. Responses distinguish
  serialization/deadlock/unique conflicts and relation validation safely, with
  no SQL/secret disclosure or automatic retry. Rollback after statement/graph
  failures and context cancellation are covered.
- Production seed rejection is tested at CLI and Runtime boundaries before
  storage. Credential prevalidation and distinct identifier checks pass. The
  additive seed contract and reset/exact-revocation procedure are in README.
- Role/action matrix, Salary read/write/filter/sort restrictions, private-field
  query oracles, strict DTOs, relation target permissions and safe model JSON pass.
  A user with Employee update permission alone still cannot write Salary.
- `TestPhase2HTTPAcceptance` starts a real local HTTP server serving the authored
  homepage and composed Router/Controllers/Services/Grid. Actual Local Argon2 and
  SCS use storage doubles. Cookie jars exercise invalid login, all three valid
  logins, persistent authentication across requests, Employee Grid, effective
  metadata, Employee Salary exclusion, Manager Salary visibility/write denial,
  Administrator create/update/delete, unauthorized direct requests, logout and
  protected-route denial afterwards. Spoofed identity headers/query parameters
  cannot supply authentication. This is HTTP acceptance, not browser rendering
  or real database persistence. Existing Server tests cover actual static config.

## Persistent regressions covered by the supplied trusted baseline

The expanded `TestPhase2PostgresAuthRBACAndCRUD` additionally checks:

- Additive seed reruns restore a deleted declared role and revoked declared grant,
  preserve unrelated role/permission data and grants outside the current matrix,
  and restore declared inheritance. Explicit public revocation at an ancestor
  removes inherited access without deleting unrelated definitions/grants.
- A deliberately conflicting Employee mutation blocks behind a competing row
  update. PostgreSQL lock observation synchronizes the transactions, then checks
  real SQLSTATE 40001 and that the failed mutation leaves no partial field writes.
- Logout invalidates another device's receipt and a cookie resumed through an
  independent Runtime. A failed SCS deletion still returns 503 and the revoked
  persistent receipt cannot access protected endpoints. Invalid/expired cookies
  remain rejected.

Fresh/repeated seeding, unchanged credentials, explicit migrations, persistent
RBAC/Salary/CRUD and Phase 1 PostgreSQL regressions remain in the same tagged suite.
These checks are covered by the user-supplied trusted baseline above. They did
**not** run against PostgreSQL in this restricted agent session. Full seed rollback and concurrent seed execution are not promised:
Option A is resumable across guarded per-operation transactions and requires
serialized operators. Business fixture seeding retains one Ent transaction.

## Historical hardening source review and reproducibility

This subsection preserves the prior application-hardening record. The current
infrastructure-only changes and evidence are listed separately below.

Both Git status commands were attempted: Skeleton has no usable Git repository
metadata; the framework's metadata is inaccessible. A Git diff cannot be produced
here. No commits or Git mutations were made. Source hashes were used to check the
framework and detect unexpected generated changes; only the application files
listed below were deliberately edited. A Skeleton AGENTS.md has now been added for durable CI/review conventions; applicable
framework instructions and public implementations/docs were reviewed.

Writable, ignored checkout-local caches keep verification reproducible:

```bash
export GOPATH="$PWD/tmp/gopath" GOMODCACHE="$PWD/tmp/gomod"
export GOCACHE="$PWD/tmp/go-build" TMPDIR="$PWD/tmp/work"
export GOFLAGS=-buildvcs=false
```

`tmp/go.mod` prevents recursive application test discovery inside caches.
No module cache was modified to weaken tests. No new dependency was installed.

Changed application files:

- `controller/auth.go`, `controller/controller.go`, `router/auth.go`
- `security/runtime.go`, `security/seed.go`, `security/seed_test.go`
- `tests/auth_test.go`, `tests/conflicts_test.go` (new), `tests/acceptance_test.go` (new)
- `tests/phase2_test.go`, `tests/phase2_postgres_integration_test.go`
- `README.md`, `FRAMEWORK_ISSUES.md`, `VERIFICATION.md`

## Phase 2 acceptance status

The Phase 2 backend regression baseline is supported by passing local unit/race/
vet/generation/HTTP tests and the supplied full PostgreSQL race run plus five-run
repeat. F1/F2/F3 and the additional security/persistence contracts have source and
test evidence. **Actual browser acceptance remains outstanding**; HTTP acceptance
with storage doubles does not certify browser rendering.

Infrastructure acceptance remains pending application of the staged framework
patch, publication/pinning of the reviewed framework SHA, runner/image configuration,
and actual GitLab pipelines including PostgreSQL. This environment cannot provide
those checks. No Phase 3 work, commits, pushes or GitLab setting changes occurred.
See [CI/CD documentation](../../public/development/build-and-deploy.md) for the handoff and manual settings.

## Final CI/tooling results and handoff

All results below were observed on **2026-11-02**. Framework commands ran in
`/tmp/gomnium-phase2-finalization/framework`, a source copy of the existing local
implementation, because `/srv/gomnium` is outside the writable sandbox. Source
hashes confirm the original framework files stayed unchanged. No remote framework
was substituted. These results are not an in-place Git checkout or GitLab pipeline
certification.

| Check | Result |
| --- | --- |
| Framework `make verify` | Passed all six gates, including default and integration-tagged dependency license graphs |
| Framework `make coverage` | Passed; handwritten unit coverage **10261 / 10922 statements (93.95%)**; raw/generated profiles retained |
| Framework `make test-tools` | Passed: 41 verification tests and 10 coverage tests |
| Framework `make ent-check orm-check atlas-check` | Passed |
| Zensical sync/check/test/build/check-site | Passed: 35 regression tests and 146 rendered HTML pages checked; no publication |
| Skeleton reporting regression tests | Passed: required scenarios accepted only when run/passed; skipped and compilation-only cases rejected |
| Skeleton handwritten unit coverage | **533 / 855 statements**, Go summary **62.3%**; no integration coverage claim |
| Missing framework pin and nonisolated AI review | Both rejected with exit 1 before network/authentication |
| Docker Hub image metadata | All four pinned base/service variants published with amd64 and arm64 manifests; images were not built/pulled locally |
| Framework patch | Dry-run and application to a disposable fixture passed; original checkout was not patched |
| GitLab YAML validation | Local YAML parsing and job structure checks only; actual GitLab CI Lint/runner execution unverified |

Early source-copy attempts omitted authored fixture directories named reports/legacy;
those were restored. An early concurrent verify/coverage attempt collided in Ent's
package-local staging path; both commands subsequently passed in sequence. Run
verification, generation and coverage sequentially in one checkout. These resolved
staging failures were not treated as framework implementation defects. Existing
license scanner warnings about assembly analysis limits and source-export version
URLs remain visible; the unchanged license policy passed without exemptions.

Current application changes: `.gitlab-ci.yml`, `.gitlab/merge_request_templates/`,
`Makefile`, `AGENTS.md`, `.gitignore`, `internal/scripts/`, `internal/tooling/`,
`README.md`, `CI_CD.md`, `VERIFICATION.md`, `FRAMEWORK_ISSUES.md`. No existing Go
runtime source/test, generated model, dependency manifest or migration was edited.
Framework tooling/docs/CI changes are delivered as the staged patch described in
CI_CD.md. Full logs/reports remain under each working copy's `internal/reports/`.

Outstanding owner actions: apply/review the framework patch in a writable checkout;
publish the reviewed framework state and fill its exact SHA/project path; build/
publish the digest-pinned Go/Python CI image and set GOMNIUM_GO_IMAGE; configure
runners, job-token allowlist, protected main and pipeline requirements; run CI Lint
and both real pipelines; perform actual browser acceptance. Human production-change
approval remains an operational policy on CE. Authenticated AI review remains a
manual isolated follow-up, with no automatic comments/fixes/approvals/merges.
