# Configure Skeleton

Skeleton reads `config/config.json` relative to its working directory. Run the binary from the application root or supply the same directory layout. Restart the server after changing its configuration. The development launcher watches the JSON file and rebuilds the server for you.

## Where settings come from

Gomnium applies framework defaults, then the JSON file, then environment overrides. Typed settings use the prefix `GOMNIUM_` and a double underscore between path segments. `server.port` becomes `GOMNIUM_SERVER__PORT`. Skeleton maps `DATABASE_URL` directly to `database.connections.main.options.url`.

The Go command reads the process environment. It doesn’t load `.env` automatically or interpolate shell variables inside JSON. Air can load `.env` for `make dev-api`. The macOS launcher supplies its own private database settings. Compose uses the variables explicitly mapped in `docker-compose.yml`.

Some settings live in PostgreSQL. A saved inactivity policy overrides the configured default. Saved translation provider settings take precedence over the environment fallback. User preferences, grants, navigation and uptime definitions also persist across server restarts.

## Defaults in the source checkout

| Setting | Value | Effect |
| --- | --- | --- |
| `app.environment` | `development` | Permits the explicit demo seed and a loopback HTTP sign-in origin. |
| `server.host`, `server.port` | `127.0.0.1`, `8080` | The Go listener accepts local connections. |
| `server.init_timeout`, `server.shutdown_timeout` | `10s`, `3s` | Budgets for initialization and shutdown. |
| `logging` | `info`, `text` | Log level and format. |
| `plugins` | `["directory", "projects", "administration"]` | Selects the installed modules and their order. |
| `grid.page_size` | `10` | Initial page size supplied to grids. |
| `administration.inactivity_days` | `90` | Default dormant-account policy. Zero disables the default. |
| `database.default` | `main` | PostgreSQL connection used by the application. |
| `cache.providers.main` | `memory` | Process-local cache with a five-minute cleanup interval. |
| `scheduler` | Enabled, database check every `1m` | Runs scheduled checks and registered jobs. |
| `mailer.enabled` | `false` | No mail transport is enabled. |
| `http.health` | Enabled, timeout `2s` | Checks readiness within one shared time budget. |

The HTTP server allows 5 seconds to read headers, 15 seconds each to read and write a request, and 60 seconds for an idle connection. The maximum header size is 1 MiB. The startup banner reads `frontend/dist/logo.txt`.

## Change the port and sign-in origin together

The listener address controls where Go receives requests. `GOMNIUM_ORIGIN` is the exact browser origin accepted for session requests that change state, including login. It contains a scheme, host and optional port, with no path or trailing slash. Use the same hostname in the browser. `localhost` and `127.0.0.1` are different origins.

For a built frontend with an already initialized database, use

```sh
GOMNIUM_SERVER__PORT=8081 GOMNIUM_ORIGIN=http://127.0.0.1:8081 go run . serve
```

| Launch mode | Settings |
| --- | --- |
| Standalone Go | Set `GOMNIUM_SERVER__HOST`, `GOMNIUM_SERVER__PORT` and `GOMNIUM_ORIGIN` as needed. Development defaults the origin to `http://127.0.0.1:8080`. |
| Vite and Air | Use `http://127.0.0.1:5173` for the origin. If Go listens on another port, set `GOMNIUM_BACKEND` in the Vite process to the Go URL. |
| macOS launcher | Set `GOMNIUM_MAC_PORT`. The launcher derives the origin and Vite proxy target. Development mode reserves 5173 for Vite. |
| Compose | Set `SKELETON_PORT` and `GOMNIUM_ORIGIN` together. The container listens on 8080 and Compose publishes a loopback host port. |
| Reverse proxy | Set `GOMNIUM_ORIGIN` to the public HTTPS origin. Select production with `GOMNIUM_APP__ENVIRONMENT=production` or `SKELETON_ENVIRONMENT=production` in Compose. |

## Select applications

For Administration alone, replace the `plugins` value in the JSON file. This example shows only the changed setting.

```json
{
  "plugins": ["administration"]
}
```

