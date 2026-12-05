# Build, test and deploy Skeleton

Skeleton needs a compatible set of Go, Vue and Administration sources, built frontend assets and a migrated PostgreSQL database with initialized role-based access control (RBAC). These are separate requirements. A successful Go build alone doesn’t show that a new user can sign in.

## Check the source revisions

Skeleton uses `../gomnium` for Go, `../vue` for the shared Vue library and `plugins/administration` for the Administration submodule. These checkouts must expose compatible APIs. For example, the host and Administration both use Gomnium’s browser navigation checks, and Vue supplies the shared Grid page and navigation guard.

### Try changes locally

On macOS, run the following from the Skeleton root with all three checkouts present.

```sh
./Start-Gomnium.command --dev --workspace
```

`--workspace` skips `make deps` and leaves the current submodule checkout in place. You can test uncommitted code this way. The launcher still builds the app and prepares its local demo database. For a manual build, follow [Build and run from source](#build-and-run-from-source). A standalone Administration checkout beside Skeleton is outside this build.

### Prepare a release

During local development, run `go test -race github.com/gomnium/plugin-administration/backend/...` from Skeleton. This uses the host’s local Go replacements. For an independent plugin release, publish the framework first. Update the plugin’s Gomnium version in `go.mod` and `go.sum`, then run `GOWORK=off go test -mod=readonly -race ./backend/...` inside the plugin. Match its Vue peer dependency to the shared library release. Publish the plugin only after the standalone Go and package-consumer checks pass.

Docker fetches committed sources from GitHub and excludes the local submodule from the build context. Before releasing changes that use new framework or plugin APIs, publish compatible dependency commits and select those exact commits locally. From the Skeleton root, run

```sh
make pin-dependencies
git diff HEAD --submodule=short -- internal/tooling/framework-revision.env plugins/administration
```

The target checks that all three dependency checkouts are clean. It writes their full commit IDs to `FRAMEWORK_IMAGE_REVISION`, `VUE_REVISION` and `ADMINISTRATION_REVISION`. It works offline, so it cannot verify publication. It leaves the Git index unchanged.

Verify all three IDs and stage the revision file and the submodule pointer together.

```sh
git add internal/tooling/framework-revision.env plugins/administration
git diff --cached --submodule=short -- internal/tooling/framework-revision.env plugins/administration
```

Commit both with the corresponding Skeleton changes. Test the committed release with `docker compose build app` and no `FRAMEWORK_COMMIT` override to exercise the standalone pins. GitHub Actions checks that the committed submodule pointer equals `ADMINISTRATION_REVISION`. It resolves `FRAMEWORK_REF` once and uses that Go commit for the pipeline, so the Go revision in CI can differ from the standalone image. Check that the configured branch also contains the required APIs.

## Build and run from source

With matching checkouts, run

```sh
make frontend
make build
```

`make frontend` publishes the bundled locale catalogs, builds the Vue library and declarations, typechecks the consumer and writes the site to `frontend/dist/`. It uses npm install in both projects. Review any resulting lockfile changes. `make build` writes the Go executable to `internal/reports/gomnium-skeleton`.

Run the executable from a directory containing `config/config.json` and `frontend/dist/`. Give the runtime write access to `var/locales/`. The executable accepts the same commands as `go run .`.

| Command | When to use it |
| --- | --- |
| `go run . migrate` | Apply pending SQL histories with database schema privileges. |
| `go run . seed` | Initialize or refresh the development demo on a migrated database. |
| `go run . bootstrap` | Provision the first operator on a migrated database with an empty RBAC policy. |
| `go run . encrypt-settings` | Upgrade legacy Administration credentials using the configured encryption key. |
| `go run . serve` | Check migrations, register routes and permissions, synchronize pages and catalogs, then serve HTTP. This is the default command. |

All four database commands can run without a frontend build. Serving requires the built assets even when Vite provides live reload. Stop a foreground server with **Ctrl+C**.

## Migrations and first access

The migration command runs the application history first. It then runs the histories for accounts, sessions, RBAC, account administration, API keys, profiles, locales, navigation and field reviews. With Administration enabled it adds uptime and translation provider storage. Each history has its own ledger. The command stops on failure. Earlier histories may already have advanced.

On a fresh database, migrations create an empty RBAC policy. During startup, endpoint registration requires that policy to have a management key. **Migrations alone don’t initialize the first administrator.**

- **Development.** Run the explicit seed after migration. It creates or verifies the three local users, bootstraps the initial administrator, sets up the role hierarchy and grants, and populates the directory. Rerunning it checks existing passwords, can restore demo grants and reconciles project assignments. It doesn’t remove obsolete grants or reset passwords.
- **Production.** After migration, run the explicit first-operator command below. It creates no demo records.

Apply reviewed forward migrations. Preserve applied SQL files, Atlas checksums and revision records. If an upgrade fails, inspect the failed history and the database backup before retrying. A successful readiness check verifies recorded migration state and does not compare every live table against the desired schema.

### Provision the first operator

Set the production environment and public HTTPS origin. To administer grants through the Roles page, enable Administration before the first server start. Supply `GOMNIUM_BOOTSTRAP_LOGIN` and `GOMNIUM_BOOTSTRAP_PASSWORD` through a private environment. The password must contain 15–1,024 bytes.

```sh
go run . migrate
go run . bootstrap
unset GOMNIUM_BOOTSTRAP_LOGIN GOMNIUM_BOOTSTRAP_PASSWORD
go run . serve
```

In Compose, use `docker compose run --rm --no-deps -e GOMNIUM_BOOTSTRAP_LOGIN -e GOMNIUM_BOOTSTRAP_PASSWORD app bootstrap` after the migration service succeeds. Remove the credentials from the environment before starting the app.

Bootstrap verifies an existing login or creates a local one. It assigns the `operator` role with `policy:manage`. On first startup, signed-in endpoints and management actions become available through the normal route grants. The operator can open Roles and delegate access. Employee records, salary and write privileges require their own grants.

On an existing initialized database, skip bootstrap. It rejects repeat attempts and cannot reset passwords or undo revocations. Review newly installed endpoints explicitly after upgrades. Plan for a second authorized operator and check the inactivity policy before leaving the installation unattended.

### Upgrade stored credentials

Before storing uptime or translation service credentials, supply `SKELETON_ADMINISTRATION_KEY` as a private base64-encoded 32-byte random key. Back it up separately from the database. For an existing installation with plaintext credentials, stop the old app, back up the database, enable Administration, then run `go run . migrate` and `go run . encrypt-settings`. Keep the key available when serving. The upgrade checks previously encrypted values and rolls back on failure. It does not rewrite backups or legacy files.

To import a legacy uptime JSON file, set `SKELETON_UPTIME_IMPORT` to its explicit path before the first startup with Administration enabled. First startup initializes the database even when this variable is unset. Later starts reuse that state and skip import.

## Start a fresh Compose demo

Use Docker Engine or Docker Desktop with Compose v2. Choose the database password before first initialization. Store a URL-safe `POSTGRES_PASSWORD` and the three `GOMNIUM_DEMO_*_PASSWORD` values in a private, shell-compatible `.env` file. Use the exact variable names and password lengths in [Run Skeleton locally](quickstart.md#use-your-own-postgresql-database). Compose builds its database URL from `POSTGRES_PASSWORD`.

Build the matching image, start PostgreSQL and run the migration service.

```sh
docker compose build app
docker compose up -d --wait postgres
docker compose run --rm --no-deps migrate
```

Seed the development database before the first app start. The subshell exports the values from your trusted file just for this command. No password values appear in the command arguments.

```sh
(
  set -a
  . ./.env
  set +a
  docker compose run --rm --no-deps \
    -e GOMNIUM_DEMO_EMPLOYEE_PASSWORD \
    -e GOMNIUM_DEMO_MANAGER_PASSWORD \
    -e GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD \
    app seed
)
```

The example uses the default usernames. To customize them, also pass the corresponding `GOMNIUM_DEMO_*_LOGIN` variables by name with `-e`.

Start the app and check the published port.

```sh
docker compose up --no-build -d --wait app
curl -fsS http://127.0.0.1:8080/health/ready
```

Compose waits for PostgreSQL to be healthy and the migration service to complete. Open `http://127.0.0.1:8080` and sign in with a seeded account. On later starts, use the same `up` command. If you change `SKELETON_PORT`, update the browser origin and probe URL too.

Use `docker compose down` to stop the stack and keep the named PostgreSQL volume. Adding `--volumes` deletes the managed database volume. The Compose file does not mount a persistent volume for the generated live catalogs. Startup republishes them from the database.

## Verify a change

Run these checks from the Skeleton root. Check the nested plugin and sibling packages separately when you change their code.

| Command | What it checks |
| --- | --- |
| `make verify` | Formatting, Go vet, unit and race tests, generated files, the Go build and test tooling. |
| `make coverage` | Go unit coverage with the framework’s generated-code policy. Open `internal/reports/coverage/unit.html`. |
| `make integration` | Tagged vet and race tests with disposable PostgreSQL 18 containers. Requires a working Docker daemon. |
| `./dev/verify-local.sh` | Integration and local review tests using a disposable PostgreSQL 18 cluster on a private socket. It exercises production bootstrap and rejects a replay. Requires local PostgreSQL tools, OpenSSL and permission to bind test sockets. |
| `make frontend` | Catalog publication, shared Vue library, application types and production assets. |
| `npm --prefix frontend test` | Skeleton’s TypeScript module tests. |
| `npm --prefix ../vue test` | Shared Vue library tests. |
| `npm --prefix plugins/administration/frontend/vue test` | Administration’s TypeScript tests. |
| `go test -race github.com/gomnium/plugin-administration/backend/...` | Administration Go tests with the same replacements that Skeleton uses. |

Go test reports are under `internal/reports/tests/`. After `make frontend`, run the Chromium suite in the frontend directory.

```sh
cd frontend
npx playwright install chromium
npm run test:browser
cd ..
```

The regular Playwright suite starts a preview on port 4173 and uses API fixtures. After building the frontend and installing Chromium, run a live check from the Skeleton root with

```sh
./dev/verify-local.sh --browser
```

This adds a second database in the disposable cluster, seeds it with temporary credentials and serves a copy of the built app on a free loopback port. Chromium signs in, opens the employee grid, creates an employee, edits the first name and reloads the page to check that the change persisted. It leaves the launcher's database and passwords alone.

## Regenerate models

Edit the model sources or the metadata in `models/generate.go`. Regenerate the Ent schema, Ent code and ORM mappings with

```sh
go run models/generate.go
make generated-check
```

The check runs `go run models/generate.go -check` and `go run migrations/generate.go -check`. The second command compares the original DDL offline and checks the Atlas checksum. It doesn’t generate an upgrade migration or inspect a running database. For a schema change, review the forward migration and update the verification plan for the evolved schema. Keep previously applied SQL intact.

## CI and deployment

The Skeleton GitHub Actions workflow resolves the configured framework branch once per run and checks the plugin pin against the submodule. Backend jobs run verification, coverage and PostgreSQL integration checks. The package job builds the frontend, runs Chromium, starts Compose and probes readiness and the JavaScript bundle.

On a fresh CI volume, the package job runs migrations and provisions an operator with a generated password before starting the app. The operator and database belong to the disposable test stack.

After a successful package job, the Linux/amd64 Docker archive is available for 14 days. Load the tested archive with `docker load -i skeleton-linux-amd64.tar.gz`. Use `docker compose up --no-build -d --wait app` with a compatible, initialized database and the intended image tag. The default tag is `gomnium-skeleton:local`.

Before a deployment, confirm the exact image, a database backup and the operator’s first-access procedure. Set the production environment, private database credentials and public HTTPS origin. Arrange TLS and proxy routing, use separate migration and runtime database privileges where possible, and check readiness and a real sign-in after rollout. The supplied Compose stack is configured for local development.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Missing plugin package, Go method or Vue export during an image build | Compare the three dependency revisions. The local server can use uncommitted features that Docker cannot fetch. An older Administration pin can omit `fieldreview`, `uptimestore` or `translationstore`. |
| Server exits after a successful migration | Check that the RBAC policy was initialized for this database and uses the expected management key. On a fresh database, run `bootstrap` for an operator or `seed` for a demo before `serve`. |
| Login returns 403 | Compare the browser address with `GOMNIUM_ORIGIN`, including the port. With Vite, use the browser’s port 5173. |
| Demo seed rejects credentials | Supply the original passphrases for an existing seed. Repeating the seed cannot reset the accounts. |
| Database authentication fails after a Compose password change | Check the credentials stored in the existing volume. Changing an environment value doesn’t rotate an existing PostgreSQL account password. |
| A health probe fails | Check the Go listener and `/health/live`, then `/health/ready`. For Compose, inspect `docker compose ps -a` and `docker compose logs migrate app`. |
| Missing assets, banner or locale index | Run `make frontend` and check the working directory and write access to `var/locales/`. |
| Editing a dependency has no effect | Check the nested plugin path. Air watches Skeleton, and sibling Go changes can require a manual rebuild or restart. |

For the exact file locations, environment names and health URLs, see [Configuration](configuration.md).
