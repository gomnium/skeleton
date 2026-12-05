# Skeleton handbook

Skeleton is a working Go and Vue application. It combines the Gomnium framework, the `@gomnium/vue` interface and the Administration plugin. Directory and Projects are the sample business modules. Their records, roles and field permissions give you a way to try the framework before building your own application.

**New here?** [Run Skeleton locally](quickstart.md), sign in as Employee and open an employee record. Then sign in as Manager to see Salary, or Administrator to edit the record and inspect the dashboard. This walkthrough shows how the same page adapts to different grants.

## Use the application

| Guide | What you can do |
|---|---|
| [Run Skeleton locally](quickstart.md) | Start with the macOS launcher, your own PostgreSQL database or Docker Compose. |
| [Use the workspace](workspace.md) | Sign in, switch drawers, set language and date format, filter rows and arrange forms and widgets. |
| [Employees, Departments and Projects](directory.md) | Explore the seeded records, make a permitted change and inspect linked records. |

## Administer an installation

| Guide | What you can do |
|---|---|
| [Users and sessions](accounts.md) | Create a local user, review sessions, revoke access and configure inactivity handling. |
| [Roles and permissions](roles.md) | Trace direct and inherited access through pages, endpoints, grids and field rules. |
| [Service accounts and API keys](service-accounts.md) | Issue a key, set limits, inspect usage, rotate it or revoke it. |
| [Routes and navigation](navigation.md) | Publish a view, grant page access and organize drawer links and groups. |
| [Languages and translations](translations.md) | Edit and publish text, add languages and configure an optional translation provider. |

## Monitor operations

| Guide | What you can do |
|---|---|
| [Dashboard and scheduler](monitoring.md) | Investigate alerts, failed jobs, database connections, slow queries, cache use and security settings. |
| [Uptime checks and incidents](uptime.md) | Configure probes, keep them running overnight and identify or acknowledge a past outage. |

## Develop and deploy

| Guide | What you can do |
|---|---|
| [Application configuration](configuration.md) | Set the origin, infrastructure, enabled modules and public asset paths. |
| [HTTP route reference](http-routes.md) | Find all 74 default API operations, their callable paths and additional permissions. |
| [Grid HTTP API](grid-api.md) | Read schemas, query records, select relations and submit changes using concrete JSON examples. |
| [Add an application module](extending.md) | Connect a protected Go endpoint to a Vue page and grant access to a role. |
| [Build, test and deploy](operations.md) | Align dependency revisions, migrate the database, provision access, run checks and build an image. |

## If the application behaves unexpectedly

- **Signed in, but no pages appear.** Check the enabled modules and the account’s [role assignments](accounts.md). A fresh local user has no role.
- **A page opens, but a request returns 403.** Check its [backend endpoint, resource and field grants](roles.md). Page access alone does not authorize a request.
- **An outage disappeared after recovery.** Look for the [last downtime and unacknowledged incident](uptime.md). Enable an idle heartbeat to check while nobody is watching.
- **The app builds locally but a new container fails.** Check [dependency pins and first-run access](operations.md) separately.
- **A field review says Deny, but the field is still visible.** Check the [enforced field permissions](roles.md). Review decisions are advisory. Role-required flags affect supported writes.

The guides describe the default application and distinguish available controls from limitations. A host that omits modules, changes paths or replaces providers can expose a different set of screens and operations.
