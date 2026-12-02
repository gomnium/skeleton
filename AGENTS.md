# Gomnium Skeleton development conventions

This is the Phase 2 reference application. Do not implement Phase 3 generators,
automatic CRUD, new persistence engines or alternate authorization mechanisms.
Before changes, read the [README](README.md), both reviews listed in the
[maintainer records](docs/internal/README.md), and the
[build and deployment guide](docs/public/development/build-and-deploy.md).
Put published guides in `docs/public/` and maintainer reviews in `docs/internal/reviews/`.
Respect the public framework contracts and architecture in ../gomnium/AGENTS.md.
Explicit current user instructions take precedence over historical scope notes.

- Use fictional or personal-project examples in documentation, fixtures, and UI copy. Keep workplace names, customers, and internal identifiers out of Gomnium.
- Preserve unrelated changes, working data and untracked files. Never commit/push
  automatically. Inspect Git status in both repositories; report unavailable metadata.
- Scripts belong in internal/scripts/, tooling in internal/tooling/, generated
  reports in internal/reports/. Do not store caches, binaries or secrets in Git.
- Use make verify and make coverage locally and in CI; make integration adds
  tagged race-enabled PostgreSQL tests. Do not weaken tests or count skips as passes.
  Tests have no username or CI-status restrictions. Missing Docker/PostgreSQL
  prerequisites fail clearly rather than producing passing skips.
- Keep local go.mod replacement of ../gomnium. The owner now requests latest
  Gomnium main in CI: resolve it once at pipeline start, record the full SHA, and
  use that same snapshot for every test/build job. Never change snapshots midway.
- Reporting and coverage helpers use Go; no Python CI dependency remains.
- Public CI verifies and packages the application. A private deployment project owns runtime configuration, routing and rollout. Keep seed manual and preserve database volumes.
- Follow the framework MIT dependency policy and exact scoped exceptions. Do not
  add runtime dependencies or broaden license exemptions for tooling convenience.
- Never rewrite Atlas histories, seed production credentials or log model secrets.
- Follow main, feature/<issue>-<description>, fix/<issue>-<description>; use the MR
  template and require human review. AI output never approves/merges changes.
- AI review is manual, isolated and read-only. Never run contributor scripts with
  review credentials or expose Docker, SSH, GitLab or production secrets to review.
- Report observed HTTP, PostgreSQL and actual browser acceptance separately.

- The Vue application in frontend/ consumes the sibling vue checkout (@gomnium/vue). Keep application-specific route bindings and browser acceptance tests in this repository. Run make frontend
  to typecheck the consumer and build the assets served by Go.
