# HTTP route reference

This reference lists the **74 API operations** registered by the default Directory, Projects and Administration configuration. Disabling a module removes its routes. The host retains the session and menu endpoints even when Administration is disabled. The optional local demo route, health checks and static assets are listed separately.

## Build a request URL

Join the base path above each table to the suffix in its row. **Base path** means to use the prefix alone. Replace `{id}` with the record’s identifier. For example, the employee detail URL for record 42 is `/api/employees/grid/record/id/42`.

For a grid, the router can show a logical pattern such as `/api/employees/{id}` in the permissions inventory. The dispatcher exposes the operation path shown here. Use that path for requests. The endpoint grant is calculated from the registered method and logical pattern, with a previous pattern retained where configured.

## Read the permission column

Every secure operation requires authentication and an endpoint grant. The last column lists additional declared permissions or a handler-specific check. **Endpoint grant** indicates there is no additional fixed permission in the route metadata. Checks on fields, records, credentials and request origin can still apply.

The public login and logout handlers apply session rules. API keys are accepted only on explicitly tagged endpoints, which currently belong to Directory and Projects. See [API keys](service-accounts.md) and [request and response examples](grid-api.md).

## Session and profile

Use `/api/auth` as the base path. The login handler returns 204. The Vue client then fetches the current session. Logout also tries to clear invalid local session state. See the [feature guide](workspace.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| POST | `/login` | Establish a session | Public |
| POST | `/logout` | Sign out | Public |
| GET | `/me` | Read user, permissions, pages and preferences | Endpoint grant |
| PUT | `/me/preferences` | Save language and date format | Endpoint grant |

## Employees

Use `/api/employees/grid` as the base path. Field and relation grants can further restrict the data, choices and actions available to each caller. See the [feature guide](grid-api.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | `/list` | List records | `employees:read` |
| GET | `/record/id/{id}` | Read details | `employees:read` |
| GET | `/schema` | Read grid schema | `employees:read` |
| POST | `/query` | Query grid rows | `employees:read` |
| POST | `/create` | Create | `employees:create` |
| PATCH | `/record/id/{id}` | Update | `employees:update` |
| DELETE | `/record/id/{id}` | Delete | `employees:delete` |
| POST | `/department_options` | Look up departments | `employees:read` |
| POST | `/project_options` | Look up projects | `employees:read` |

## Departments

Use `/api/departments/grid` as the base path. Detail views include linked employees, so they require access to both resources. See the [feature guide](directory.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | `/list` | List records | `departments:read` |
| GET | `/record/id/{id}` | Read details | `departments:read`, `employees:read`, `employees.data:read` |
| GET | `/schema` | Read grid schema | `departments:read` |
| POST | `/query` | Query grid rows | `departments:read` |

## Projects

Use `/api/projects/grid` as the base path. Project details also require employee access. See the [feature guide](directory.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | `/list` | List records | `projects:read` |
| GET | `/record/id/{id}` | Read details | `projects:read`, `projects.data:read`, `employees:read`, `employees.data:read` |
| GET | `/schema` | Read grid schema | `projects:read` |
| POST | `/query` | Query grid rows | `projects:read` |

## Human accounts

Use `/api/administration/accounts` as the base path. Use account UUIDs for the ID parameter. Profile, status and password operations have separate grants. See the [feature guide](accounts.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| POST | `/grid/create` | Create | `accounts:read`, `accounts:create` |
| GET | `/summary` | Read account totals | `accounts:read` |
| GET | `/grid/schema` | Read grid schema | `accounts:read` |
| POST | `/grid/query` | Query grid rows | `accounts:read` |
| GET | `/grid/details/id/{id}` | Read details | `accounts:read` |
| PATCH | `/grid/edit/id/{id}` | Change contact profile | `accounts:read`, `accounts:edit-profile` |
| POST | `/revoke-sessions/{id}` | Revoke all sessions | `accounts:read`, `accounts:revoke-sessions` |
| PATCH | `/status/{id}` | Enable or disable | `accounts:read`, `accounts:status` |
| POST | `/reset-password/{id}` | Reset local password | `accounts:read`, `accounts:reset-password` |
| GET | `/inactivity` | Read inactivity policy | `accounts:read`, `accounts:inactivity` |
| PUT | `/inactivity` | Set or reset inactivity policy | `accounts:read`, `accounts:inactivity` |

## Service accounts

Use `/api/administration/service-accounts` as the base path. Use the service account ID from the grid. These are management endpoints for browser users. See the [feature guide](service-accounts.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | `/grid/schema` | Read grid schema | `api-keys:read` |
| POST | `/grid/query` | Query grid rows | `api-keys:read` |
| GET | `/capabilities` | Read available key actions | Endpoint grant |
| GET | `/roles` | List assignable roles | `api-keys:manage`, `policy:manage` |
| POST | `/grid/create` | Create | `api-keys:manage`, `policy:manage` |
| GET | `/grid/details/id/{id}` | Read usage report | `api-keys:read` |
| PATCH | `/grid/edit/id/{id}` | Set key limits | `api-keys:manage`, `policy:manage` |
| POST | `/rotate/{id}` | Rotate key | `api-keys:manage`, `policy:manage` |
| DELETE | `/grid/delete/id/{id}` | Delete | `api-keys:manage`, `policy:manage` |
| POST | `/revoke/{id}` | Revoke key | `api-keys:manage`, `policy:manage` |

## Roles and field reviews

Use `/api/administration/roles` as the base path. Saving a review and changing a direct grant are separate operations. See the [feature guide](roles.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| POST | `/field-preview` | Preview role combinations | `policy:manage` |
| GET | `/field-reviews` | Read fields and reviews | `policy:manage` |
| PUT | `/{id}/field-review` | Save a role’s review | `policy:manage` |
| GET | Base path | Read roles and grant inventory | `policy:manage` |
| POST | Base path | Create | `policy:manage` |
| PUT | `/{id}/parent` | Set or clear parent role | `policy:manage` |
| DELETE | `/{id}` | Delete role | `policy:manage` |
| PUT | `/{id}/grant` | Change direct grants | `policy:manage` |

## Languages and translations

Use `/api/administration/translations` as the base path. Read the editor version before changing a message or deleting a language. See the [feature guide](translations.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | Base path | Read editor catalog | `policy:manage` |
| POST | `/fill` | Fill eligible missing translations | `policy:manage` |
| PUT | `/provider` | Set or remove provider | `policy:manage` |
| POST | `/suggest` | Generate a suggestion | `policy:manage` |
| PUT | Base path | Save or clear a translation | `policy:manage` |
| POST | `/languages` | Add language | `policy:manage` |
| POST | `/sync` | Synchronize installed messages | `policy:manage` |
| POST | `/publish` | Republish live catalog | `policy:manage` |
| DELETE | `/languages` | Remove language | `policy:manage` |

## Pages and navigation

Use `/api/administration` as the base path. The menu is filtered for the caller. The navigation endpoint returns the editor inventory. Writes check navigation permissions according to the requested change. See the [feature guide](navigation.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | `/menu` | Read current user’s menu | Endpoint grant |
| PUT | `/frontend-routes` | Add or update page mapping | `policy:manage` |
| GET | `/navigation` | Read navigation editor data | Endpoint grant |
| POST | `/navigation` | Save drawer or navigation points | Drawer or point grants |
| DELETE | `/navigation/{id}` | Delete a navigation point | `navigation:edit-points` |

## Uptime check administration

Use `/api/settings/uptime/checks/grid` as the base path. Use a check UUID for the ID parameter. The edit operation supports both reading and updating the settings. See the [feature guide](uptime.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | `/table` | Read grid schema | `settings:read` |
| POST | `/query` | Query grid rows | `settings:read` |
| POST | `/create` | Create | `policy:manage` |
| GET | `/edit/id/{id}` | Read details | `policy:manage` |
| PATCH | `/edit/id/{id}` | Update | `policy:manage` |
| DELETE | `/delete/id/{id}` | Delete | `policy:manage` |

## Monitoring and incidents

Use `/api/settings` as the base path. The overview accepts an optional slowQueries parameter for SQL inspection. That variant also requires policy:manage. Use include=job on the uptime summary to include scheduler state. See the [feature guide](monitoring.md).

| Method | Suffix | Operation | Access |
|---|---|---|---|
| GET | `/overview` | Read dashboard or inspect slow queries | `settings:read` |
| POST | `/uptime/{id}/acknowledge` | Acknowledge an incident | `settings:read` |
| GET | `/uptime` | Read uptime summary | `settings:read` |
| GET | `/scheduler` | Inspect scheduled jobs | `settings:read` |

## Other HTTP paths

| Method and path | Purpose |
|---|---|
| `GET /health/live` | Check whether the HTTP service is alive. |
| `GET /health/ready` | Check readiness, including required migration histories. |
| `GET /` and `GET /index.html` | Load the application shell. Browser page paths can fall back to the shell when the request accepts HTML. |
| `GET /assets/…` | Load built assets, including bundled translations. |
| `GET /assets/locales/live/…` | Load the live translation catalog. |
| `GET /api/local-demo-logins` | Show the optional local demo sign-in card. Registration and requests are restricted to the development setup described in [configuration](configuration.md). |

The reference follows `Router.Routes()` after all default modules mount. To compare a custom build, inspect its enabled applications, operation names, wildcard paths and endpoint permissions together.