Only registered IDs are valid. The old `settings` ID maps to `administration` in Skeleton. Use one of the two names. Enabling a module mounts its routes, while grants determine which pages and actions a user can access. An empty list mounts none of the three applications.

Removing Administration disables its editors and monitoring pages. Field requirements, read-only navigation and locale publication remain active. With the scheduler enabled, account inactivity and API usage cleanup continue, and the system removes expired sessions hourly. The migration plan omits uptime and translation provider storage until Administration is enabled. It preserves any existing tables. Run migrations after adding the plugin.

If you turn off the scheduler, also set `scheduler.database_check_interval` to `"0s"` and review which jobs your installation needs.

## Configure PostgreSQL

For a source build, set `DATABASE_URL` to a PostgreSQL connection string for your own database. The shipped JSON points to a local development database with TLS disabled. Supply the connection and transport settings appropriate to your deployment. Keep credentials out of committed files.

| Option under `database.connections.main.options` | Default |
| --- | --- |
| `max_open_conns` / `max_idle_conns` | 10 / 2 |
| `conn_max_lifetime` / `conn_max_idle_time` | `30m` / `5m` |
| `connect_timeout` / `statement_timeout` | `3s` / `10s` |
| `application_name` | `gomnium-skeleton` |
| `slow_query_threshold` | `500ms` |

Set the threshold on each connection you want to observe. For example, `"250ms"` records executions that take longer than 250 milliseconds. Remove the option or set it to `"0s"` to disable capture. The counter and most recent 50 entries belong to the current pool and reset on restart. See [Monitoring](monitoring.md) for access to the details.

## Files and public URLs

| URL | Source or purpose |
| --- | --- |
| `/`, `/index.html` | Built application shell in `frontend/dist/index.html`. |
| `/assets/` | Built files from `frontend/dist/assets/`. |
| `/assets/locales/manifest.json` | Bundled catalog index. `make locale-publish` builds it under `frontend/public/assets/locales/`. `make frontend` includes it in the site. |
| `/assets/locales/live/manifest.json` | Live catalog index published under `var/locales/`. The browser checks this location before using bundled messages. |
| `/health/live` | Returns HTTP 200 while the process is live. |
| `/health/ready` | Returns HTTP 200 when the running server passes its checks, including database access and migration readiness. Otherwise it returns 503. |

Both health endpoints support GET and HEAD. Probe the Go listener directly when using Vite. Keep `var/locales/` writable by the runtime and separate from the build output.

## Other environment settings

| Variable | Purpose |
| --- | --- |
| `GOMNIUM_DEMO_EMPLOYEE_LOGIN`, `GOMNIUM_DEMO_MANAGER_LOGIN`, `GOMNIUM_DEMO_ADMINISTRATOR_LOGIN` | Optional distinct identifiers for the manual demo seed. The matching `_PASSWORD` variables are required when seeding. |
| `GOMNIUM_MAC_STATE_DIR` | Private launcher state, including the PostgreSQL data directory and generated password files. Use a dedicated directory. |
| `GOMNIUM_BOOTSTRAP_LOGIN`, `GOMNIUM_BOOTSTRAP_PASSWORD` | Credentials for the one-time `bootstrap` command. Remove both from the application environment after provisioning. |
| `SKELETON_UPTIME_IMPORT` | Optional legacy JSON path to use on the first startup with Administration enabled. Leave it unset for an empty installation. |
| `SKELETON_ADMINISTRATION_KEY` | Base64 encoding of 32 random bytes for encrypted uptime and translation settings. Keep the same key across restarts. |
| `SKELETON_TRANSLATION_PROVIDER`, `SKELETON_TRANSLATION_ENDPOINT`, `SKELETON_TRANSLATION_API_KEY` | Optional machine translation fallback. The application registers `libretranslate`. See [Translations](translations.md). |
| `POSTGRES_PASSWORD`, `APP_IMAGE`, `FRAMEWORK_COMMIT` | Compose database password, image name and optional Go framework build revision. See [Operations](operations.md). |

The macOS launcher enables `GOMNIUM_SHOW_LOCAL_DEMO_LOGINS` for its private loopback demo. Leave it unset on shared or deployed instances.
